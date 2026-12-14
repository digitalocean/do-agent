//go:build !nofilesystem && (linux || freebsd || openbsd || darwin || dragonfly)
// +build !nofilesystem
// +build linux freebsd openbsd darwin dragonfly

package collector

import "testing"

func mountStat(device, mountPoint, fsType, options, deviceError string, ro float64) filesystemStats {
	return filesystemStats{
		labels: filesystemLabels{
			device:      device,
			mountPoint:  mountPoint,
			fsType:      fsType,
			options:     options,
			deviceError: deviceError,
		},
		ro: ro,
	}
}

// TestDedupeExportedMountsCollapsesOptionsOnlyDifference reproduces the
// duplicate-metric trigger: the same mountpoint listed twice with different
// mount options (bind mount + remount) produces identical exported labels.
func TestDedupeExportedMountsCollapsesOptionsOnlyDifference(t *testing.T) {
	stats := []filesystemStats{
		mountStat("/dev/vda1", "/", "ext4", "rw,relatime", "", 0),
		mountStat("/dev/vda1", "/", "ext4", "ro,relatime", "", 1),
	}

	got := dedupeExportedMounts(stats)

	if len(got) != 1 {
		t.Fatalf("want 1 entry, got %d: %+v", len(got), got)
	}
	if got[0].labels.options != "rw,relatime" {
		t.Fatalf("want the first entry to win, got options %q", got[0].labels.options)
	}
}

// TestDedupeExportedMountsKeepsDistinctLabels ensures only mounts whose
// exported label set actually collides are dropped.
func TestDedupeExportedMountsKeepsDistinctLabels(t *testing.T) {
	stats := []filesystemStats{
		mountStat("/dev/vda1", "/", "ext4", "rw", "", 0),
		mountStat("/dev/vda1", "/home", "ext4", "rw", "", 0),        // same device, different mountpoint
		mountStat("/dev/vda1", "/", "xfs", "rw", "", 0),             // same device+mountpoint, different fstype
		mountStat("/dev/vda1", "/", "ext4", "rw", "stat failed", 0), // same labels except device_error
	}

	if got := dedupeExportedMounts(stats); len(got) != len(stats) {
		t.Fatalf("want all %d distinct label sets kept, got %d: %+v", len(stats), len(got), got)
	}
}

// TestDedupeExportedMountsKeepsEmptyDevices covers pseudo filesystems with no
// device string: they are deduped by mountpoint, not collapsed into one.
func TestDedupeExportedMountsKeepsEmptyDevices(t *testing.T) {
	stats := []filesystemStats{
		mountStat("", "/proc", "proc", "rw", "", 0),
		mountStat("", "/sys", "sysfs", "rw", "", 0),
		mountStat("", "/proc", "proc", "ro", "", 0),
	}

	if got := dedupeExportedMounts(stats); len(got) != 2 {
		t.Fatalf("want 2 entries (proc and sys), got %d: %+v", len(got), got)
	}
}

func TestDedupeExportedMountsEmptyInput(t *testing.T) {
	if got := dedupeExportedMounts(nil); len(got) != 0 {
		t.Fatalf("want empty result, got %+v", got)
	}
}
