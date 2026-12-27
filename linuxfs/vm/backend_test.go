// SPDX-License-Identifier: GPL-3.0-or-later
package vm

import "testing"

func safeCapabilities() BackendCapabilities {
	return BackendCapabilities{Available: true}
}

func safeLaunchConfig() LaunchConfig {
	return LaunchConfig{VCPUs: 1, MemoryMiB: 128, BootImagePath: "fixture.img", BootImageReadOnly: true}
}

func TestLaunchConfigAcceptsMinimalDenyByDefaultRequest(t *testing.T) {
	if err := safeLaunchConfig().Validate(safeCapabilities()); err != nil {
		t.Fatalf("expected minimal safe request to validate: %v", err)
	}
}

func TestLaunchConfigRejectsUnavailableBackend(t *testing.T) {
	if err := safeLaunchConfig().Validate(BackendCapabilities{}); err == nil {
		t.Fatal("expected unavailable backend to be rejected")
	}
}

func TestLaunchConfigRequiresPositiveResourcesAndReadOnlyBootImage(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*LaunchConfig)
	}{
		{"zero vcpus", func(c *LaunchConfig) { c.VCPUs = 0 }},
		{"zero memory", func(c *LaunchConfig) { c.MemoryMiB = 0 }},
		{"missing boot image", func(c *LaunchConfig) { c.BootImagePath = "" }},
		{"writable boot image", func(c *LaunchConfig) { c.BootImageReadOnly = false }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := safeLaunchConfig()
			tc.mutate(&c)
			if err := c.Validate(safeCapabilities()); err == nil {
				t.Fatal("expected invalid config to be rejected")
			}
		})
	}
}

func TestLaunchConfigDeniesNetworkSharesDevicesAndForwardsByDefault(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*LaunchConfig)
	}{
		{"outbound network", func(c *LaunchConfig) { c.Network = NetworkOutbound }},
		{"host share", func(c *LaunchConfig) { c.HostShares = []HostShare{{HostPath: "/host", GuestPath: "/guest", ReadOnly: true}} }},
		{"writable host share", func(c *LaunchConfig) { c.HostShares = []HostShare{{HostPath: "/host", GuestPath: "/guest", ReadOnly: false}} }},
		{"host block device", func(c *LaunchConfig) { c.HostBlockDevices = []HostBlockDevice{{HostPath: "/dev/sdb", ReadOnly: true}} }},
		{"port forward", func(c *LaunchConfig) { c.PortForwards = []PortForward{{Protocol: "tcp", HostPort: 10022, GuestPort: 22}} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := safeLaunchConfig()
			tc.mutate(&c)
			if err := c.Validate(safeCapabilities()); err == nil {
				t.Fatal("expected capability-denied request to be rejected")
			}
		})
	}
}

func TestLaunchConfigRequiresExplicitWritableDeviceCapability(t *testing.T) {
	c := safeLaunchConfig()
	c.HostBlockDevices = []HostBlockDevice{{HostPath: "/dev/example", ReadOnly: false}}
	caps := BackendCapabilities{Available: true, HostBlockDevices: true}
	if err := c.Validate(caps); err == nil {
		t.Fatal("expected writable device to be denied")
	}
	caps.WritableHostBlockDevices = true
	if err := c.Validate(caps); err != nil {
		t.Fatalf("expected explicitly capable backend to accept request: %v", err)
	}
}

func TestLaunchConfigRejectsInvalidPortForward(t *testing.T) {
	c := safeLaunchConfig()
	c.PortForwards = []PortForward{{Protocol: "icmp", HostPort: 1, GuestPort: 1}}
	caps := BackendCapabilities{Available: true, InboundNetwork: true}
	if err := c.Validate(caps); err == nil {
		t.Fatal("expected invalid protocol to be rejected")
	}
}
