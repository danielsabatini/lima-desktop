package ui

import (
	"context"
	"errors"
	"time"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	monitoringInterval  = 5 * time.Second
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
	readHost := w.services.ReadHostMetrics
	monitor := w.monitor
	dispatch := w.dispatch

	w.dispatch.monitorPoll(ctx, monitoringInterval, func(cycleCtx context.Context) {
		gen, ok := monitor.HostTarget()
		if !ok || cycleCtx.Err() != nil {
			return
		}
		readCtx, readCancel := context.WithTimeout(cycleCtx, hostCollectTimeout)
		sample, err := readHost(readCtx, env)
		readCancel()
		if cycleCtx.Err() != nil {
			return
		}
		var formattedErr error
		if err != nil {
			formattedErr = errors.New(monitoringProblem("read host metrics", err))
		}
		monitor.RecordHost(gen, sample, formattedErr, dispatch.now())
		if w.ctx.Err() != nil || cycleCtx.Err() != nil {
			return
		}
		dispatch.onUI(func() {
			if w.ctx.Err() == nil && w.resourcing != nil {
				w.resourcing.refresh()
			}
		})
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
	if !wantGuest && !wantDisk {
		return
	}
	if !wantGuest {
		w.startHostDiskOnlyRead(name, dir, gen)
		return
	}
	if w.dispatch.monitorPoll == nil {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.instanceMonitorCancel = cancel
	guestFn, dirSizeFn := w.guestMetrics, w.services.AllocatedDirSize
	w.dispatch.monitorPoll(ctx, monitoringInterval, func(cycleCtx context.Context) {
		w.collectInstanceOnce(cycleCtx, name, gen, guestFn, dirSizeFn)
	})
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
	cycleCtx context.Context, name string, gen uint64,
	guestFn GuestMetricsFunc, dirSizeFn func(string) (uint64, bool),
) {
	curName, curDir, curGen, curWantGuest, curWantDisk := w.monitor.InstanceTarget()
	if !curWantGuest || curName != name || curGen != gen || cycleCtx.Err() != nil {
		return
	}
	mapped, cancelled, guestErr := readGuestSample(cycleCtx, curName, guestFn)
	if cancelled {
		return
	}
	hostDisk, hostDiskOK := readHostDiskFootprint(curDir, curWantDisk, dirSizeFn)
	if cycleCtx.Err() != nil || w.ctx.Err() != nil {
		return
	}
	w.monitor.RecordInstance(curName, curGen, mapped, guestErr, hostDisk, hostDiskOK, w.dispatch.now())
	w.notifyMonitoringUI(cycleCtx)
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
		if w.ctx.Err() == nil {
			w.details.showMonitoring(w.monitor.InstanceSnapshot())
		}
	})
}

func guestSampleFromLima(s lima.GuestMetricsSample) inventory.GuestSample {
	return inventory.GuestSample{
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
	}
}

func monitoringProblem(what string, err error) string {
	var structured *lima.Error
	if errors.As(err, &structured) {
		return FormatError("Could not "+structured.Context, structured.Cause, structured.SuggestedAction)
	}
	return FormatError("Could not "+what, err.Error(), "")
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
	return inventory.BuildAllocationSummary(
		snap.Instances, snap.Loaded && snap.Err == nil,
		hostCPUs, hostCPUsKnown,
		hostMem, hostMemKnown,
	)
}
