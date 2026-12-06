package ui

import (
	"context"
	"errors"
	"time"

	"fyne.io/fyne/v2/widget"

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
	w.highlightHostMonitoring(enabled)
	if !enabled {
		w.stopHostMonitor()
	} else {
		w.startHostMonitor()
	}
	if w.resourcing != nil {
		w.resourcing.refresh()
	}
	w.listing.setUsageVisible(enabled)
}

func (w *Window) setInstanceMonitoring(enabled bool) {
	saveInstanceMonitoringPref(w.preferences, enabled)
	w.monitor.SetInstanceEnabled(enabled)
	if w.settingsInstanceCheck != nil {
		w.settingsInstanceCheck.setChecked(enabled)
	}
	w.highlightInstanceMonitoring(enabled)
	w.showMonitoring(w.monitor.InstanceSnapshot())
	if !enabled {
		w.stopInstanceMonitor()
		return
	}
	w.restartInstanceMonitor()
}

// highlightHostMonitoring gives the top-bar Resources button the primary
// highlight while host monitoring is enabled.
func (w *Window) highlightHostMonitoring(on bool) {
	importance := widget.LowImportance
	if on {
		importance = widget.HighImportance
	}
	if button := w.bar.resources; button.Importance != importance {
		button.Importance = importance
		button.Refresh()
	}
}

// highlightInstanceMonitoring gives the instance Monitoring button the primary
// highlight while instance monitoring is enabled, matching Snapshots.
func (w *Window) highlightInstanceMonitoring(on bool) {
	importance := widget.LowImportance
	if on {
		importance = widget.HighImportance
	}
	if button := w.actions.monitor; button.Importance != importance {
		button.Importance = importance
		button.Refresh()
	}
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
	w.dispatch.monitorPoll(ctx, w.monitor.Interval(), func(cycleCtx context.Context) {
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
	w.collectInstanceProcesses(cycleCtx, gen, env, now)
	w.collectInstanceDiskUsage(cycleCtx, gen)
	w.notifyHostMonitoringUI(cycleCtx)
}

// collectInstanceProcesses reads the host processes of each running instance
// for the usage summary of the instance list.
func (w *Window) collectInstanceProcesses(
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

// collectInstanceDiskUsage measures the directory of each running instance for
// the usage summary of the instance list.
func (w *Window) collectInstanceDiskUsage(ctx context.Context, gen uint64) {
	if w.services.AllocatedDirSize == nil || ctx.Err() != nil {
		return
	}
	snap := w.store.Snapshot()
	if !snap.Loaded || snap.Err != nil {
		return
	}
	used := map[string]uint64{}
	for _, inst := range snap.Instances {
		if inst.State != lima.StateRunning || inst.Dir == "" {
			continue
		}
		if size, ok := w.services.AllocatedDirSize(inst.Dir); ok {
			used[inst.Name] = size
		}
	}
	w.monitor.RecordInstanceDiskUsage(gen, used)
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
		w.listing.widget.Refresh()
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
	if !w.started || !w.monitor.InstanceSnapshot().Enabled || w.dispatch.monitorPoll == nil {
		return
	}
	name, gen, wantGuest := w.monitor.InstanceTarget()
	if !wantGuest {
		return
	}
	ctx, cancel := context.WithCancel(w.ctx)
	w.instanceMonitorCancel = cancel
	guestFn := w.guestMetrics
	w.dispatch.monitorPoll(ctx, w.monitor.Interval(), func(cycleCtx context.Context) {
		w.collectInstanceOnce(cycleCtx, name, gen, guestFn)
	})
}

func (w *Window) setMonitoringInterval(intervalSeconds int) error {
	if err := w.monitor.SetInterval(time.Duration(intervalSeconds) * time.Second); err != nil {
		return err
	}
	saveMonitoringIntervalPref(w.preferences, intervalSeconds)
	if w.monitor.HostSnapshot().Enabled {
		w.startHostMonitor()
	}
	if w.monitor.InstanceSnapshot().Enabled {
		w.restartInstanceMonitor()
	}
	w.showMonitoring(w.monitor.InstanceSnapshot())
	return nil
}

// collectInstanceOnce reads the guest metrics of the selected instance while
// it is still the target of the current generation.
func (w *Window) collectInstanceOnce(cycleCtx context.Context, name string, gen uint64, guestFn GuestMetricsFunc) {
	curName, curGen, wantGuest := w.monitor.InstanceTarget()
	if curGen != gen || !wantGuest || curName != name || cycleCtx.Err() != nil {
		return
	}
	now := w.dispatch.now()
	sample, cancelled, guestErr := readGuestSample(cycleCtx, name, guestFn)
	if cancelled || w.ctx.Err() != nil {
		return
	}
	w.monitor.RecordInstance(name, gen, sample, guestErr, now)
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

func (w *Window) notifyMonitoringUI(ctx context.Context) {
	if w.ctx.Err() != nil || ctx.Err() != nil {
		return
	}
	w.dispatch.onUI(func() {
		if w.ctx.Err() != nil {
			return
		}
		w.showMonitoring(w.monitor.InstanceSnapshot())
	})
}

func guestSampleFromLima(s lima.GuestMetricsSample) inventory.GuestSample {
	sample := inventory.GuestSample{
		CPUTotal:         s.CPU.Total,
		CPUIdle:          s.CPU.Idle,
		CPUKnown:         s.CPUKnown,
		VCPUs:            s.VCPUs,
		VCPUsKnown:       s.VCPUsKnown,
		MemTotal:         s.Memory.Total,
		MemAvailable:     s.Memory.Available,
		MemoryKnown:      s.MemoryKnown,
		StorageTotal:     s.RootStorage.Total,
		StorageUsed:      s.RootStorage.Used,
		StorageAvailable: s.RootStorage.Available,
		StorageKnown:     s.RootStorageKnown,
		UptimeSeconds:    s.UptimeSeconds,
		UptimeKnown:      s.UptimeKnown,
		DiskIOKnown:      s.DiskIOKnown,
		NetIOKnown:       s.NetIOKnown,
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
