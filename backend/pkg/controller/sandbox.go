package controller

import (
	"context"
	"strings"

	"crawlagi/pkg/config"
	"crawlagi/pkg/database"
	"crawlagi/pkg/docker"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/sirupsen/logrus"
)

const (
	sandboxPortWindow   = 2000
	sandboxPortRetries  = 2
	sandboxPortsPerFlow = 2
)

// sandboxDocker retries a container launch on the next port lane when the
// flow's usual pair is held by something the allocator cannot see, such as a
// host service outside Docker. The pair RunContainer actually assigns is
// persisted on the container row, so a lane shift does not misadvertise it.
type sandboxDocker struct {
	docker.DockerClient

	cfg       *config.Config
	db        database.Querier
	newClient func(context.Context, database.Querier, *config.Config) (docker.DockerClient, error)
}

func newSandboxDocker(
	base docker.DockerClient,
	cfg *config.Config,
	db database.Querier,
	newClient func(context.Context, database.Querier, *config.Config) (docker.DockerClient, error),
) *sandboxDocker {
	return &sandboxDocker{
		DockerClient: base,
		cfg:          cfg,
		db:           db,
		newClient:    newClient,
	}
}

func (d *sandboxDocker) RunContainer(
	ctx context.Context,
	containerName string,
	containerType database.ContainerType,
	flowID int64,
	cfg *container.Config,
	hostConfig *container.HostConfig,
) (database.Container, error) {
	created, err := d.DockerClient.RunContainer(
		ctx, containerName, containerType, flowID, cloneContainerConfig(cfg), cloneHostConfig(hostConfig),
	)
	if err == nil || !isPortAllocationError(err) {
		return created, err
	}

	// The holder may be on its way out, so the same lane is worth one more try
	// before moving the flow to another port pair.
	created, err = d.DockerClient.RunContainer(
		ctx, containerName, containerType, flowID, cloneContainerConfig(cfg), cloneHostConfig(hostConfig),
	)
	if err == nil || !isPortAllocationError(err) {
		return created, err
	}

	for lane := 1; lane <= sandboxPortRetries && isPortAllocationError(err); lane++ {
		portsCfg := d.configForPortLane(lane)
		client, clientErr := d.clientForPorts(ctx, portsCfg)
		if clientErr != nil {
			logrus.WithContext(ctx).WithError(clientErr).WithField("flow_id", flowID).
				Warn("failed to open a docker client for the next port lane")
			continue
		}

		created, err = client.RunContainer(
			ctx, containerName, containerType, flowID, cloneContainerConfig(cfg), cloneHostConfig(hostConfig),
		)
	}

	return created, err
}

func (d *sandboxDocker) clientForPorts(
	ctx context.Context,
	cfg *config.Config,
) (docker.DockerClient, error) {
	if d.newClient != nil {
		return d.newClient(ctx, d.db, cfg)
	}

	return docker.NewDockerClient(ctx, d.db, cfg)
}

func (d *sandboxDocker) configForPortLane(lane int) *config.Config {
	var cfg config.Config
	if d.cfg != nil {
		cfg = *d.cfg
	}

	base := cfg.WorkerPortsBase()
	if base <= 0 || base > 65535-sandboxPortWindow {
		base = docker.BaseContainerPortsNumber
	}
	cfg.DockerPortsBase = base + lane*sandboxPortsPerFlow
	// Building the alternate client must not repeat the startup sandbox probe;
	// its answer is the one the original client already reported.
	cfg.DockerInsidePolicyTests = false

	return &cfg
}

func isPortAllocationError(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())

	return strings.Contains(message, "port is already allocated") || strings.Contains(message, "bind for ")
}

func cloneContainerConfig(cfg *container.Config) *container.Config {
	if cfg == nil {
		return nil
	}

	clone := *cfg
	clone.Env = append([]string(nil), cfg.Env...)
	clone.Cmd = append([]string(nil), cfg.Cmd...)
	clone.Entrypoint = append([]string(nil), cfg.Entrypoint...)
	if cfg.Labels != nil {
		clone.Labels = make(map[string]string, len(cfg.Labels))
		for key, value := range cfg.Labels {
			clone.Labels[key] = value
		}
	}
	if cfg.ExposedPorts != nil {
		clone.ExposedPorts = make(network.PortSet, len(cfg.ExposedPorts))
		for port := range cfg.ExposedPorts {
			clone.ExposedPorts[port] = struct{}{}
		}
	}

	return &clone
}

func cloneHostConfig(cfg *container.HostConfig) *container.HostConfig {
	if cfg == nil {
		return nil
	}

	clone := *cfg
	clone.Binds = append([]string(nil), cfg.Binds...)
	clone.CapAdd = append([]string(nil), cfg.CapAdd...)
	clone.CapDrop = append([]string(nil), cfg.CapDrop...)
	if cfg.PortBindings != nil {
		clone.PortBindings = make(network.PortMap, len(cfg.PortBindings))
		for port, bindings := range cfg.PortBindings {
			clone.PortBindings[port] = append([]network.PortBinding(nil), bindings...)
		}
	}

	return &clone
}
