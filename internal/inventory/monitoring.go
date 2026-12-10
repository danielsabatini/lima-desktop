package inventory

import (
	"errors"
	"maps"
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

// StorageUsage holds filesystem capacity and usage in bytes.
type StorageUsage struct {
	Total     uint64
	Used      uint64
	Available uint64
	Percent   float64
	Known     bool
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
	MemTotal         uint64
	MemAvailable     uint64
	MemoryKnown      bool
	StorageTotal     uint64
	StorageUsed      uint64
	StorageAvailable uint64
	StorageKnown     bool
	UptimeSeconds    float64
	UptimeKnown      bool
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

// InstanceMonitorSnapshot holds the latest evaluated metrics for the selected instance.
type InstanceMonitorSnapshot struct {
	Enabled         bool
	InstanceName    string
	Status          CollectionStatus
	CPUPercent      MetricPercent
	GuestVCPUs      int
	GuestVCPUsKnown bool
	Memory          MemoryUsage
	RootStorage     StorageUsage
	StorageIO       StorageActivity
	NetworkIO       NetworkActivity
	Uptime          time.Duration
	UptimeKnown     bool
	LastUpdated     time.Time
	Error           string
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

// MonitorState holds bounded, thread-safe in-memory monitoring state for the
// host and the currently selected instance.
type MonitorState struct {
	mu sync.Mutex

	interval time.Duration

	hostEnabled bool
	hostGen     uint64
	hostPrevCPU CPUTicks
	hostPrevAt  time.Time
	hostHasPrev bool
	host        HostSnapshot

	hostPrevDisk map[string]DiskCounters
	hostPrevNet  map[string]NetCounters
	hostPrevIOAt time.Time

	// instanceProcBases, instanceHostCons and instanceDiskUsed hold, per
	// running instance, what it uses on this computer, for the usage summary
	// of the instance list.
	instanceProcBases map[string]hostProcBaseline
	instanceHostCons  map[string]InstanceHostConsumption
	instanceDiskUsed  map[string]uint64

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
	guestPrevDisk        map[string]DiskCounters
	guestPrevNet         map[string]NetCounters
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
		interval: DefaultCollectionInterval,
		host:     HostSnapshot{Status: MonitorDisabled},
		instance: InstanceMonitorSnapshot{Status: MonitorDisabled},
	}
}

// SetInterval validates and applies the collection interval.
func (s *MonitorState) SetInterval(interval time.Duration) error {
	if interval < MinCollectionInterval || interval > MaxCollectionInterval {
		return errors.New("collection interval must be between 2 and 60 seconds")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interval = interval
	return nil
}

// Interval returns the active collection interval.
func (s *MonitorState) Interval() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.interval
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
	s.instanceProcBases = nil
	s.instanceHostCons = nil
	s.instanceDiskUsed = nil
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
	s.selectedState = instance.State
	s.selectedOS = instance.OS
	s.selectedDir = instance.Dir
	s.selectedVMType = instance.VMType
	s.selectedStarting = starting
	s.instanceGen++
	s.clearGuestBaseline()
	s.resetInstanceSnapshot()
}

func (s *MonitorState) clearGuestBaseline() {
	s.guestPrevCPU = CPUTicks{}
	s.guestPrevDisk = nil
	s.guestPrevNet = nil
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
func (s *MonitorState) InstanceTarget() (name string, gen uint64, wantGuest bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || !s.selectedKnown {
		return "", s.instanceGen, false
	}
	wantGuest = !s.selectedStarting &&
		s.selectedState == lima.StateRunning &&
		s.selectedOS == "Linux" &&
		lima.ValidateName(s.selectedName) == nil
	return s.selectedName, s.instanceGen, wantGuest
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
	s.updateHostCPU(sample, now)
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
	s.updateHostActivity(sample, now)
	s.host.LastUpdated = now
	s.host.Error = ""
	s.host.Status = MonitorCurrent
}

func (s *MonitorState) updateHostCPU(sample HostSample, now time.Time) {
	if !sample.CPUKnown {
		s.host.CPUPercent = MetricPercent{}
		s.hostHasPrev = false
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
	s.hostPrevCPU = CPUTicks{Total: sample.CPUTotal, Idle: sample.CPUIdle}
	s.hostPrevAt = now
	s.hostHasPrev = true
}

// updateHostActivity calculates host disk and network rates against the
// previous successful host sample.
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
	now time.Time,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.instanceEnabled || gen != s.instanceGen || !s.selectedKnown || name != s.selectedName {
		return
	}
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
	gap := now.Sub(s.guestPrevAt)
	maxGap := MaxGapForInterval(s.interval)
	s.updateGuestCPU(guest, rebooted, gap, maxGap, now)
	s.updateGuestActivity(guest, rebooted, gap, maxGap)

	s.instance.GuestVCPUs = guest.VCPUs
	s.instance.GuestVCPUsKnown = guest.VCPUsKnown && guest.VCPUs > 0
	s.instance.Memory = guestMemoryUsage(guest)
	s.instance.RootStorage = guestStorageUsage(guest)
	s.updateGuestUptime(guest)
	s.instance.LastUpdated = now
	s.instance.Error = ""
	s.instance.Status = MonitorCurrent
}

func (s *MonitorState) updateGuestCPU(guest GuestSample, rebooted bool, gap, maxGap time.Duration, now time.Time) {
	if !guest.CPUKnown {
		s.instance.CPUPercent = MetricPercent{}
		s.guestHasPrev = false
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
	s.guestPrevCPU = CPUTicks{Total: guest.CPUTotal, Idle: guest.CPUIdle}
	s.guestPrevAt = now
	s.guestHasPrev = true
}

func (s *MonitorState) updateGuestActivity(guest GuestSample, rebooted bool, gap, maxGap time.Duration) {
	if guest.DiskIOKnown {
		s.instance.StorageIO = ComputeStorageActivity(s.guestPrevDisk, guest.DiskIO, gap, maxGap, s.guestPrevDisk != nil, rebooted)
		s.guestPrevDisk = cloneDiskCounters(guest.DiskIO)
	} else {
		s.instance.StorageIO = StorageActivity{}
		s.guestPrevDisk = nil
	}

	if guest.NetIOKnown {
		s.instance.NetworkIO = ComputeNetworkActivity(s.guestPrevNet, guest.NetIO, gap, maxGap, s.guestPrevNet != nil, rebooted)
		s.guestPrevNet = cloneNetCounters(guest.NetIO)
	} else {
		s.instance.NetworkIO = NetworkActivity{}
		s.guestPrevNet = nil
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
	return s.instance
}

// RecordHostProcesses evaluates the host consumption of each running instance
// for the usage summary of the instance list.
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
	bases := make(map[string]hostProcBaseline, len(runningNames))
	evaluated := make(map[string]InstanceHostConsumption, len(runningNames))
	for _, name := range runningNames {
		cons, next := computeInstanceHostConsumption(
			s.instanceProcBases[name], samples[name], hostCPUTicks, hostCPUKnown, logicalCPUs, now, maxGap)
		bases[name] = next
		evaluated[name] = cons
	}
	// Instances that stopped drop out with their baselines.
	s.instanceProcBases = bases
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
