package controller

import (
	"context"
	"errors"
	"sync"
	"testing"

	"crawlagi/pkg/config"
	"crawlagi/pkg/database"
	"crawlagi/pkg/docker"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type portRetryDocker struct {
	docker.DockerClient

	mx       sync.Mutex
	failures int
	calls    int
	err      error
}

func (d *portRetryDocker) RunContainer(
	ctx context.Context,
	_ string,
	_ database.ContainerType,
	_ int64,
	_ *container.Config,
	_ *container.HostConfig,
) (database.Container, error) {
	if err := ctx.Err(); err != nil {
		return database.Container{}, err
	}
	d.mx.Lock()
	defer d.mx.Unlock()
	d.calls++
	if d.calls <= d.failures {
		return database.Container{}, d.err
	}

	return database.Container{ID: 8, Status: database.ContainerStatusRunning}, nil
}

func (d *portRetryDocker) callsMade() int {
	d.mx.Lock()
	defer d.mx.Unlock()

	return d.calls
}

func TestSandbox_RunContainer_RetriesTheNextPortLaneOnABindFailure(t *testing.T) {
	bindErr := errors.New("failed to start container: Bind for 0.0.0.0:28164 failed: port is already allocated")

	t.Run("a transient bind failure clears on the same lane", func(t *testing.T) {
		original := &portRetryDocker{failures: 1, err: bindErr}
		var bases []int
		wrapper := newSandboxDocker(original, &config.Config{DockerPortsBase: 28000}, nil,
			func(_ context.Context, _ database.Querier, cfg *config.Config) (docker.DockerClient, error) {
				bases = append(bases, cfg.DockerPortsBase)

				return &portRetryDocker{}, nil
			})

		created, err := wrapper.RunContainer(
			t.Context(), "crawlagi-terminal-82", database.ContainerTypePrimary, 82,
			&container.Config{}, &container.HostConfig{},
		)

		require.NoError(t, err)
		assert.Equal(t, int64(8), created.ID)
		assert.Equal(t, 2, original.callsMade())
		assert.Empty(t, bases, "the flow kept its advertised port pair")
	})

	t.Run("a held port moves the flow to the next lane", func(t *testing.T) {
		original := &portRetryDocker{failures: 2, err: bindErr}
		firstLane := &portRetryDocker{failures: 1, err: bindErr}
		secondLane := &portRetryDocker{}
		clients := []docker.DockerClient{firstLane, secondLane}
		var bases []int

		wrapper := newSandboxDocker(original, &config.Config{DockerPortsBase: 28000}, nil,
			func(_ context.Context, _ database.Querier, cfg *config.Config) (docker.DockerClient, error) {
				bases = append(bases, cfg.DockerPortsBase)
				client := clients[0]
				clients = clients[1:]

				return client, nil
			})

		created, err := wrapper.RunContainer(
			t.Context(), "crawlagi-terminal-82", database.ContainerTypePrimary, 82,
			&container.Config{}, &container.HostConfig{},
		)

		require.NoError(t, err)
		assert.Equal(t, int64(8), created.ID)
		assert.Equal(t, 2, original.callsMade())
		assert.Equal(t, 1, firstLane.callsMade())
		assert.Equal(t, 1, secondLane.callsMade())
		assert.Equal(t, []int{28002, 28004}, bases, "each retry moves to the next free port lane")
	})
}
