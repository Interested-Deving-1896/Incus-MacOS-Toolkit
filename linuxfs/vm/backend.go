// SPDX-License-Identifier: GPL-3.0-or-later
//
// Backend-neutral hypervisor contract. This file deliberately contains no
// backend implementation and does not alter the existing QEMU launch path.
package vm

import (
	"context"
	"fmt"
)

// HypervisorBackend manages guest execution. It is intentionally distinct
// from Provider, which selects a guest distribution and its cloud image.
type HypervisorBackend interface {
	ID() BackendID
	Probe(context.Context) (BackendCapabilities, error)
	Start(context.Context, LaunchConfig) (HypervisorInstance, error)
}

// HypervisorInstance represents one backend-owned guest lifecycle.
type HypervisorInstance interface {
	ID() string
	WaitReady(context.Context) error
	Wait(context.Context) (ExitStatus, error)
	Stop(context.Context) error
}

// BackendID identifies the lifecycle owner; IDs must not be interchanged
// between Incus-managed instances and standalone VMM processes.
type BackendID string

const (
	BackendQEMU    BackendID = "qemu"
	BackendLibkrun BackendID = "libkrun"
	BackendIncus   BackendID = "incus"
)

// BackendCapabilities contains positively established capabilities only.
// A false or unknown feature is treated as unavailable.
type BackendCapabilities struct {
	HostOS                    string
	HostArch                  string
	Accelerator               string
	Available                 bool
	OutboundNetwork           bool
	InboundNetwork            bool
	HostShares                bool
	WritableHostShares        bool
	HostBlockDevices          bool
	WritableHostBlockDevices  bool
}

// NetworkPolicy is deny-by-default. Inbound forwarding is modeled separately
// because it grants a host-reachable service path into the guest.
type NetworkPolicy string

const (
	NetworkDisabled NetworkPolicy = "disabled"
	NetworkOutbound NetworkPolicy = "outbound"
)

// LaunchConfig describes only explicitly requested guest resources.
type LaunchConfig struct {
	VCPUs             uint32
	MemoryMiB         uint32
	BootImagePath     string
	BootImageReadOnly bool
	ScratchImagePath  string
	Network           NetworkPolicy
	HostShares        []HostShare
	HostBlockDevices  []HostBlockDevice
	PortForwards      []PortForward
}

type HostShare struct {
	HostPath  string
	GuestPath string
	ReadOnly  bool
}

type HostBlockDevice struct {
	HostPath string
	ReadOnly bool
}

type PortForward struct {
	Protocol     string
	HostAddress  string
	HostPort     uint16
	GuestAddress string
	GuestPort    uint16
}

type ExitStatus struct {
	Code   int
	Signal string
	Clean  bool
}

// Validate checks a launch request against positively probed capabilities.
// It performs no filesystem, device, network, or host configuration changes.
func (c LaunchConfig) Validate(caps BackendCapabilities) error {
	if !caps.Available {
		return fmt.Errorf("hypervisor backend is unavailable")
	}
	if c.VCPUs == 0 {
		return fmt.Errorf("vCPU count must be greater than zero")
	}
	if c.MemoryMiB == 0 {
		return fmt.Errorf("memory must be greater than zero")
	}
	if c.BootImagePath == "" {
		return fmt.Errorf("boot image path is required")
	}
	if !c.BootImageReadOnly {
		return fmt.Errorf("boot image must be explicitly read-only")
	}
	if c.Network == "" {
		c.Network = NetworkDisabled
	}
	switch c.Network {
	case NetworkDisabled:
	case NetworkOutbound:
		if !caps.OutboundNetwork {
			return fmt.Errorf("backend does not support outbound networking")
		}
	default:
		return fmt.Errorf("unsupported network policy %q", c.Network)
	}
	if len(c.HostShares) > 0 && !caps.HostShares {
		return fmt.Errorf("backend does not support host filesystem shares")
	}
	for i, share := range c.HostShares {
		if share.HostPath == "" || share.GuestPath == "" {
			return fmt.Errorf("host share %d requires host and guest paths", i)
		}
		if !share.ReadOnly && !caps.WritableHostShares {
			return fmt.Errorf("writable host share %d is not permitted", i)
		}
	}
	if len(c.HostBlockDevices) > 0 && !caps.HostBlockDevices {
		return fmt.Errorf("backend does not support host block devices")
	}
	for i, device := range c.HostBlockDevices {
		if device.HostPath == "" {
			return fmt.Errorf("host block device %d requires a host path", i)
		}
		if !device.ReadOnly && !caps.WritableHostBlockDevices {
			return fmt.Errorf("writable host block device %d is not permitted", i)
		}
	}
	if len(c.PortForwards) > 0 && !caps.InboundNetwork {
		return fmt.Errorf("backend does not support inbound port forwarding")
	}
	for i, forward := range c.PortForwards {
		if forward.Protocol != "tcp" && forward.Protocol != "udp" {
			return fmt.Errorf("port forward %d has unsupported protocol %q", i, forward.Protocol)
		}
		if forward.HostPort == 0 || forward.GuestPort == 0 {
			return fmt.Errorf("port forward %d requires non-zero host and guest ports", i)
		}
	}
	return nil
}
