package inventory

import (
	"errors"
	"maps"
	"math"
	"slices"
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
	// IOSupported reports that the platform reads host disk and network counters.
	IOSupported bool
	DiskIO      map[string]DiskCounters
	DiskIOKnown bool
	NetIO       map[string]NetCounters
	NetIOKnown  bool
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
	PerCPU           []CPUTicks
	PerCPUKnown      bool
	DiskIO           map[string]DiskCounters
	DiskIOKnown      bool
	NetIO            map[string]NetCounters
	NetIOKnown       bool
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
	IOSupported      bool
	StorageIO        StorageActivity
	NetworkIO        NetworkActivity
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
	EffectiveConsumption AggregatedInstanceConsumption
}

// InstanceMonitorSnapshot holds the latest evaluated metrics for the selected instance.
type InstanceMonitorSnapshot struct {
	Enabled         bool
	InstanceName    string
	Status          CollectionStatus
	CPUPercent      MetricPercent
	PerCPU          []PerVCPUUsage
	GuestVCPUs      int
	GuestVCPUsKnown bool
	Load            LoadAverage
	LoadKnown       bool
	Memory          MemoryUsage
	Swap            SwapUsage
	RootStorage     StorageUsage
	StorageIO       StorageActivity
	NetworkIO       NetworkActivity
	HostConsumption InstanceHostConsumption
	HostDiskBytes   uint64
	HostDiskKnown   bool
	Kernel          string
	KernelKnown     bool
	Uptime          time.Duration
	UptimeKnown     bool
	HasHistory      bool
	LastUpdated     time.Time
	Error           string
}

// CPUPercent calculates normalized CPU utilization in [0, 100] from two
// cumulative counter samples. Invalid time deltas, counter resets and large
// gaps return Known = false.
func CPUPercent(prevTotal, prevIdle, currTotal, currIdle uint64, gap time.Duration) MetricPercent {
	return CPUPercentWithGap(prevTotal, prevIdle, currTotal, currIdle, gap, maxSampleGap)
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

	interval  time.Duration
	retention time.Duration
	history   *HistoryStore

	hostEnabled bool
	hostGen     uint64
	hostPrevCPU CPUTicks
	hostPrevAt  time.Time
	hostHasPrev bool
	host        HostSnapshot

	hostPrevDisk map[string]DiskCounters
	hostPrevNet  map[string]NetCounters
	hostPrevIOAt time.Time

	// instanceHostCons and instanceDiskUsed hold, per running instance, what it
	// uses on this computer, for the usage summary of the instance list.
	instanceHostCons map[string]InstanceHostConsumption
	instanceDiskUsed map[string]uint64

	instanceEnabled      bool
	instanceGen          uint64
	selectedKnown        bool
	selectedName         string
	selectedState        lima.State
	selectedOS           string
	selectedDir          string
	selectedVMType       string
	selectedStarting     bool
	guestPrevCPU         CPUTicks
	guestPrevPerCPU      []CPUTicks
	guestPrevDisk        map[string]DiskCounters
	guestPrevNet         map[string]NetCounters
	guestPrevUptime      float64
	guestPrevUptimeKnown bool
	guestPrevAt          time.Time
	guestHasPrev         bool
	selectedProcBase     hostProcBaseline
	aggProcBases         map[string]hostProcBaseline
	aggConsumption       AggregatedInstanceConsumption
	instance             InstanceMonitorSnapshot
}

// NewMonitorState returns a MonitorState with both host and instance monitoring
// disabled by default.
func NewMonitorState() *MonitorState {
	return &MonitorState{
		interval:     DefaultCollectionInterval,
		retention:    DefaultHistoryRetention,
		history:      NewHistoryStore(),
		aggProcBases: map[string]hostProcBaseline{},
		host:         HostSnapshot{Status: MonitorDisabled},
		instance:     InstanceMonitorSnapshot{Status: MonitorDisabled},
	}
}

// SetTiming validates and applies collection interval and history retention.
func (s *MonitorState) SetTiming(interval, retention time.Duration, now time.Time) error {
	if interval < MinCollectionInterval || interval > MaxCollectionInterval {
		return errors.New("collection interval must be between 2 and 60 seconds")
	}
	if retention < MinHistoryRetention || retention > MaxHistoryRetention {
		return errors.New("history retention must be between 5 and 60 minutes")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interval = interval
	s.retention = retention
	if !now.IsZero() {
		s.history.TrimAll(now, retention)
	}
	if s.selectedKnown {
		s.instance.HasHistory = s.history.HasInstanceHistory(s.selectedName, now, s.retention)
	}
	return nil
}

// Timing returns the active collection interval and history retention window.
func (s *MonitorState) Timing() (interval, retention time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.interval, s.retention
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
	s.hostPrevDisk = nil
	s.hostPrevNet = nil
	s.hostPrevIOAt = time.Time{}
	s.instanceHostCons = nil
	s.instanceDiskUsed = nil
	if !enabled {
		s.history.AppendGapHost(s.retention)
		s.aggProcBases = map[string]hostProcBaseline{}
		s.aggConsumption = AggregatedInstanceConsumption{}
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
	if !enabled && s.selectedKnown {
		s.history.AppendGapInstance(s.selectedName, s.retention)
	}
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
		s.selectedName, s.selectedState, s.selectedOS, s.selectedDir, s.selectedVMType, s.selectedStarting = "", "", "", "", "", false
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
	s.selectedVMType = instance.VMType
	s.selectedStarting = starting
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
}

// ObserveInstances reconciles the selected instance against a fresh Lima listing.
func (s *MonitorState) ObserveInstances(instances []lima.Instance, instancesKnown bool, isStarting func(string) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !instancesKnown {
		return
	}
	active := make(map[string]bool, len(instances))
	for _, instance := range instances {
		active[instance.Name] = true
	}
	s.history.DeleteMissing(active)
	if !s.selectedKnown {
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
	s.selectedName, s.selectedState, s.selectedOS, s.selectedDir, s.selectedVMType, s.selectedStarting = "", "", "", "", "", false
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
		instance.Dir == s.selectedDir && instance.VMType == s.selectedVMType && starting == s.selectedStarting {
		return
	}
	prevDir := s.selectedDir
	prevHostDisk, prevHostDiskKnown := s.instance.HostDiskBytes, s.instance.HostDiskKnown
	wasRunning := s.selectedState == lima.StateRunning && !s.selectedStarting
	s.selectedState = instance.State
	s.selectedOS = instance.OS
	s.selectedDir = instance.Dir
	s.selectedVMType = instance.VMType
	s.selectedStarting = starting
	s.instanceGen++
	if wasRunning && instance.State != lima.StateRunning {
		s.history.AppendGapInstance(s.selectedName, s.retention)
	}
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
	if prevDir == s.selectedDir && s.instanceEnabled {
		s.instance.HostDiskBytes = prevHostDisk
		s.instance.HostDiskKnown = prevHostDiskKnown
	}
}

func (s *MonitorState) clearGuestBaseline() {
	s.guestPrevCPU = CPUTicks{}
	s.guestPrevPerCPU = nil
	s.guestPrevDisk = nil
	s.guestPrevNet = nil
	s.guestPrevUptime = 0
	s.guestPrevUptimeKnown = false
	s.guestPrevAt = time.Time{}
	s.guestHasPrev = false
	s.selectedProcBase = hostProcBaseline{}
}

func (s *MonitorState) resetInstanceSnapshot() {
	snap := InstanceMonitorSnapshot{
		Enabled:      s.instanceEnabled,
		InstanceName: s.selectedName,
	}
	if s.selectedKnown {
		snap.HasHistory = s.history.HasInstanceHistory(s.selectedName, time.Time{}, s.retention)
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

// InstanceHostTarget describes whether host process consumption should be
// collected for the selected instance (independent of guest OS).
func (s *MonitorState) InstanceHostTarget() (name, dir, vmType string, gen uint64, want bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || !s.selectedKnown || s.selectedStarting || s.selectedState != lima.StateRunning {
		return "", "", "", s.instanceGen, false
	}
	return s.selectedName, s.selectedDir, s.selectedVMType, s.instanceGen, s.selectedDir != ""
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
		s.history.RecordHostGap(ChartHostCPU, now, s.retention)
		s.history.RecordHostGap(ChartHostMemory, now, s.retention)
		return
	}
	s.host.LogicalCPUs = sample.LogicalCPUs
	s.host.LogicalCPUsKnown = sample.LogicalCPUs > 0
	s.updateHostCPU(sample, now)
	if sample.MemoryKnown {
		s.host.Memory = ComputeMemoryUsage(sample.MemTotal, sample.MemAvailable)
		s.history.RecordHostPoint(ChartHostMemory, HistoryPoint{At: now, Value: s.host.Memory.Percent, Valid: true}, s.retention)
	} else {
		s.host.Memory = MemoryUsage{}
		s.history.RecordHostGap(ChartHostMemory, now, s.retention)
	}
	if sample.StorageKnown {
		s.host.Storage = ComputeStorageUsage(sample.StorageTotal, sample.StorageUsed, sample.StorageAvailable)
	} else {
		s.host.Storage = StorageUsage{}
	}
	s.updateHostActivity(sample, now)
	s.host.LastUpdated = now
	s.host.Error = ""
	s.host.Status = MonitorCurrent
}

func (s *MonitorState) updateHostCPU(sample HostSample, now time.Time) {
	if !sample.CPUKnown {
		s.host.CPUPercent = MetricPercent{}
		s.hostHasPrev = false
		s.history.RecordHostGap(ChartHostCPU, now, s.retention)
		return
	}
	if s.hostHasPrev {
		s.host.CPUPercent = CPUPercentWithGap(
			s.hostPrevCPU.Total, s.hostPrevCPU.Idle,
			sample.CPUTotal, sample.CPUIdle,
			now.Sub(s.hostPrevAt), MaxGapForInterval(s.interval),
		)
	} else {
		s.host.CPUPercent = MetricPercent{}
	}
	if s.host.CPUPercent.Known {
		s.history.RecordHostPoint(ChartHostCPU, HistoryPoint{At: now, Value: s.host.CPUPercent.Value, Valid: true}, s.retention)
	} else {
		s.history.RecordHostGap(ChartHostCPU, now, s.retention)
	}
	s.hostPrevCPU = CPUTicks{Total: sample.CPUTotal, Idle: sample.CPUIdle}
	s.hostPrevAt = now
	s.hostHasPrev = true
}

// updateHostActivity calculates host disk and network rates against the
// previous successful host sample. They are shown without history.
func (s *MonitorState) updateHostActivity(sample HostSample, now time.Time) {
	s.host.IOSupported = sample.IOSupported
	gap := now.Sub(s.hostPrevIOAt)
	maxGap := MaxGapForInterval(s.interval)
	s.host.StorageIO = StorageActivity{}
	s.host.NetworkIO = NetworkActivity{}
	if sample.DiskIOKnown {
		s.host.StorageIO = ComputeStorageActivity(s.hostPrevDisk, sample.DiskIO, gap, maxGap, s.hostPrevDisk != nil, false)
		s.hostPrevDisk = cloneDiskCounters(sample.DiskIO)
	} else {
		s.hostPrevDisk = nil
	}
	if sample.NetIOKnown {
		s.host.NetworkIO = ComputeNetworkActivity(s.hostPrevNet, sample.NetIO, gap, maxGap, s.hostPrevNet != nil, false)
		s.hostPrevNet = cloneNetCounters(sample.NetIO)
	} else {
		s.hostPrevNet = nil
	}
	s.hostPrevIOAt = now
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
		s.recordInstanceError(guestErr, now)
		return
	}
	s.applyGuestSample(guest, now)
}

func (s *MonitorState) recordInstanceError(err error, now time.Time) {
	s.instance.Error = err.Error()
	if !s.instance.LastUpdated.IsZero() {
		s.instance.Status = MonitorStale
	} else {
		s.instance.Status = MonitorFailed
	}
	for _, metric := range []ChartMetric{ChartGuestCPU, ChartGuestMemory, ChartGuestStorageIO, ChartGuestNetworkIO} {
		s.history.RecordInstanceGap(s.selectedName, metric, now, s.retention)
	}
	s.instance.HasHistory = s.history.HasInstanceHistory(s.selectedName, now, s.retention)
}

func (s *MonitorState) applyGuestSample(guest GuestSample, now time.Time) {
	rebooted := guest.UptimeKnown && s.guestPrevUptimeKnown && guest.UptimeSeconds < s.guestPrevUptime
	gap := now.Sub(s.guestPrevAt)
	maxGap := MaxGapForInterval(s.interval)
	s.updateGuestCPU(guest, rebooted, gap, maxGap, now)
	s.updateGuestActivity(guest, rebooted, gap, maxGap, now)

	s.instance.GuestVCPUs = guest.VCPUs
	s.instance.GuestVCPUsKnown = guest.VCPUsKnown && guest.VCPUs > 0
	s.instance.Load = guest.Load
	s.instance.LoadKnown = guest.LoadKnown
	s.instance.Memory = guestMemoryUsage(guest)
	s.recordInstanceMemoryHistory(now)
	s.instance.Swap = ComputeSwapUsage(guest.SwapTotal, guest.SwapFree, guest.SwapKnown)
	s.instance.RootStorage = guestStorageUsage(guest)
	s.kernelAndUptime(guest)
	s.instance.HasHistory = s.history.HasInstanceHistory(s.selectedName, now, s.retention)
	s.instance.LastUpdated = now
	s.instance.Error = ""
	s.instance.Status = MonitorCurrent
}

func (s *MonitorState) kernelAndUptime(guest GuestSample) {
	s.instance.Kernel = guest.Kernel
	s.instance.KernelKnown = guest.KernelKnown && guest.Kernel != ""
	s.updateGuestUptime(guest)
}

func (s *MonitorState) recordInstanceMemoryHistory(now time.Time) {
	if s.instance.Memory.Known {
		s.history.RecordInstancePoint(s.selectedName, ChartGuestMemory,
			HistoryPoint{At: now, Value: s.instance.Memory.Percent, Valid: true}, s.retention)
		return
	}
	s.history.RecordInstanceGap(s.selectedName, ChartGuestMemory, now, s.retention)
}

func (s *MonitorState) updateGuestCPU(guest GuestSample, rebooted bool, gap, maxGap time.Duration, now time.Time) {
	if !guest.CPUKnown {
		s.instance.CPUPercent = MetricPercent{}
		s.instance.PerCPU = nil
		s.guestHasPrev = false
		s.guestPrevPerCPU = nil
		s.history.RecordInstanceGap(s.selectedName, ChartGuestCPU, now, s.retention)
		return
	}
	if s.guestHasPrev && !rebooted {
		s.instance.CPUPercent = CPUPercentWithGap(
			s.guestPrevCPU.Total, s.guestPrevCPU.Idle,
			guest.CPUTotal, guest.CPUIdle,
			gap, maxGap,
		)
	} else {
		s.instance.CPUPercent = MetricPercent{}
	}
	if guest.PerCPUKnown {
		s.instance.PerCPU = ComputePerVCPU(s.guestPrevPerCPU, guest.PerCPU, gap, maxGap, s.guestHasPrev, rebooted)
		s.guestPrevPerCPU = slices.Clone(guest.PerCPU)
	} else {
		s.instance.PerCPU = nil
		s.guestPrevPerCPU = nil
	}
	if s.instance.CPUPercent.Known {
		s.history.RecordInstancePoint(s.selectedName, ChartGuestCPU,
			HistoryPoint{At: now, Value: s.instance.CPUPercent.Value, Valid: true}, s.retention)
	} else {
		s.history.RecordInstanceGap(s.selectedName, ChartGuestCPU, now, s.retention)
	}
	s.guestPrevCPU = CPUTicks{Total: guest.CPUTotal, Idle: guest.CPUIdle}
	s.guestPrevAt = now
	s.guestHasPrev = true
}

func (s *MonitorState) updateGuestActivity(guest GuestSample, rebooted bool, gap, maxGap time.Duration, now time.Time) {
	if guest.DiskIOKnown {
		s.instance.StorageIO = ComputeStorageActivity(s.guestPrevDisk, guest.DiskIO, gap, maxGap, s.guestPrevDisk != nil, rebooted)
		s.guestPrevDisk = cloneDiskCounters(guest.DiskIO)
	} else {
		s.instance.StorageIO = StorageActivity{}
		s.guestPrevDisk = nil
	}
	if s.instance.StorageIO.Known {
		s.history.RecordInstancePoint(s.selectedName, ChartGuestStorageIO,
			HistoryPoint{At: now, Value: s.instance.StorageIO.ReadBytesPerSec, Secondary: s.instance.StorageIO.WriteBytesPerSec, Valid: true},
			s.retention)
	} else {
		s.history.RecordInstanceGap(s.selectedName, ChartGuestStorageIO, now, s.retention)
	}

	if guest.NetIOKnown {
		s.instance.NetworkIO = ComputeNetworkActivity(s.guestPrevNet, guest.NetIO, gap, maxGap, s.guestPrevNet != nil, rebooted)
		s.guestPrevNet = cloneNetCounters(guest.NetIO)
	} else {
		s.instance.NetworkIO = NetworkActivity{}
		s.guestPrevNet = nil
	}
	if s.instance.NetworkIO.RatesKnown {
		s.history.RecordInstancePoint(s.selectedName, ChartGuestNetworkIO,
			HistoryPoint{At: now, Value: s.instance.NetworkIO.RXBitsPerSec, Secondary: s.instance.NetworkIO.TXBitsPerSec, Valid: true},
			s.retention)
	} else {
		s.history.RecordInstanceGap(s.selectedName, ChartGuestNetworkIO, now, s.retention)
	}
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
	snap := s.instance
	snap.PerCPU = slices.Clone(s.instance.PerCPU)
	return snap
}

// HistorySnapshot returns an immutable time-series view for a host or instance metric.
func (s *MonitorState) HistorySnapshot(instanceName string, metric ChartMetric, now time.Time) HistoryView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if metric == ChartHostCPU || metric == ChartHostMemory {
		return HistoryView{
			TargetName:  "Host",
			Metric:      metric,
			Retention:   s.retention,
			Interval:    s.interval,
			Status:      s.host.Status,
			Points:      s.history.HostSeries(metric, now, s.retention),
			LastUpdated: s.host.LastUpdated,
		}
	}
	pts := s.history.InstanceSeries(instanceName, metric, now, s.retention)
	view := HistoryView{
		TargetName: instanceName,
		Metric:     metric,
		Retention:  s.retention,
		Interval:   s.interval,
		Points:     pts,
	}
	if s.selectedKnown && s.selectedName == instanceName {
		view.Status = s.instance.Status
		view.LastUpdated = s.instance.LastUpdated
		if metric == ChartGuestCPU {
			view.PerCPU = slices.Clone(s.instance.PerCPU)
		}
		if metric == ChartInstanceHostCPU || metric == ChartInstanceHostMemory {
			view.Accuracy = s.instance.HostConsumption.Accuracy
			view.Limitation = s.instance.HostConsumption.Limitation
		}
		view.HistoricalOnly = isHistoricalView(s.instanceEnabled, s.selectedState, s.selectedStarting, s.instance.Status, metric, pts)
	} else if hasValidPoints(pts) {
		view.Status = MonitorNotRunning
		view.HistoricalOnly = true
	}
	return view
}

func isHistoricalView(
	enabled bool,
	state lima.State,
	starting bool,
	status CollectionStatus,
	metric ChartMetric,
	pts []HistoryPoint,
) bool {
	if !hasValidPoints(pts) {
		return false
	}
	if metric == ChartInstanceHostCPU || metric == ChartInstanceHostMemory {
		return !enabled || starting || state != lima.StateRunning
	}
	return status != MonitorCurrent && status != MonitorCollecting && status != MonitorStale
}

// RecordInstanceHostProcesses records host process consumption for the selected
// instance (including non-Linux running instances) and updates its history.
func (s *MonitorState) RecordInstanceHostProcesses(
	name string, gen uint64,
	sample HostProcessSample,
	hostCPUTicks uint64, hostCPUKnown bool, logicalCPUs int,
	now time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || gen != s.instanceGen || !s.selectedKnown || name != s.selectedName ||
		s.selectedStarting || s.selectedState != lima.StateRunning {
		return
	}
	maxGap := MaxGapForInterval(s.interval)
	consumption, next, cpuGap := ComputeInstanceHostConsumption(
		s.selectedProcBase, sample, hostCPUTicks, hostCPUKnown, logicalCPUs, now, maxGap,
	)
	s.selectedProcBase = next
	s.instance.HostConsumption = consumption
	if cpuGap || !consumption.CPUPercent.Known {
		s.history.RecordInstanceGap(name, ChartInstanceHostCPU, now, s.retention)
	} else {
		s.history.RecordInstancePoint(name, ChartInstanceHostCPU,
			HistoryPoint{At: now, Value: consumption.CPUPercent.Value, Valid: true}, s.retention)
	}
	if consumption.MemoryKnown {
		s.history.RecordInstancePoint(name, ChartInstanceHostMemory,
			HistoryPoint{At: now, Value: float64(consumption.MemoryBytes), Valid: true}, s.retention)
	} else {
		s.history.RecordInstanceGap(name, ChartInstanceHostMemory, now, s.retention)
	}
	s.instance.HasHistory = s.history.HasInstanceHistory(name, now, s.retention)
	if s.instance.LastUpdated.IsZero() && (consumption.MemoryKnown || consumption.CPUPercent.Known) {
		s.instance.LastUpdated = now
	}
}

// RecordHostProcesses evaluates aggregated host consumption across running instances.
func (s *MonitorState) RecordHostProcesses(
	gen uint64,
	runningNames []string,
	samples map[string]HostProcessSample,
	hostCPUTicks uint64, hostCPUKnown bool, logicalCPUs int,
	now time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hostEnabled || gen != s.hostGen {
		return
	}
	maxGap := MaxGapForInterval(s.interval)
	active := make(map[string]bool, len(runningNames))
	evaluated := make(map[string]InstanceHostConsumption, len(runningNames))
	cloned := cloneHostProcessSamples(samples)
	for _, name := range runningNames {
		active[name] = true
		sample := cloned[name]
		prev := s.aggProcBases[name]
		cons, next, _ := ComputeInstanceHostConsumption(prev, sample, hostCPUTicks, hostCPUKnown, logicalCPUs, now, maxGap)
		s.aggProcBases[name] = next
		evaluated[name] = cons
	}
	for name := range s.aggProcBases {
		if !active[name] {
			delete(s.aggProcBases, name)
		}
	}
	s.aggConsumption = BuildAggregatedInstanceConsumption(runningNames, evaluated)
	s.instanceHostCons = evaluated
}

// RecordInstanceDiskUsage records the blocks occupied by the directory of each
// running instance if its generation is still current.
func (s *MonitorState) RecordInstanceDiskUsage(gen uint64, used map[string]uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hostEnabled || gen != s.hostGen {
		return
	}
	s.instanceDiskUsed = maps.Clone(used)
}

// InstanceUsage returns the usage of an instance for the instance list, or
// false while host monitoring is disabled. Instances that are not running
// have no usage.
func (s *MonitorState) InstanceUsage(instance lima.Instance) (InstanceUsage, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hostEnabled {
		return InstanceUsage{}, false
	}
	if instance.State != lima.StateRunning {
		return InstanceUsage{}, true
	}
	used, usedKnown := s.instanceDiskUsed[instance.Name]
	return ComputeInstanceUsage(instance.Resources, s.instanceHostCons[instance.Name], used, usedKnown), true
}

// AggregatedConsumption returns the latest aggregated host consumption of running instances.
func (s *MonitorState) AggregatedConsumption() AggregatedInstanceConsumption {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hostEnabled {
		return AggregatedInstanceConsumption{Accuracy: AccuracyUnavailable}
	}
	return s.aggConsumption
}

func hasValidPoints(pts []HistoryPoint) bool {
	for _, p := range pts {
		if p.Valid {
			return true
		}
	}
	return false
}
