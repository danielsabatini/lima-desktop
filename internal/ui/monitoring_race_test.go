package ui

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

func TestMonitoringCollectorsLifecycleRace(t *testing.T) {
	app := test.NewTempApp(t)
	fake := monitoringServices()
	var hostCalls, guestCalls atomic.Int32
	services := fake.services()
	services.ReadHostMetrics = func(ctx context.Context, _ environment.Environment) (inventory.HostSample, error) {
		hostCalls.Add(1)
		select {
		case <-ctx.Done():
			return inventory.HostSample{}, ctx.Err()
		case <-time.After(15 * time.Millisecond):
			return fake.hostSample, nil
		}
	}
	services.NewGuestMetrics = func(environment.Environment) GuestMetricsFunc {
		return func(ctx context.Context, name string) (lima.GuestMetricsSample, error) {
			guestCalls.Add(1)
			select {
			case <-ctx.Done():
				return lima.GuestMetricsSample{}, ctx.Err()
			case <-time.After(15 * time.Millisecond):
				return fake.guestMetrics[name], nil
			}
		}
	}
	services.ReadHostProcesses = func(ctx context.Context, _ environment.Environment, _ []inventory.HostProcessTarget) (inventory.HostProcessSnapshot, error) {
		select {
		case <-ctx.Done():
			return inventory.HostProcessSnapshot{}, ctx.Err()
		case <-time.After(10 * time.Millisecond):
			return inventory.HostProcessSnapshot{HostCPUTicks: 2000, HostCPUKnown: true, LogicalCPUs: 4}, nil
		}
	}

	var group sync.WaitGroup
	var uiMu sync.Mutex
	dispatch := goroutines(&group)
	// Fyne's headless test driver executes fyne.Do on the caller goroutine instead
	// of serializing onto a dedicated UI thread; serialize onUI here to model the
	// real desktop event loop while keeping all background/collector goroutines real.
	dispatch.onUI = func(update func()) {
		uiMu.Lock()
		defer uiMu.Unlock()
		update()
	}

	window := newWindow(app, services, dispatch)
	window.group = &group
	window.Start()

	time.Sleep(30 * time.Millisecond)
	dispatch.onUI(func() {
		window.setHostMonitoring(true)
		window.setInstanceMonitoring(true)
		if len(window.listing.instances) > 0 {
			window.listing.widget.Select(0)
		}
	})
	time.Sleep(40 * time.Millisecond)
	dispatch.onUI(func() {
		if len(window.listing.instances) > 2 {
			window.listing.widget.Select(2)
		}
		window.setHostMonitoring(false)
		window.setHostMonitoring(true)
	})
	time.Sleep(25 * time.Millisecond)
	dispatch.onUI(func() {
		_ = window.setMonitoringTiming(2, 5)
		_ = window.monitor.HistorySnapshot("web", inventory.ChartGuestCPU, time.Now())
		_ = window.monitor.HistorySnapshot("web", inventory.ChartInstanceHostCPU, time.Now())
		_ = window.monitor.AggregatedConsumption()
	})
	time.Sleep(25 * time.Millisecond)
	// Close must cancel active collectors and wait for all goroutines cleanly.
	window.Close()

	if hostCalls.Load() == 0 || guestCalls.Load() == 0 {
		t.Errorf("expected concurrent collections to run: host=%d guest=%d", hostCalls.Load(), guestCalls.Load())
	}
}
