package docker

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/moby/moby/client"
)

var ErrNoFreeContainerPorts = errors.New("no free host port pair available")

const containerPortSlots = limitContainerPortsNumber / containerPortsNumber

var (
	portReservationsMX sync.Mutex
	portReservations   = make(map[int]struct{})
)

func normalizePortsBase(portsBase int) int {
	if portsBase <= 0 || portsBase > (65535-limitContainerPortsNumber) {
		return BaseContainerPortsNumber
	}

	return portsBase
}

// AllocatePrimaryContainerPorts returns the flow's preferred pair when both
// ports are free, otherwise the next free pair in the allocation window. The
// scan is per slot (two consecutive ports), so a flow never shares one port
// with another flow.
func AllocatePrimaryContainerPorts(portsBase int, flowID int64, occupied func(int) bool) ([]int, error) {
	portsBase = normalizePortsBase(portsBase)

	start := int(flowID) % containerPortSlots
	if start < 0 {
		start += containerPortSlots
	}

	for offset := range containerPortSlots {
		slot := (start + offset) % containerPortSlots
		first := portsBase + slot*containerPortsNumber
		second := first + 1
		if occupied != nil && (occupied(first) || occupied(second)) {
			continue
		}

		return []int{first, second}, nil
	}

	return nil, fmt.Errorf("%w in the range %d-%d for flow %d",
		ErrNoFreeContainerPorts, portsBase, portsBase+limitContainerPortsNumber-1, flowID)
}

func publishedHostPorts(ctx context.Context, cli *client.Client) (map[int]bool, error) {
	list, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers for host port allocation: %w", err)
	}

	occupied := make(map[int]bool)
	for _, item := range list.Items {
		for _, port := range item.Ports {
			if port.PublicPort == 0 || (port.Type != "" && port.Type != "tcp") {
				continue
			}
			occupied[int(port.PublicPort)] = true
		}
	}

	return occupied, nil
}

func reserveFlowPorts(ctx context.Context, cli *client.Client, portsBase int, flowID int64) ([]int, func(), error) {
	portReservationsMX.Lock()
	defer portReservationsMX.Unlock()

	occupied, err := publishedHostPorts(ctx, cli)
	if err != nil {
		return nil, nil, err
	}
	for port := range portReservations {
		occupied[port] = true
	}

	ports, err := AllocatePrimaryContainerPorts(portsBase, flowID, func(port int) bool {
		return occupied[port]
	})
	if err != nil {
		return nil, nil, err
	}

	for _, port := range ports {
		portReservations[port] = struct{}{}
	}
	release := func() {
		portReservationsMX.Lock()
		defer portReservationsMX.Unlock()
		for _, port := range ports {
			delete(portReservations, port)
		}
	}

	return ports, release, nil
}
