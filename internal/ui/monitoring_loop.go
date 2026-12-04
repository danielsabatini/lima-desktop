package ui

import (
	"context"
	"errors"
	"time"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	hostCollectTimeout  = 2 * time.Second
	guestCollectTimeout = 4 * time.Second
)

func (w *Window) setHostMonitoring(enabled bool) {
	saveHostMonitoringPref(w.preferences, enabled)
	w.monitor.SetHostEnabled(enabled)
	if w.settingsHostCheck != nil {
		w.settingsHostCheck.setChecked(enabled)
	}
	if !enabled {
		w.stopHostMonitor()
	} else {
		w.startHostMonitor()
	}
	if w.resourcing != nil {
		w.resourcing.refresh()
	}
}

func (w *Window) setInstanceMonitoring(enabled bool) {
	saveInstanceMonitoringPref(w.preferences, enabled)
	w.monitor.SetInstanceEnabled(enabled)
	if w.settingsInstanceCheck != nil {
		w.settingsInstanceCheck.setChecked(enabled)
	}
	w.details.showMonitoring(w.monitor.InstanceSnapshot())
	if !enabled {
		w.stopInstanceMonitor()
		return
	}
	w.restartInstanceMonitor()
}

func (w *Window) stopHostMonitor() {
	if w.hostMonitorCancel != nil {
		w.hostMonitorCancel()
		w.hostMonitorCancel = nil
	}
}

func (w *Window) startHostMonitor() {
	w.stopHostMonitor()
	if !w.started || !w.monitor.HostSnapshot().Enabled ||
		w.services.ReadHostMetrics == nil || w.dispatch.monitorPoll == nil {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.hostMonitorCancel = cancel
	env := w.env
	interval, _ := w.monitor.Timing()

	w.dispatch.monitorPoll(ctx, interval, func(cycleCtx context.Context) {
		w.collectHostOnce(cycleCtx, env)
	})
}

func (w *Window) collectHostOnce(cycleCtx context.Context, env environment.Environment) {
	gen, ok := w.monitor.HostTarget()
	if !ok || cycleCtx.Err() != nil {
		return
	}
	readCtx, readCancel := context.WithTimeout(cycleCtx, hostCollectTimeout)
	sample, err := w.services.ReadHostMetrics(readCtx, env)
	readCancel()
	if cycleCtx.Err() != nil {
		return
	}
	var formattedErr error
	if err != nil {
		formattedErr = errors.New(monitoringProblem("read host metrics", err))
	}
	now := w.dispatch.now()
	w.monitor.RecordHost(gen, sample, formattedErr, now)
	w.collectAggregatedHostProcesses(cycleCtx, gen, env, now)
	w.notifyHostMonitoringUI(cycleCtx)
}

func (w *Window) collectAggregatedHostProcesses(
	ctx context.Context, gen uint64, env environment.Environment, now time.Time,
) {
	if w.services.ReadHostProcesses == nil || ctx.Err() != nil {
		return
	}
	snap := w.store.Snapshot()
	if !snap.Loaded || snap.Err != nil {
		return
	}
	var names []string
	var targets []inventory.HostProcessTarget
	for _, inst := range snap.Instances {
		if inst.State == lima.StateRunning {
			names = append(names, inst.Name)
			targets = append(targets, inventory.HostProcessTarget{
				Name:   inst.Name,
				Dir:    inst.Dir,
				VMType: inst.VMType,
			})
		}
	}
	if len(targets) == 0 {
		w.monitor.RecordHostProcesses(gen, nil, nil, 0, false, 0, now)
		return
	}
	procCtx, procCancel := context.WithTimeout(ctx, hostCollectTimeout)
	procSnap, err := w.services.ReadHostProcesses(procCtx, env, targets)
	procCancel()
	if err != nil || ctx.Err() != nil {
		return
	}
	w.monitor.RecordHostProcesses(
		gen, names, procSnap.Instances, procSnap.HostCPUTicks, procSnap.HostCPUKnown, procSnap.LogicalCPUs, now,
	)
}

func (w *Window) notifyHostMonitoringUI(ctx context.Context) {
	if w.ctx.Err() != nil || ctx.Err() != nil {
		return
	}
	w.dispatch.onUI(func() {
		if w.ctx.Err() != nil {
			return
		}
		if w.resourcing != nil {
			w.resourcing.refresh()
		}
		if w.charting != nil && (w.charting.metric == inventory.ChartHostCPU || w.charting.metric == inventory.ChartHostMemory) {
			w.charting.refresh()
		}
	})
}

func (w *Window) stopInstanceMonitor() {
	if w.instanceMonitorCancel != nil {
		w.instanceMonitorCancel()
		w.instanceMonitorCancel = nil
	}
}

func (w *Window) restartInstanceMonitor() {
	w.stopInstanceMonitor()
	if !w.started || !w.monitor.InstanceSnapshot().Enabled {
		return
	}
	name, dir, gen, wantGuest, wantDisk := w.monitor.InstanceTarget()
	_, _, _, _, wantHostProcs := w.monitor.InstanceHostTarget()
	if !wantGuest && !wantDisk && !wantHostProcs {
		return
	}
	if !wantGuest && !wantHostProcs {
		w.startHostDiskOnlyRead(name, dir, gen)
		return
	}
	if w.dispatch.monitorPoll == nil {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.instanceMonitorCancel = cancel
	guestFn, dirSizeFn, env := w.guestMetrics, w.services.AllocatedDirSize, w.env
	interval, _ := w.monitor.Timing()
	w.dispatch.monitorPoll(ctx, interval, func(cycleCtx context.Context) {
		w.collectInstanceOnce(cycleCtx, name, gen, env, guestFn, dirSizeFn)
	})
}

func (w *Window) setMonitoringTiming(intervalSeconds, retentionMinutes int) error {
	interval := time.Duration(intervalSeconds) * time.Second
	retention := time.Duration(retentionMinutes) * time.Minute
	if err := w.monitor.SetTiming(interval, retention, w.dispatch.now()); err != nil {
		return err
	}
	saveMonitoringTimingPrefs(w.preferences, intervalSeconds, retentionMinutes)
	if w.monitor.HostSnapshot().Enabled {
		w.startHostMonitor()
	}
	if w.monitor.InstanceSnapshot().Enabled {
		w.restartInstanceMonitor()
	}
	w.details.showMonitoring(w.monitor.InstanceSnapshot())
	if w.charting != nil {
		w.charting.refresh()
	}
	return nil
}

func (w *Window) startHostDiskOnlyRead(name, dir string, gen uint64) {
	dirSizeFn := w.services.AllocatedDirSize
	if dirSizeFn == nil {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.instanceMonitorCancel = cancel
	w.dispatch.background(func() {
		if ctx.Err() != nil {
			return
		}
		hostDisk, hostDiskOK := dirSizeFn(dir)
		if ctx.Err() != nil || w.ctx.Err() != nil {
			return
		}
		w.monitor.RecordInstance(name, gen, inventory.GuestSample{}, nil, hostDisk, hostDiskOK, w.dispatch.now())
		w.notifyMonitoringUI(ctx)
	})
}

func (w *Window) collectInstanceOnce(
	cycleCtx context.Context, name string, gen uint64, env environment.Environment,
	guestFn GuestMetricsFunc, dirSizeFn func(string) (uint64, bool),
) {
	curName, curDir, curGen, curWantGuest, curWantDisk := w.monitor.InstanceTarget()
	procName, procDir, vmType, procGen, wantHostProcs := w.monitor.InstanceHostTarget()
	if curGen != gen || procGen != gen || cycleCtx.Err() != nil {
		return
	}
	if (!curWantGuest && !wantHostProcs) || (curWantGuest && curName != name) || (wantHostProcs && procName != name) {
		return
	}
	now := w.dispatch.now()
	req := guestCollectRequest{
		name: curName, dir: curDir, gen: curGen,
		wantGuest: curWantGuest, wantDisk: curWantDisk,
		guestFn: guestFn, dirSizeFn: dirSizeFn, now: now,
	}
	if !w.collectSelectedGuestOrDisk(cycleCtx, req) {
		return
	}
	target := inventory.HostProcessTarget{Name: procName, Dir: procDir, VMType: vmType}
	w.collectSelectedHostProcesses(cycleCtx, target, procGen, env, wantHostProcs, now)
	w.notifyMonitoringUI(cycleCtx)
}

type guestCollectRequest struct {
	name      string
	dir       string
	gen       uint64
	wantGuest bool
	wantDisk  bool
	guestFn   GuestMetricsFunc
	dirSizeFn func(string) (uint64, bool)
	now       time.Time
}

func (w *Window) collectSelectedGuestOrDisk(ctx context.Context, req guestCollectRequest) bool {
	if !req.wantGuest {
		if req.wantDisk {
			hostDisk, hostDiskOK := readHostDiskFootprint(req.dir, true, req.dirSizeFn)
			if ctx.Err() != nil || w.ctx.Err() != nil {
				return false
			}
			w.monitor.RecordInstance(req.name, req.gen, inventory.GuestSample{}, nil, hostDisk, hostDiskOK, req.now)
		}
		return true
	}
	mapped, cancelled, guestErr := readGuestSample(ctx, req.name, req.guestFn)
	if cancelled {
		return false
	}
	hostDisk, hostDiskOK := readHostDiskFootprint(req.dir, req.wantDisk, req.dirSizeFn)
	if ctx.Err() != nil || w.ctx.Err() != nil {
		return false
	}
	w.monitor.RecordInstance(req.name, req.gen, mapped, guestErr, hostDisk, hostDiskOK, req.now)
	return true
}

func (w *Window) collectSelectedHostProcesses(
	ctx context.Context, target inventory.HostProcessTarget, gen uint64, env environment.Environment,
	want bool, now time.Time,
) {
	if !want || w.services.ReadHostProcesses == nil || ctx.Err() != nil {
		return
	}
	procCtx, procCancel := context.WithTimeout(ctx, hostCollectTimeout)
	snap, err := w.services.ReadHostProcesses(procCtx, env, []inventory.HostProcessTarget{target})
	procCancel()
	if err != nil || ctx.Err() != nil || w.ctx.Err() != nil {
		return
	}
	sample := snap.Instances[target.Name]
	w.monitor.RecordInstanceHostProcesses(
		target.Name, gen, sample, snap.HostCPUTicks, snap.HostCPUKnown, snap.LogicalCPUs, now,
	)
}

func readGuestSample(
	ctx context.Context, name string, guestFn GuestMetricsFunc,
) (sample inventory.GuestSample, cancelled bool, err error) {
	if guestFn == nil {
		return inventory.GuestSample{}, false,
			errors.New(monitoringProblem("read guest metrics", errors.New("guest metrics collector is unavailable")))
	}
	readCtx, readCancel := context.WithTimeout(ctx, guestCollectTimeout)
	raw, readErr := guestFn(readCtx, name)
	readCancel()
	if ctx.Err() != nil {
		return inventory.GuestSample{}, true, nil
	}
	if readErr != nil {
		return inventory.GuestSample{}, false, errors.New(monitoringProblem("read guest metrics", readErr))
	}
	return guestSampleFromLima(raw), false, nil
}

func readHostDiskFootprint(dir string, want bool, dirSizeFn func(string) (uint64, bool)) (uint64, bool) {
	if !want || dirSizeFn == nil || dir == "" {
		return 0, false
	}
	return dirSizeFn(dir)
}

func (w *Window) notifyMonitoringUI(ctx context.Context) {
	if w.ctx.Err() != nil || ctx.Err() != nil {
		return
	}
	w.dispatch.onUI(func() {
		if w.ctx.Err() != nil {
			return
		}
		snap := w.monitor.InstanceSnapshot()
		w.details.showMonitoring(snap)
		if w.charting != nil && w.charting.targetName == snap.InstanceName {
			w.charting.refresh()
		}
	})
}

func guestSampleFromLima(s lima.GuestMetricsSample) inventory.GuestSample {
	sample := inventory.GuestSample{
		CPUTotal:         s.CPU.Total,
		CPUIdle:          s.CPU.Idle,
		CPUKnown:         s.CPUKnown,
		VCPUs:            s.VCPUs,
		VCPUsKnown:       s.VCPUsKnown,
		Load:             inventory.LoadAverage(s.Load),
		LoadKnown:        s.LoadKnown,
		MemTotal:         s.Memory.Total,
		MemAvailable:     s.Memory.Available,
		MemoryKnown:      s.MemoryKnown,
		SwapTotal:        s.Memory.SwapTotal,
		SwapFree:         s.Memory.SwapFree,
		SwapKnown:        s.Memory.SwapKnown,
		StorageTotal:     s.RootStorage.Total,
		StorageUsed:      s.RootStorage.Used,
		StorageAvailable: s.RootStorage.Available,
		StorageKnown:     s.RootStorageKnown,
		Kernel:           s.Kernel,
		KernelKnown:      s.KernelKnown,
		UptimeSeconds:    s.UptimeSeconds,
		UptimeKnown:      s.UptimeKnown,
		PerCPUKnown:      s.PerCPUKnown,
		DiskIOKnown:      s.DiskIOKnown,
		NetIOKnown:       s.NetIOKnown,
	}
	if len(s.PerCPU) > 0 {
		sample.PerCPU = make([]inventory.CPUTicks, len(s.PerCPU))
		for i, c := range s.PerCPU {
			sample.PerCPU[i] = inventory.CPUTicks(c)
		}
	}
	if len(s.DiskIO) > 0 {
		sample.DiskIO = make(map[string]inventory.DiskCounters, len(s.DiskIO))
		for k, v := range s.DiskIO {
			sample.DiskIO[k] = inventory.DiskCounters(v)
		}
	}
	if len(s.NetIO) > 0 {
		sample.NetIO = make(map[string]inventory.NetCounters, len(s.NetIO))
		for k, v := range s.NetIO {
			sample.NetIO[k] = inventory.NetCounters(v)
		}
	}
	return sample
}

func monitoringProblem(what string, err error) string {
	var structured *lima.Error
	if errors.As(err, &structured) {
		return FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	return FormatError("Could not "+what, err.Error(), "")
}

func (w *Window) reconcileOpenChart(instances []lima.Instance, instancesKnown bool) {
	if w.charting == nil {
		return
	}
	if w.charting.metric == inventory.ChartHostCPU || w.charting.metric == inventory.ChartHostMemory {
		w.charting.refresh()
		return
	}
	if instancesKnown {
		found := false
		for _, inst := range instances {
			if inst.Name == w.charting.targetName {
				found = true
				break
			}
		}
		if !found {
			w.charting.close()
			return
		}
	}
	w.charting.refresh()
}

func (w *Window) allocationSummary(hostSnap inventory.HostSnapshot) inventory.AllocationSummary {
	snap := w.store.Snapshot()
	hostCPUs, hostCPUsKnown := hostSnap.LogicalCPUs, hostSnap.LogicalCPUsKnown
	hostMem, hostMemKnown := hostSnap.Memory.Total, hostSnap.Memory.Known
	if (!hostCPUsKnown || !hostMemKnown) && w.services.HostResources != nil {
		fallback := w.services.HostResources(w.env)
		if !hostCPUsKnown && fallback.CPUs > 0 {
			hostCPUs, hostCPUsKnown = fallback.CPUs, true
		}
		if !hostMemKnown && fallback.MemoryGiB > 0 {
			hostMem, hostMemKnown = uint64(fallback.MemoryGiB)<<30, true
		}
	}
	summary := inventory.BuildAllocationSummary(
		snap.Instances, snap.Loaded && snap.Err == nil,
		hostCPUs, hostCPUsKnown,
		hostMem, hostMemKnown,
	)
	summary.EffectiveConsumption = w.monitor.AggregatedConsumption()
	return summary
}
