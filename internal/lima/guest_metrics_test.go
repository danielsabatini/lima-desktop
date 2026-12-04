package lima

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClientGuestMetricsCommand(t *testing.T) {
	runner := &fakeRunner{result: Result{Stdout: fixture(t, "guest", "metrics-debian.txt")}}

	sample, err := Client{Runner: runner}.GuestMetrics(context.Background(), "dev")
	if err != nil {
		t.Fatalf("GuestMetrics() error = %v", err)
	}
	if !sample.CPUKnown || !sample.VCPUsKnown || sample.VCPUs != 2 ||
		!sample.MemoryKnown || !sample.RootStorageKnown || !sample.UptimeKnown {
		t.Fatalf("sample = %+v", sample)
	}

	command := runner.commands[0]
	wantPrefix := []string{"shell", "--start=false", "--workdir=/", "dev", "sh", "-c"}
	if len(command.Args) != 7 || !slices.Equal(command.Args[:6], wantPrefix) {
		t.Errorf("args = %q, want prefix %q + script", command.Args, wantPrefix)
	}
	if script := command.Args[len(command.Args)-1]; strings.Contains(script, "loadavg") || strings.Contains(script, "osrelease") {
		t.Errorf("script reads sources that are not shown: %q", script)
	}
	if command.Detached || command.StdoutLimit != 128<<10 {
		t.Errorf("command = %+v", command)
	}
	if runner.deadline <= 0 || runner.deadline > 15*time.Second {
		t.Errorf("deadline = %v", runner.deadline)
	}
}

func TestParseGuestMetricsDebian(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-debian.txt"))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	// 123456+200+34567+890123+1234+0+567+0 = 1050147; idle = 890123+1234 = 891357
	if got.CPU.Total != 1050147 || got.CPU.Idle != 891357 {
		t.Errorf("CPU = %+v", got.CPU)
	}
	if got.VCPUs != 2 {
		t.Errorf("VCPUs=%d", got.VCPUs)
	}
	if got.Memory != (GuestMemorySample{Total: 4026532 * 1024, Available: 2818572 * 1024}) {
		t.Errorf("Memory = %+v", got.Memory)
	}
	if got.RootStorage.Total != 10190136*1024 || got.RootStorage.Used != 3145728*1024 || got.RootStorage.Available != 6520120*1024 {
		t.Errorf("RootStorage = %+v", got.RootStorage)
	}
	if got.UptimeSeconds != 7265.43 {
		t.Errorf("Uptime=%v", got.UptimeSeconds)
	}
}

func TestParseGuestMetricsDebianActivity(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-debian.txt"))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if !got.DiskIOKnown || len(got.DiskIO) != 1 || got.DiskIO["vda"] != (GuestDiskCounters{ReadBytes: 409600 * 512, WriteBytes: 204800 * 512}) {
		t.Errorf("DiskIO = (%t, %+v)", got.DiskIOKnown, got.DiskIO)
	}
	if !got.NetIOKnown || len(got.NetIO) != 1 || got.NetIO["eth0"] != (GuestNetCounters{RXBytes: 104857600, TXBytes: 52428800}) {
		t.Errorf("NetIO = (%t, %+v)", got.NetIOKnown, got.NetIO)
	}
}

func TestParseGuestMetricsAlpine(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-alpine.txt"))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if got.VCPUs != 4 || got.RootStorage.Total != 19986432*1024 || !got.DiskIOKnown || !got.NetIOKnown {
		t.Errorf("Alpine sample = %+v", got)
	}
}

func TestParseGuestMetricsBlockAndNetFilters(t *testing.T) {
	// Without ===BLOCK===, fallback still filters partitions and virtual/stacked devices.
	raw := "===DISKSTATS===\n" +
		"   7 0 loop0 1 0 2 0 0 0 0 0 0 0 0\n" +
		" 253 0 dm-0 10 0 200 0 5 0 100 0 0 0 0\n" +
		" 259 0 nvme0n1 10 0 100 0 20 0 200 0 0 0 0\n" +
		" 259 1 nvme0n1p1 10 0 100 0 20 0 200 0 0 0 0\n" +
		"===NETDEV===\n" +
		"Inter-| Receive | Transmit\n" +
		" face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n" +
		"    lo: 9999 10 0 0 0 0 0 0 9999 10 0 0 0 0 0 0\n" +
		"docker0: 500 1 0 0 0 0 0 0 500 1 0 0 0 0 0 0\n" +
		"podman0: 500 1 0 0 0 0 0 0 500 1 0 0 0 0 0 0\n" +
		"virbr0: 500 1 0 0 0 0 0 0 500 1 0 0 0 0 0 0\n" +
		"cni-podman0: 500 1 0 0 0 0 0 0 500 1 0 0 0 0 0 0\n" +
		"lima0:12345 5 0 0 0 0 0 0 67890 8 0 0 0 0 0 0\n"
	got, err := ParseGuestMetrics([]byte(raw))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if !got.DiskIOKnown || len(got.DiskIO) != 1 || got.DiskIO["nvme0n1"].ReadBytes != 100*512 {
		t.Errorf("DiskIO = (%t, %+v)", got.DiskIOKnown, got.DiskIO)
	}
	if !got.NetIOKnown || len(got.NetIO) != 1 || got.NetIO["lima0"] != (GuestNetCounters{RXBytes: 12345, TXBytes: 67890}) {
		t.Errorf("NetIO = (%t, %+v)", got.NetIOKnown, got.NetIO)
	}
}

func TestParseGuestMetricsPartial(t *testing.T) {
	raw := "===STAT===\n===MEM===\nMemTotal: 1000 kB\nMemFree: 200 kB\nBuffers: 100 kB\nCached: 300 kB\n"
	got, err := ParseGuestMetrics([]byte(raw))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if got.CPUKnown || got.RootStorageKnown || got.UptimeKnown || !got.MemoryKnown {
		t.Errorf("partial flags = %+v", got)
	}
	if got.Memory.Available != 600*1024 {
		t.Errorf("fallback memory = %+v", got.Memory)
	}
}

func TestParseGuestMetricsInvalidInputs(t *testing.T) {
	nonRoot := "===ROOTFS===\nFilesystem 1024-blocks Used Available Capacity Mounted on\n/dev/sda1 1000 500 500 50% /mnt/shared\n"
	for _, raw := range []string{"", "garbage\nwithout markers\n", "===STAT===\ncpu invalid\n", nonRoot} {
		if _, err := ParseGuestMetrics([]byte(raw)); err == nil {
			t.Errorf("ParseGuestMetrics(%q) = nil, want error", raw)
		}
	}
}

func TestClientGuestMetricsFailures(t *testing.T) {
	runner := &fakeRunner{err: &ExitError{Code: 1}}
	if _, err := (Client{Runner: runner}).GuestMetrics(context.Background(), "dev"); err == nil {
		t.Fatal("expected error when runner fails")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || !structured.Retryable {
			t.Errorf("error = %v, want retryable structured Error", err)
		}
	}

	unsafe := &fakeRunner{}
	if _, err := (Client{Runner: unsafe}).GuestMetrics(context.Background(), "--start"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("GuestMetrics() error = %v, want ErrInvalidName", err)
	}
	if len(unsafe.commands) != 0 {
		t.Errorf("commands = %v, want none for invalid name", unsafe.commands)
	}
}
