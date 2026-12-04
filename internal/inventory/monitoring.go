package inventory

import (
	"math"
	"sync"
	"time"

	"lima-desktop/internal/lima"
)

// maxSampleGap discards CPU baselines across host suspend or large clock jumps.
const maxSampleGap = 30 * time.Second

// CollectionStatus classifies the operational state of a monitoring target.
type CollectionStatus string

// CollectionStatus values reported by HostSnapshot and InstanceMonitorSnapshot.
const (
	MonitorDisabled      CollectionStatus = "disabled"
	MonitorIdle          CollectionStatus = "idle"
	MonitorNotRunning    CollectionStatus = "not-running"
	MonitorStarting      CollectionStatus = "starting"
	MonitorUnsupportedOS CollectionStatus = "unsupported-os"
	MonitorCollecting    CollectionStatus = "collecting"
	MonitorCurrent       CollectionStatus = "current"
	MonitorStale         CollectionStatus = "stale"
	MonitorFailed        CollectionStatus = "failed"
)

// MetricPercent holds a normalized percentage in [0, 100] when Known is true.
type MetricPercent struct {
	Value float64
	Known bool
}

// MemoryUsage holds memory consumption in bytes. Used excludes reclaimable caches.
type MemoryUsage struct {
	Total     uint64
	Used      uint64
	Available uint64
	Percent   float64
	Known     bool
}

// SwapUsage distinguishes confirmed absence of swap (Known && Total == 0) from
// unreadable swap information (!Known).
type SwapUsage struct {
	Total uint64
	Used  uint64
	Known bool
}

// StorageUsage holds filesystem capacity and usage in bytes.
type StorageUsage struct {
	Total     uint64
	Used      uint64
	Available uint64
	Percent   float64
	Known     bool
}

// LoadAverage holds 1, 5 and 15 minute guest load averages.
type LoadAverage struct {
	One     float64
	Five    float64
	Fifteen float64
}

// CPUTicks holds cumulative CPU counters.
type CPUTicks struct {
	Total uint64
	Idle  uint64
}

// HostSample is a single raw host reading decoupled from OS-specific APIs.
type HostSample struct {
	LogicalCPUs      int
	CPUTotal         uint64
	CPUIdle          uint64
	CPUKnown         bool
	MemTotal         uint64
	MemAvailable     uint64
	MemoryKnown      bool
	StorageTotal     uint64
	StorageUsed      uint64
	StorageAvailable uint64
	StorageKnown     bool
}

// GuestSample is a single raw guest reading decoupled from command parsing.
type GuestSample struct {
	CPUTotal         uint64
	CPUIdle          uint64
	CPUKnown         bool
	VCPUs            int
	VCPUsKnown       bool
	Load             LoadAverage
	LoadKnown        bool
	MemTotal         uint64
	MemAvailable     uint64
	MemoryKnown      bool
	SwapTotal        uint64
	SwapFree         uint64
	SwapKnown        bool
	StorageTotal     uint64
	StorageUsed      uint64
	StorageAvailable uint64
	StorageKnown     bool
	Kernel           string
	KernelKnown      bool
	UptimeSeconds    float64
	UptimeKnown      bool
}

// HostSnapshot holds the latest evaluated host metrics and collection status.
type HostSnapshot struct {
	Enabled          bool
	Status           CollectionStatus
	LogicalCPUs      int
	LogicalCPUsKnown bool
	CPUPercent       MetricPercent
	Memory           MemoryUsage
	Storage          StorageUsage
	LastUpdated      time.Time
	Error            string
}

// AllocationSummary consolidates configured instance allocations against host capacity.
type AllocationSummary struct {
	InstancesKnown       bool
	TotalInstances       int
	RunningInstances     int
	StoppedInstances     int
	RunningCPUs          int
	RunningCPUsPartial   bool
	RunningMemory        uint64
	RunningMemoryPartial bool
	HostCPUs             int
	HostCPUsKnown        bool
	HostMemory           uint64
	HostMemoryKnown      bool
	CPUsOvercommitted    bool
	MemoryOvercommitted  bool
}

// InstanceMonitorSnapshot holds the latest evaluated metrics for the selected instance.
type InstanceMonitorSnapshot struct {
	Enabled         bool
	InstanceName    string
	Status          CollectionStatus
	CPUPercent      MetricPercent
	GuestVCPUs      int
	GuestVCPUsKnown bool
	Load            LoadAverage
	LoadKnown       bool
	Memory          MemoryUsage
	Swap            SwapUsage
	RootStorage     StorageUsage
	HostDiskBytes   uint64
	HostDiskKnown   bool
	Kernel          string
	KernelKnown     bool
	Uptime          time.Duration
	UptimeKnown     bool
	LastUpdated     time.Time
	Error           string
}

// CPUPercent calculates normalized CPU utilization in [0, 100] from two
// cumulative counter samples. Invalid time deltas, counter resets and large
// gaps return Known = false.
func CPUPercent(prevTotal, prevIdle, currTotal, currIdle uint64, gap time.Duration) MetricPercent {
	if gap <= 0 || gap > maxSampleGap {
		return MetricPercent{}
	}
	if currTotal <= prevTotal || currIdle < prevIdle {
		return MetricPercent{}
	}
	deltaTotal := currTotal - prevTotal
	deltaIdle := currIdle - prevIdle
	if deltaIdle > deltaTotal {
		return MetricPercent{}
	}
	pct := float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
	pct = max(0, min(100, pct))
	return MetricPercent{Value: pct, Known: true}
}

// ComputeMemoryUsage derives used memory and percentage from total and available bytes.
func ComputeMemoryUsage(total, available uint64) MemoryUsage {
	if total == 0 {
		return MemoryUsage{}
	}
	avail := min(available, total)
	used := total - avail
	return MemoryUsage{
		Total:     total,
		Used:      used,
		Available: avail,
		Percent:   float64(used) / float64(total) * 100,
		Known:     true,
	}
}

// ComputeSwapUsage computes swap usage while preserving confirmed zero swap.
func ComputeSwapUsage(total, free uint64, known bool) SwapUsage {
	if !known {
		return SwapUsage{}
	}
	if total == 0 {
		return SwapUsage{Known: true}
	}
	freeClamped := min(free, total)
	return SwapUsage{
		Total: total,
		Used:  total - freeClamped,
		Known: true,
	}
}

// ComputeStorageUsage computes filesystem usage using used/(used+available) so
// reserved root blocks align with POSIX df percentages.
func ComputeStorageUsage(total, used, available uint64) StorageUsage {
	if total == 0 {
		return StorageUsage{}
	}
	var pct float64
	if denom := used + available; denom > 0 {
		pct = float64(used) / float64(denom) * 100
	} else {
		pct = float64(min(used, total)) / float64(total) * 100
	}
	return StorageUsage{
		Total:     total,
		Used:      used,
		Available: available,
		Percent:   max(0, min(100, pct)),
		Known:     true,
	}
}

// BuildAllocationSummary totals configured resources across running instances
// and compares them to physical host capacity without treating them as live usage.
func BuildAllocationSummary(
	instances []lima.Instance, instancesKnown bool,
	hostCPUs int, hostCPUsKnown bool,
	hostMemory uint64, hostMemoryKnown bool,
) AllocationSummary {
	summary := AllocationSummary{
		InstancesKnown:  instancesKnown,
		HostCPUs:        hostCPUs,
		HostCPUsKnown:   hostCPUsKnown && hostCPUs > 0,
		HostMemory:      hostMemory,
		HostMemoryKnown: hostMemoryKnown && hostMemory > 0,
	}
	if !instancesKnown {
		return summary
	}
	summary.TotalInstances = len(instances)
	for _, instance := range instances {
		accumulateInstanceAllocation(&summary, instance)
	}
	summary.CPUsOvercommitted = summary.HostCPUsKnown && summary.RunningCPUs > summary.HostCPUs
	summary.MemoryOvercommitted = summary.HostMemoryKnown && summary.RunningMemory > summary.HostMemory
	return summary
}

func accumulateInstanceAllocation(summary *AllocationSummary, instance lima.Instance) {
	switch instance.State {
	case lima.StateStopped:
		summary.StoppedInstances++
	case lima.StateRunning:
		summary.RunningInstances++
		if instance.Resources.CPUs != nil && *instance.Resources.CPUs >= 0 {
			summary.RunningCPUs += *instance.Resources.CPUs
		} else {
			summary.RunningCPUsPartial = true
		}
		if instance.Resources.Memory != nil && *instance.Resources.Memory >= 0 {
			summary.RunningMemory += uint64(*instance.Resources.Memory)
		} else {
			summary.RunningMemoryPartial = true
		}
	}
}

// MonitorState holds bounded, thread-safe in-memory monitoring state for the
// host and the currently selected instance.
type MonitorState struct {
	mu sync.Mutex

	hostEnabled bool
	hostGen     uint64
	hostPrevCPU CPUTicks
	hostPrevAt  time.Time
	hostHasPrev bool
	host        HostSnapshot

	instanceEnabled      bool
	instanceGen          uint64
	selectedKnown        bool
	selectedName         string
	selectedState        lima.State
	selectedOS           string
	selectedDir          string
	selectedStarting     bool
	guestPrevCPU         CPUTicks
	guestPrevUptime      float64
	guestPrevUptimeKnown bool
	guestPrevAt          time.Time
	guestHasPrev         bool
	instance             InstanceMonitorSnapshot
}

// NewMonitorState returns a MonitorState with both host and instance monitoring
// disabled by default.
func NewMonitorState() *MonitorState {
	return &MonitorState{
		host:     HostSnapshot{Status: MonitorDisabled},
		instance: InstanceMonitorSnapshot{Status: MonitorDisabled},
	}
}

// SetHostEnabled enables or disables host monitoring and invalidates prior baselines.
func (s *MonitorState) SetHostEnabled(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hostEnabled == enabled {
		return
	}
	s.hostEnabled = enabled
	s.hostGen++
	s.hostPrevCPU = CPUTicks{}
	s.hostPrevAt = time.Time{}
	s.hostHasPrev = false
	if !enabled {
		s.host = HostSnapshot{Enabled: false, Status: MonitorDisabled}
		return
	}
	s.host = HostSnapshot{Enabled: true, Status: MonitorCollecting}
}

// SetInstanceEnabled enables or disables monitoring for the selected instance.
func (s *MonitorState) SetInstanceEnabled(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.instanceEnabled == enabled {
		return
	}
	s.instanceEnabled = enabled
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
}

// SelectInstance updates the selected instance and discards stale samples if it changed.
func (s *MonitorState) SelectInstance(instance *lima.Instance, starting bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if instance == nil {
		if !s.selectedKnown {
			return
		}
		s.selectedKnown = false
		s.selectedName, s.selectedState, s.selectedOS, s.selectedDir, s.selectedStarting = "", "", "", "", false
		s.instanceGen++
		s.clearGuestBaseline()
		s.resetInstanceSnapshot()
		return
	}
	if s.selectedKnown && s.selectedName == instance.Name {
		s.applySelectedChange(*instance, starting)
		return
	}
	s.selectedKnown = true
	s.selectedName = instance.Name
	s.selectedState = instance.State
	s.selectedOS = instance.OS
	s.selectedDir = instance.Dir
	s.selectedStarting = starting
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
}

// ObserveInstances reconciles the selected instance against a fresh Lima listing.
func (s *MonitorState) ObserveInstances(instances []lima.Instance, instancesKnown bool, isStarting func(string) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !instancesKnown || !s.selectedKnown {
		return
	}
	for _, instance := range instances {
		if instance.Name == s.selectedName {
			starting := isStarting != nil && isStarting(instance.Name)
			s.applySelectedChange(instance, starting)
			return
		}
	}
	// Instance no longer exists (deleted or renamed).
	s.selectedKnown = false
	s.selectedName, s.selectedState, s.selectedOS, s.selectedDir, s.selectedStarting = "", "", "", "", false
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
}

// NotifyInstanceRestart invalidates cumulative guest CPU counters for name.
func (s *MonitorState) NotifyInstanceRestart(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.selectedKnown || s.selectedName != name {
		return
	}
	s.instanceGen++
	s.clearGuestBaseline()
	s.instance.CPUPercent = MetricPercent{}
	if s.instanceEnabled && s.selectedState == lima.StateRunning && s.selectedOS == "Linux" {
		s.instance.Status = MonitorCollecting
	}
}

func (s *MonitorState) applySelectedChange(instance lima.Instance, starting bool) {
	if instance.State == s.selectedState && instance.OS == s.selectedOS &&
		instance.Dir == s.selectedDir && starting == s.selectedStarting {
		return
	}
	prevDir := s.selectedDir
	prevHostDisk, prevHostDiskKnown := s.instance.HostDiskBytes, s.instance.HostDiskKnown
	s.selectedState = instance.State
	s.selectedOS = instance.OS
	s.selectedDir = instance.Dir
	s.selectedStarting = starting
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
	if prevDir == s.selectedDir && s.instanceEnabled {
		s.instance.HostDiskBytes = prevHostDisk
		s.instance.HostDiskKnown = prevHostDiskKnown
	}
}

func (s *MonitorState) clearGuestBaseline() {
	s.guestPrevCPU = CPUTicks{}
	s.guestPrevUptime = 0
	s.guestPrevUptimeKnown = false
	s.guestPrevAt = time.Time{}
	s.guestHasPrev = false
}

func (s *MonitorState) resetInstanceSnapshot() {
	snap := InstanceMonitorSnapshot{
		Enabled:      s.instanceEnabled,
		InstanceName: s.selectedName,
	}
	switch {
	case !s.instanceEnabled:
		snap.Status = MonitorDisabled
	case !s.selectedKnown:
		snap.Status = MonitorIdle
	case s.selectedState == lima.StateInstalling || s.selectedStarting:
		snap.Status = MonitorStarting
	case s.selectedState != lima.StateRunning:
		snap.Status = MonitorNotRunning
	case s.selectedOS != "Linux":
		snap.Status = MonitorUnsupportedOS
	default:
		snap.Status = MonitorCollecting
	}
	s.instance = snap
}

// HostTarget returns the current generation and whether host collection is active.
func (s *MonitorState) HostTarget() (gen uint64, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hostGen, s.hostEnabled
}

// InstanceTarget describes what should be collected for the selected instance.
func (s *MonitorState) InstanceTarget() (name, dir string, gen uint64, wantGuest, wantHostDisk bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || !s.selectedKnown {
		return "", "", s.instanceGen, false, false
	}
	wantHostDisk = s.selectedDir != ""
	wantGuest = !s.selectedStarting &&
		s.selectedState == lima.StateRunning &&
		s.selectedOS == "Linux" &&
		lima.ValidateName(s.selectedName) == nil
	return s.selectedName, s.selectedDir, s.instanceGen, wantGuest, wantHostDisk
}

// RecordHost records a host collection attempt if its generation is still current.
func (s *MonitorState) RecordHost(gen uint64, sample HostSample, err error, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hostEnabled || gen != s.hostGen {
		return
	}
	if err != nil {
		s.host.Error = err.Error()
		if !s.host.LastUpdated.IsZero() {
			s.host.Status = MonitorStale
		} else {
			s.host.Status = MonitorFailed
		}
		return
	}
	s.host.LogicalCPUs = sample.LogicalCPUs
	s.host.LogicalCPUsKnown = sample.LogicalCPUs > 0
	if sample.CPUKnown {
		if s.hostHasPrev {
			s.host.CPUPercent = CPUPercent(
				s.hostPrevCPU.Total, s.hostPrevCPU.Idle,
				sample.CPUTotal, sample.CPUIdle,
				now.Sub(s.hostPrevAt),
			)
		} else {
			s.host.CPUPercent = MetricPercent{}
		}
		s.hostPrevCPU = CPUTicks{Total: sample.CPUTotal, Idle: sample.CPUIdle}
		s.hostPrevAt = now
		s.hostHasPrev = true
	} else {
		s.host.CPUPercent = MetricPercent{}
		s.hostHasPrev = false
	}
	if sample.MemoryKnown {
		s.host.Memory = ComputeMemoryUsage(sample.MemTotal, sample.MemAvailable)
	} else {
		s.host.Memory = MemoryUsage{}
	}
	if sample.StorageKnown {
		s.host.Storage = ComputeStorageUsage(sample.StorageTotal, sample.StorageUsed, sample.StorageAvailable)
	} else {
		s.host.Storage = StorageUsage{}
	}
	s.host.LastUpdated = now
	s.host.Error = ""
	s.host.Status = MonitorCurrent
}

// RecordInstance records a selected-instance collection attempt if still current.
func (s *MonitorState) RecordInstance(
	name string, gen uint64,
	guest GuestSample, guestErr error,
	hostDisk uint64, hostDiskKnown bool,
	now time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || gen != s.instanceGen || !s.selectedKnown || name != s.selectedName {
		return
	}
	s.instance.HostDiskBytes = hostDisk
	s.instance.HostDiskKnown = hostDiskKnown
	if s.selectedStarting || s.selectedState != lima.StateRunning || s.selectedOS != "Linux" {
		return
	}
	if guestErr != nil {
		s.recordInstanceError(guestErr)
		return
	}
	s.applyGuestSample(guest, now)
}

func (s *MonitorState) recordInstanceError(err error) {
	s.instance.Error = err.Error()
	if !s.instance.LastUpdated.IsZero() {
		s.instance.Status = MonitorStale
	} else {
		s.instance.Status = MonitorFailed
	}
}

func (s *MonitorState) applyGuestSample(guest GuestSample, now time.Time) {
	rebooted := guest.UptimeKnown && s.guestPrevUptimeKnown && guest.UptimeSeconds < s.guestPrevUptime
	s.updateGuestCPU(guest, rebooted, now)

	s.instance.GuestVCPUs = guest.VCPUs
	s.instance.GuestVCPUsKnown = guest.VCPUsKnown && guest.VCPUs > 0
	s.instance.Load = guest.Load
	s.instance.LoadKnown = guest.LoadKnown
	s.instance.Memory = guestMemoryUsage(guest)
	s.instance.Swap = ComputeSwapUsage(guest.SwapTotal, guest.SwapFree, guest.SwapKnown)
	s.instance.RootStorage = guestStorageUsage(guest)
	s.instance.Kernel = guest.Kernel
	s.instance.KernelKnown = guest.KernelKnown && guest.Kernel != ""
	s.updateGuestUptime(guest)
	s.instance.LastUpdated = now
	s.instance.Error = ""
	s.instance.Status = MonitorCurrent
}

func (s *MonitorState) updateGuestCPU(guest GuestSample, rebooted bool, now time.Time) {
	if !guest.CPUKnown {
		s.instance.CPUPercent = MetricPercent{}
		s.guestHasPrev = false
		return
	}
	if s.guestHasPrev && !rebooted {
		s.instance.CPUPercent = CPUPercent(
			s.guestPrevCPU.Total, s.guestPrevCPU.Idle,
			guest.CPUTotal, guest.CPUIdle,
			now.Sub(s.guestPrevAt),
		)
	} else {
		s.instance.CPUPercent = MetricPercent{}
	}
	s.guestPrevCPU = CPUTicks{Total: guest.CPUTotal, Idle: guest.CPUIdle}
	s.guestPrevAt = now
	s.guestHasPrev = true
}

func (s *MonitorState) updateGuestUptime(guest GuestSample) {
	valid := guest.UptimeKnown &&
		!math.IsNaN(guest.UptimeSeconds) &&
		!math.IsInf(guest.UptimeSeconds, 0) &&
		guest.UptimeSeconds >= 0
	if !valid {
		s.instance.Uptime = 0
		s.instance.UptimeKnown = false
		return
	}
	s.instance.Uptime = time.Duration(guest.UptimeSeconds * float64(time.Second))
	s.instance.UptimeKnown = true
	s.guestPrevUptime = guest.UptimeSeconds
	s.guestPrevUptimeKnown = true
}

func guestMemoryUsage(guest GuestSample) MemoryUsage {
	if !guest.MemoryKnown {
		return MemoryUsage{}
	}
	return ComputeMemoryUsage(guest.MemTotal, guest.MemAvailable)
}

func guestStorageUsage(guest GuestSample) StorageUsage {
	if !guest.StorageKnown {
		return StorageUsage{}
	}
	return ComputeStorageUsage(guest.StorageTotal, guest.StorageUsed, guest.StorageAvailable)
}

// HostSnapshot returns a copy of the latest host monitoring state.
func (s *MonitorState) HostSnapshot() HostSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.host
}

// InstanceSnapshot returns a copy of the latest selected-instance monitoring state.
func (s *MonitorState) InstanceSnapshot() InstanceMonitorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.instance
}
