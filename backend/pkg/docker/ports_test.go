package docker

import (
	"math/rand"
	"strconv"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPorts_AllocatePrimaryContainerPorts_ScansToTheNextFreePair(t *testing.T) {
	tests := map[string]struct {
		base     int
		flowID   int64
		occupied []int
		want     []int
	}{
		"the preferred pair when both ports are free": {
			base:   28000,
			flowID: 96,
			want:   []int{28192, 28193},
		},
		"the next pair when the preferred pair is busy": {
			base:     28000,
			flowID:   96,
			occupied: []int{28192, 28193},
			want:     []int{28194, 28195},
		},
		"the next pair when one preferred port is busy": {
			base:     28000,
			flowID:   96,
			occupied: []int{28193},
			want:     []int{28194, 28195},
		},
		"wrap to the start of the window": {
			base:     28000,
			flowID:   999,
			occupied: []int{29998, 29999},
			want:     []int{28000, 28001},
		},
		"the configured base is kept": {
			base:   30000,
			flowID: 96,
			want:   []int{30192, 30193},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			occupied := make(map[int]bool, len(tc.occupied))
			for _, port := range tc.occupied {
				occupied[port] = true
			}

			got, err := AllocatePrimaryContainerPorts(tc.base, tc.flowID, func(port int) bool {
				return occupied[port]
			})

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPorts_ReserveFlowPorts_SkipsPortsPublishedByAnotherContainer(t *testing.T) {
	dc, _ := newRunContainerClient(t)
	flowID := int64(5)

	var base int
	for range 50 {
		candidate := 30000 + rand.Intn(20000)
		preferred := GetPrimaryContainerPorts(candidate, flowID)
		if portsAreFree([]int{preferred[0], preferred[1], preferred[0] + 2, preferred[1] + 2}) {
			base = candidate
			break
		}
	}
	if base == 0 {
		t.Skip("no free port range available for the reservation test")
	}

	preferred := GetPrimaryContainerPorts(base, flowID)
	exposed := network.PortSet{}
	bindings := network.PortMap{}
	for _, port := range preferred {
		containerPort, ok := network.PortFrom(uint16(port), network.TCP)
		require.True(t, ok)
		exposed[containerPort] = struct{}{}
		bindings[containerPort] = []network.PortBinding{{HostPort: strconv.Itoa(port)}}
	}
	startSandbox(t, dc, &container.Config{Image: probeImage, ExposedPorts: exposed}, &container.HostConfig{
		PortBindings: bindings,
	})

	ports, release, err := reserveFlowPorts(t.Context(), dc.client, base, flowID)
	require.NoError(t, err)
	defer release()

	assert.Equal(t, []int{preferred[0] + 2, preferred[1] + 2}, ports)
}

func TestPorts_AllocatePrimaryContainerPorts_ReportsWhenTheWindowIsFull(t *testing.T) {
	occupied := make(map[int]bool, limitContainerPortsNumber)
	for port := BaseContainerPortsNumber; port < BaseContainerPortsNumber+limitContainerPortsNumber; port++ {
		occupied[port] = true
	}

	ports, err := AllocatePrimaryContainerPorts(BaseContainerPortsNumber, 96, func(port int) bool {
		return occupied[port]
	})

	require.Nil(t, ports)
	require.ErrorIs(t, err, ErrNoFreeContainerPorts)
	assert.Contains(t, err.Error(), "28000-29999")
	assert.Contains(t, err.Error(), "flow 96")
}
