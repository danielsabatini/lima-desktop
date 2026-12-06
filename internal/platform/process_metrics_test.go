package platform

import "testing"

func TestParseProcStatAndMemoryFiles(t *testing.T) {
	// Process name containing spaces and closing parenthesis must parse safely.
	line := []byte("4210 (qemu-system (x86)) S 4200 4200 100 0 -1 4194304 100 0 0 0 150 45 99 88 20 0 4 0 987654 0 0\n")
	entry, ok := parseProcStatLine(line)
	if !ok {
		t.Fatal("parseProcStatLine() ok = false, want true")
	}
	if entry.ppid != 4200 || entry.cpuTicks != 195 || entry.startTime != 987654 {
		t.Errorf("parseProcStatLine() = %+v, want ppid=4200 cpuTicks=195 startTime=987654", entry)
	}

	if _, ok := parseProcStatLine([]byte("123 (bad) R 1\n")); ok {
		t.Error("expected false for truncated /proc/<pid>/stat")
	}

	pss, ok := parseSmapsRollupPSS([]byte("Rss: 4096 kB\nPss: 1536 kB\nShared_Clean: 2048 kB\n"))
	if !ok || pss != 1536*1024 {
		t.Errorf("parseSmapsRollupPSS() = (%d, %t), want %d", pss, ok, 1536*1024)
	}
	if _, ok := parseSmapsRollupPSS([]byte("Rss: 4096 kB\n")); ok {
		t.Error("expected false when Pss line is absent")
	}

	rss, ok := parseStatmRSS([]byte("1024 256 128 10 0 100 0\n"), 4096)
	if !ok || rss != 256*4096 {
		t.Errorf("parseStatmRSS() = (%d, %t), want %d", rss, ok, 256*4096)
	}
}

func TestExpandProcessTree(t *testing.T) {
	table := map[int]procStatEntry{
		100: {ppid: 1, cpuTicks: 50, startTime: 10},
		200: {ppid: 100, cpuTicks: 300, startTime: 20},
		201: {ppid: 100, cpuTicks: 40, startTime: 21},
		300: {ppid: 200, cpuTicks: 10, startTime: 30},
		999: {ppid: 1, cpuTicks: 500, startTime: 40}, // unrelated process
	}
	tree := expandProcessTree([]int{100}, table)
	if len(tree) != 4 {
		t.Fatalf("expandProcessTree() = %+v, want 4 processes", tree)
	}
	if tree[0].PID != 100 || tree[1].PID != 200 || tree[2].PID != 201 || tree[3].PID != 300 {
		t.Errorf("sorted PIDs = %+v", tree)
	}
}
