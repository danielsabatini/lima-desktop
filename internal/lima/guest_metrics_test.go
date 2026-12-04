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
	if !sample.CPUKnown || !sample.VCPUsKnown || sample.VCPUs != 2 || !sample.LoadKnown ||
		!sample.MemoryKnown || !sample.Memory.SwapKnown || !sample.RootStorageKnown ||
		!sample.KernelKnown || !sample.UptimeKnown {
		t.Fatalf("sample = %+v", sample)
	}

	command := runner.commands[0]
	wantPrefix := []string{"shell", "--start=false", "--workdir=/", "dev", "sh", "-c"}
	if len(command.Args) != 7 || !slices.Equal(command.Args[:6], wantPrefix) {
		t.Errorf("args = %q, want prefix %q + script", command.Args, wantPrefix)
	}
	if command.Detached || command.StdoutLimit != 128<<10 {
		t.Errorf("command = %+v", command)
	}
	if runner.deadline <= 0 || runner.deadline > 15*time.Second {
		t.Errorf("deadline = %v", runner.deadline)
	}
}

func TestParseGuestMetricsDebian(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-debian.txt"), Redactor{})
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	// 123456+200+34567+890123+1234+0+567+0 = 1050147; idle = 890123+1234 = 891357
	if got.CPU.Total != 1050147 || got.CPU.Idle != 891357 {
		t.Errorf("CPU = %+v", got.CPU)
	}
	if got.VCPUs != 2 || got.Load != (GuestLoadAverage{One: 0.42, Five: 0.35, Fifteen: 0.28}) {
		t.Errorf("VCPUs=%d Load=%+v", got.VCPUs, got.Load)
	}
	if got.Memory.Total != 4026532*1024 || got.Memory.Available != 2818572*1024 ||
		!got.Memory.SwapKnown || got.Memory.SwapTotal != 1048572*1024 || got.Memory.SwapFree != 900000*1024 {
		t.Errorf("Memory = %+v", got.Memory)
	}
	if got.RootStorage.Total != 10190136*1024 || got.RootStorage.Used != 3145728*1024 || got.RootStorage.Available != 6520120*1024 {
		t.Errorf("RootStorage = %+v", got.RootStorage)
	}
	if got.Kernel != "6.12.12-amd64" || got.UptimeSeconds != 7265.43 {
		t.Errorf("Kernel=%q Uptime=%v", got.Kernel, got.UptimeSeconds)
	}
}

func TestParseGuestMetricsDebianActivity(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-debian.txt"), Redactor{})
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if !got.PerCPUKnown || len(got.PerCPU) != 2 || got.PerCPU[0].Total != 525072 || got.PerCPU[1].Total != 525075 {
		t.Errorf("PerCPU = (%t, %+v)", got.PerCPUKnown, got.PerCPU)
	}
	if !got.DiskIOKnown || len(got.DiskIO) != 1 || got.DiskIO["vda"] != (GuestDiskCounters{ReadBytes: 409600 * 512, WriteBytes: 204800 * 512}) {
		t.Errorf("DiskIO = (%t, %+v)", got.DiskIOKnown, got.DiskIO)
	}
	if !got.NetIOKnown || len(got.NetIO) != 1 || got.NetIO["eth0"] != (GuestNetCounters{RXBytes: 104857600, TXBytes: 52428800}) {
		t.Errorf("NetIO = (%t, %+v)", got.NetIOKnown, got.NetIO)
	}
}

func TestParseGuestMetricsAlpineNoSwap(t *testing.T) {
	got, err := ParseGuestMetrics(fixture(t, "guest", "metrics-alpine-noswap.txt"), Redactor{})
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if got.VCPUs != 4 || !got.Memory.SwapKnown || got.Memory.SwapTotal != 0 || got.Memory.SwapFree != 0 {
		t.Errorf("Alpine sample = %+v", got)
	}
	if got.Kernel != "6.12.15-0-virt" || got.RootStorage.Total != 19986432*1024 {
		t.Errorf("Alpine root/kernel = %+v", got)
	}
	if !got.PerCPUKnown || len(got.PerCPU) != 4 || !got.DiskIOKnown || !got.NetIOKnown {
		t.Errorf("Alpine activity flags = perCPU:%t(%d) disk:%t net:%t", got.PerCPUKnown, len(got.PerCPU), got.DiskIOKnown, got.NetIOKnown)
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
	got, err := ParseGuestMetrics([]byte(raw), Redactor{})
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

func TestParseGuestMetricsPartialAndSanitized(t *testing.T) {
	raw := "===STAT===\n===MEM===\nMemTotal: 1000 kB\nMemFree: 200 kB\nBuffers: 100 kB\nCached: 300 kB\n===KERNEL===\n6.8.0\n"
	got, err := ParseGuestMetrics([]byte(raw), Redactor{})
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if got.CPUKnown || got.LoadKnown || got.RootStorageKnown || got.UptimeKnown || !got.MemoryKnown || !got.KernelKnown {
		t.Errorf("partial flags = %+v", got)
	}
	if got.Memory.Available != 600*1024 || got.Memory.SwapKnown {
		t.Errorf("fallback memory = %+v", got.Memory)
	}

	dirty := "===KERNEL===\n\x1b[31m6.12.0-/home/alice/kernel\x00" + strings.Repeat("a", 120) + "\n"
	sanitized, err := ParseGuestMetrics([]byte(dirty), NewRedactor("/home/alice", ""))
	if err != nil {
		t.Fatalf("ParseGuestMetrics() error = %v", err)
	}
	if strings.ContainsRune(sanitized.Kernel, '\x1b') || strings.Contains(sanitized.Kernel, "/home/alice") || len([]rune(sanitized.Kernel)) > 80 {
		t.Errorf("unsanitized kernel = %q", sanitized.Kernel)
	}
	if !strings.Contains(sanitized.Kernel, "~/kernel") {
		t.Errorf("expected redacted home path in kernel = %q", sanitized.Kernel)
	}
}

func TestParseGuestMetricsInvalidInputs(t *testing.T) {
	nonRoot := "===ROOTFS===\nFilesystem 1024-blocks Used Available Capacity Mounted on\n/dev/sda1 1000 500 500 50% /mnt/shared\n"
	for _, raw := range []string{"", "garbage\nwithout markers\n", "===STAT===\ncpu invalid\n===LOAD===\n-1 0 0\n", nonRoot} {
		if _, err := ParseGuestMetrics([]byte(raw), Redactor{}); err == nil {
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
