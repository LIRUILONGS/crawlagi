package docker

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/sirupsen/logrus"
)

const (
	containerPasswdPath = "/etc/passwd"
	containerGroupPath  = "/etc/group"
	maxAccountFileBytes = 1 << 20
	volumeChownTimeout  = 30 * time.Second
)

type sandboxIdentity struct {
	UID int
	GID int
}

type sandboxAccount struct {
	uid int
	gid int
}

func parsePasswdEntries(data []byte) map[string]sandboxAccount {
	entries := make(map[string]sandboxAccount)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 4 {
			continue
		}
		uid, uidErr := strconv.Atoi(fields[2])
		gid, gidErr := strconv.Atoi(fields[3])
		if uidErr != nil || gidErr != nil {
			continue
		}
		entries[fields[0]] = sandboxAccount{uid: uid, gid: gid}
	}

	return entries
}

func parseGroupEntries(data []byte) map[string]int {
	entries := make(map[string]int)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 3 {
			continue
		}
		gid, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		entries[fields[0]] = gid
	}

	return entries
}

// resolveSandboxIdentity turns the effective container user into the numeric
// ids a host chown needs. An empty spec means the image runs as root, which
// owns the workdir already.
func resolveSandboxIdentity(spec string, passwd, group []byte) (sandboxIdentity, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return sandboxIdentity{}, nil
	}

	userPart, groupPart, _ := strings.Cut(spec, ":")
	if strings.Contains(groupPart, ":") {
		return sandboxIdentity{}, fmt.Errorf("invalid sandbox user %q", spec)
	}

	users := parsePasswdEntries(passwd)
	groups := parseGroupEntries(group)

	var uid, gid int
	if id, err := strconv.Atoi(userPart); err == nil {
		uid = id
		gid = primaryGroupForUID(users, uid)
	} else if entry, ok := users[userPart]; ok {
		uid, gid = entry.uid, entry.gid
	} else if userPart == "root" {
		uid, gid = 0, 0
	} else {
		return sandboxIdentity{}, fmt.Errorf("sandbox user %q not found in %s", userPart, containerPasswdPath)
	}

	if groupPart != "" {
		if id, err := strconv.Atoi(groupPart); err == nil {
			gid = id
		} else if id, ok := groups[groupPart]; ok {
			gid = id
		} else if groupPart == "root" {
			gid = 0
		} else {
			return sandboxIdentity{}, fmt.Errorf("sandbox group %q not found in %s", groupPart, containerGroupPath)
		}
	}

	return sandboxIdentity{UID: uid, GID: gid}, nil
}

func primaryGroupForUID(users map[string]sandboxAccount, uid int) int {
	for _, entry := range users {
		if entry.uid == uid {
			return entry.gid
		}
	}

	return uid
}

type chownFunc func(path string, uid, gid int) error

func chownSandboxWorkDir(root string, uid, gid int, chown chownFunc) error {
	return filepath.WalkDir(root, func(path string, _ fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := chown(path, uid, gid); err != nil {
			return fmt.Errorf("chown %s: %w", path, err)
		}

		return nil
	})
}

func readFirstRegularFile(r io.Reader, limit int64) ([]byte, error) {
	tr := tar.NewReader(io.LimitReader(r, limit))
	for {
		header, err := tr.Next()
		if err != nil {
			return nil, err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}

		return io.ReadAll(io.LimitReader(tr, limit))
	}
}

func (dc *dockerClient) readContainerFile(ctx context.Context, containerID, path string) ([]byte, error) {
	reader, _, err := dc.CopyFromContainer(ctx, containerID, path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return readFirstRegularFile(reader, maxAccountFileBytes)
}

func (dc *dockerClient) resolveSandboxIdentity(
	ctx context.Context, containerID, image, configuredUser string,
) (sandboxIdentity, error) {
	spec := strings.TrimSpace(configuredUser)
	if spec == "" {
		inspect, err := dc.client.ImageInspect(ctx, image)
		if err != nil {
			return sandboxIdentity{}, fmt.Errorf("inspect image %q: %w", image, err)
		}
		if inspect.Config != nil {
			spec = strings.TrimSpace(inspect.Config.User)
		}
	}
	if spec == "" {
		return sandboxIdentity{}, nil
	}

	passwd, _ := dc.readContainerFile(ctx, containerID, containerPasswdPath)
	group, _ := dc.readContainerFile(ctx, containerID, containerGroupPath)

	return resolveSandboxIdentity(spec, passwd, group)
}

func (dc *dockerClient) ensureWorkDirOwner(
	ctx context.Context,
	containerID, image, configuredUser, workDir, volumeName string,
	logger *logrus.Entry,
) {
	if runtime.GOOS == "windows" {
		logger.Debug("skipping sandbox workdir ownership on windows")
		return
	}

	identity, err := dc.resolveSandboxIdentity(ctx, containerID, image, configuredUser)
	if err != nil {
		logger.WithError(err).Warn("failed to resolve the sandbox user; leaving the workdir ownership unchanged")
		return
	}
	if identity.UID == 0 && identity.GID == 0 {
		return
	}

	if volumeName != "" {
		dc.chownVolumeWorkDir(ctx, image, volumeName, identity, logger)
		return
	}

	if err := chownSandboxWorkDir(workDir, identity.UID, identity.GID, os.Lchown); err != nil {
		if errors.Is(err, os.ErrPermission) {
			logger.WithError(err).Warn("cannot chown the sandbox workdir because the app is not running as root; the sandbox may not be able to write /work")
			return
		}
		logger.WithError(err).Warn("failed to chown the sandbox workdir; the sandbox may not be able to write /work")
	}
}

func (dc *dockerClient) chownVolumeWorkDir(
	ctx context.Context, image, volumeName string, identity sandboxIdentity, logger *logrus.Entry,
) {
	config := &container.Config{
		Image:      image,
		User:       "0",
		Entrypoint: []string{"sh", "-c", fmt.Sprintf("exec chown -R %d:%d %s", identity.UID, identity.GID, WorkFolderPathInContainer)},
		Labels:     dc.labels,
	}
	hostConfig := &container.HostConfig{
		Binds: []string{fmt.Sprintf("%s:%s", volumeName, WorkFolderPathInContainer)},
	}

	created, err := dc.client.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:     config,
		HostConfig: hostConfig,
	})
	if err != nil {
		logger.WithError(err).Warn("failed to create the helper that would chown the sandbox volume")
		return
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), containerDiscardTimeout)
		defer cancel()
		if _, err := dc.client.ContainerRemove(cleanupCtx, created.ID, client.ContainerRemoveOptions{Force: true}); err != nil && !errdefs.IsNotFound(err) {
			logger.WithError(err).Debug("failed to remove the sandbox volume ownership helper")
		}
	}()

	waitCtx, cancel := context.WithTimeout(ctx, volumeChownTimeout)
	defer cancel()
	wait := dc.client.ContainerWait(waitCtx, created.ID, client.ContainerWaitOptions{
		Condition: container.WaitConditionNotRunning,
	})

	if _, err := dc.client.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
		logger.WithError(err).Warn("failed to start the helper that would chown the sandbox volume")
		return
	}

	select {
	case result := <-wait.Result:
		if result.Error != nil {
			logger.WithError(fmt.Errorf("%s", result.Error.Message)).Warn("the sandbox volume ownership helper failed")
			return
		}
		if result.StatusCode != 0 {
			logger.WithField("exit_code", result.StatusCode).Warn("the sandbox volume ownership helper exited unsuccessfully")
		}
	case err := <-wait.Error:
		logger.WithError(err).Warn("the sandbox volume ownership helper did not finish")
	case <-waitCtx.Done():
		logger.WithError(waitCtx.Err()).Warn("the sandbox volume ownership helper timed out")
	}
}
