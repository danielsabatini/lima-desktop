// Command lima-desktop is a graphical interface to manage the virtual machines
// of Lima.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"fyne.io/fyne/v2/app"

	"lima-desktop/internal/applog"
	"lima-desktop/internal/buildinfo"
	"lima-desktop/internal/environment"
	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
	"lima-desktop/internal/platform"
	"lima-desktop/internal/singleinstance"
	"lima-desktop/internal/ui"
)

// appID identifies the application to the desktop and names its preferences.
const appID = "lima-desktop"

// main only builds the parts of the application and connects them.
func main() {
	info := buildinfo.Current()
	if handleVersionFlag(os.Args, os.Stdout, info) {
		return
	}
	if len(os.Args) == 4 && os.Args[1] == lima.SerialConsoleFlag {
		os.Exit(runSerialConsole(os.Args[2], os.Args[3]))
	}
	// Before the lock of the single instance: Terminal runs this mode in its own
	// process, while the window of the application stays open.
	if len(os.Args) == 3 && os.Args[1] == platform.TerminalRequestFlag {
		os.Exit(runTerminalRequest(os.Args[2]))
	}

	// Without a home directory the redaction of home paths is skipped and the
	// log directory may be unavailable; both are reported below.
	home, homeErr := os.UserHomeDir()
	// Only one copy runs for each user. This comes before the log is opened, so
	// that a second copy never writes to it.
	instance, instanceErr := acquireInstance()
	if errors.Is(instanceErr, singleinstance.ErrAlreadyRunning) {
		fmt.Fprintln(os.Stderr, "Lima Desktop is already running")
		return
	}
	logDir, logDirErr := platform.LogDir()

	redactor := lima.NewRedactor(home, os.Getenv("LIMA_HOME"))
	// An empty directory makes Open fall back to the standard error.
	log := applog.Open(logDir, redactor.Redact)
	defer func() {
		if err := log.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "lima-desktop:", redactor.Redact(err.Error()))
		}
	}()
	if homeErr != nil {
		log.Logger.Warn("home directory unknown", "error", homeErr)
	}
	if logDirErr != nil {
		log.Logger.Warn("log directory unknown", "error", logDirErr)
	}
	var warnings []string
	if problem := log.Problem(); problem != nil {
		warnings = append(warnings, "Log file unavailable: "+redactor.Redact(problem.Error()))
	}

	if instanceErr != nil {
		log.Logger.Warn("single instance check unavailable", "error", instanceErr)
		warnings = append(warnings, "Single instance check unavailable: "+redactor.Redact(instanceErr.Error()))
	}

	log.Logger.Info("application started")
	client := func(env environment.Environment) lima.Client {
		return lima.Client{
			Runner:   lima.ExecRunner{Path: env.LimactlPath},
			Redactor: lima.NewRedactor(home, env.LimaHome),
		}
	}
	window := ui.NewWindow(app.NewWithID(appID), ui.Services{
		Discover: environment.NewDiscoverer(redactor).Discover,
		NewLister: func(env environment.Environment) inventory.ListFunc {
			return client(env).List
		},
		NewActions: func(env environment.Environment) inventory.RunFunc {
			return client(env).Do
		},
		NewGuestOS: func(env environment.Environment) inventory.GuestFunc {
			return client(env).GuestOS
		},
		NewWatcher: func(env environment.Environment) ui.WatchFunc {
			return client(env).Watch
		},
		NewTemplates: func(env environment.Environment) ui.TemplatesFunc {
			return client(env).Templates
		},
		NewCreator: func(env environment.Environment) ui.CreateFunc {
			return client(env).Create
		},
		NewEditor: func(env environment.Environment) ui.EditFunc {
			return client(env).Edit
		},
		NewCloner: func(env environment.Environment) ui.CloneFunc {
			return client(env).Clone
		},
		HasViewer: func() bool {
			_, found := platform.FindViewer()
			return found
		},
		OpenDisplay: func(ctx context.Context, env environment.Environment, instance lima.Instance) error {
			return openDisplay(ctx, instance, client(env).Redactor)
		},
		NewGuestGraphics: func(env environment.Environment) ui.GuestGraphicsFunc {
			return client(env).GuestGraphics
		},
		NewSnapshots: func(env environment.Environment) ui.Snapshots {
			return ui.Snapshots{List: client(env).Snapshots, Run: client(env).Snapshot}
		},
		NewDisks: func(env environment.Environment) ui.Disks {
			return ui.Disks{List: client(env).Disks, Run: client(env).Disk}
		},
		NewNetworks: func(env environment.Environment) ui.Networks {
			return ui.Networks{List: client(env).Networks, Run: client(env).Network}
		},
		NewGuestAddresses: func(env environment.Environment) ui.GuestAddressesFunc {
			return client(env).GuestAddresses
		},
		OpenShell: func(ctx context.Context, env environment.Environment, name string) error {
			args, err := (lima.ShellRequest{Name: name, LimaPath: env.LimactlPath}).Args()
			if err != nil {
				return err
			}
			if err := platform.OpenTerminal(ctx, args); err != nil {
				return errors.New(client(env).Redactor.Redact(err.Error()))
			}
			return nil
		},
		OpenConsole: func(ctx context.Context, env environment.Environment, instance lima.Instance) error {
			executable, err := os.Executable()
			if err != nil {
				return errors.New(client(env).Redactor.Redact(err.Error()))
			}
			args, err := (lima.ConsoleRequest{
				Name: instance.Name, Dir: instance.Dir, Executable: executable,
			}).Args()
			if err != nil {
				return err
			}
			if err := platform.OpenTerminal(ctx, args); err != nil {
				return errors.New(client(env).Redactor.Redact(err.Error()))
			}
			return nil
		},
		HostResources:     hostResources,
		ReadHostMetrics:   readHostMetrics(home),
		ReadHostProcesses: readHostProcesses,
		NewGuestMetrics: func(env environment.Environment) ui.GuestMetricsFunc {
			return client(env).GuestMetrics
		},
		DirSize:          platform.DirSize,
		AllocatedDirSize: platform.AllocatedDirSize,
		InspectFile:      platform.InspectFile,
		Home:             home,

		BuildInfo: info,
		LogFile:   log.Path,
		Warnings:  warnings,
		Logger:    log.Logger,
	})
	stopServing := serve(instance, log.Logger, window.FocusRequested)
	window.Start()
	window.ShowAndRun()
	stopServing()
	window.Close()
	log.Logger.Info("application closed")
}

// handleVersionFlag prints build metadata to out and reports whether the process
// should exit immediately without opening the GUI or locking single instance.
func handleVersionFlag(args []string, out io.Writer, info buildinfo.Info) bool {
	if len(args) != 2 || args[1] != "--version" {
		return false
	}
	_, _ = fmt.Fprint(out, info.FormatCLI())
	return true
}

// openDisplay shows the VNC display of a running instance in the viewer. The
// password stays in this function: it reaches the viewer through a private file.
func openDisplay(ctx context.Context, instance lima.Instance, redactor lima.Redactor) error {
	session, err := lima.ReadDisplaySession(instance.Dir)
	if err == nil {
		err = platform.OpenViewer(ctx, instance.Name, session.Host, session.Port, session.Password)
	}
	if err != nil {
		return errors.New(redactor.Redact(err.Error()))
	}
	return nil
}

// runSerialConsole connects the current terminal to a QEMU serial.sock and
// returns the process exit code. It runs without opening the GUI or logs.
func runSerialConsole(name, dir string) int {
	home, _ := os.UserHomeDir()
	redactor := lima.NewRedactor(home, os.Getenv("LIMA_HOME"))
	if err := lima.ValidateName(name); err != nil || !filepath.IsAbs(dir) || filepath.Base(dir) != name {
		fmt.Fprintln(os.Stderr, "lima-desktop: invalid serial console target")
		waitForClose()
		return 1
	}
	if err := platform.RunSerialConsole(context.Background(), name, dir, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lima-desktop:", redactor.Redact(err.Error()))
		waitForClose()
		return 1
	}
	return 0
}

// runTerminalRequest runs a request that the application wrote for Terminal on
// macOS. It only returns if the request is refused or cannot be run.
func runTerminalRequest(path string) int {
	home, _ := os.UserHomeDir()
	redactor := lima.NewRedactor(home, os.Getenv("LIMA_HOME"))
	self, _ := os.Executable()
	located, _ := lima.Locate()
	err := platform.RunTerminalRequest(path, terminalProgramAllowed(self, located))
	fmt.Fprintln(os.Stderr, "lima-desktop:", redactor.Redact(err.Error()))
	waitForClose()
	return 1
}

// terminalProgramAllowed tells which programs a terminal request may run: this
// executable (the serial console), Lima by its usual name, and the Lima that
// was located here, which may have another name when LIMACTL is set. The path
// must be absolute and clean, so that it cannot point elsewhere.
func terminalProgramAllowed(self, located string) func(string) bool {
	return func(program string) bool {
		if !filepath.IsAbs(program) || filepath.Clean(program) != program {
			return false
		}
		return program == self || program == located || filepath.Base(program) == "limactl"
	}
}

func waitForClose() {
	if !platform.IsTerminal(os.Stdin) {
		return
	}
	fmt.Fprint(os.Stderr, "Press Enter to close...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

// hostResources measures the computer, which limits a new instance.
func hostResources(env environment.Environment) inventory.HostResources {
	memory, memoryKnown := platform.HostMemory()
	free, freeKnown := platform.FreeSpace(env.LimaHome)
	return inventory.NewHostResources(runtime.NumCPU(), memory, memoryKnown, free, freeKnown)
}

func readHostMetrics(home string) func(context.Context, environment.Environment) (inventory.HostSample, error) {
	return func(_ context.Context, env environment.Environment) (inventory.HostSample, error) {
		limaDir := env.LimaHome
		if limaDir == "" {
			if custom := os.Getenv("LIMA_HOME"); filepath.IsAbs(custom) {
				limaDir = custom
			} else if filepath.IsAbs(home) {
				limaDir = filepath.Join(home, ".lima")
			}
		}
		sample := platform.ReadHostSample(limaDir)
		return inventory.HostSample{
			LogicalCPUs:      sample.LogicalCPUs,
			CPUTotal:         sample.CPU.Total,
			CPUIdle:          sample.CPU.Idle,
			CPUKnown:         sample.CPUKnown,
			MemTotal:         sample.Memory.Total,
			MemAvailable:     sample.Memory.Available,
			MemoryKnown:      sample.MemoryKnown,
			StorageTotal:     sample.Storage.Total,
			StorageUsed:      sample.Storage.Used,
			StorageAvailable: sample.Storage.Available,
			StorageKnown:     sample.StorageKnown,
			IOSupported:      sample.IOSupported,
			DiskIO:           hostDiskCounters(sample.Disks),
			DiskIOKnown:      sample.DisksKnown,
			NetIO:            hostNetCounters(sample.Networks),
			NetIOKnown:       sample.NetworksKnown,
		}, nil
	}
}

func hostDiskCounters(disks map[string]platform.HostDiskCounters) map[string]inventory.DiskCounters {
	out := make(map[string]inventory.DiskCounters, len(disks))
	for name, c := range disks {
		out[name] = inventory.DiskCounters{ReadBytes: c.ReadBytes, WriteBytes: c.WriteBytes}
	}
	return out
}

func hostNetCounters(networks map[string]platform.HostNetCounters) map[string]inventory.NetCounters {
	out := make(map[string]inventory.NetCounters, len(networks))
	for name, c := range networks {
		out[name] = inventory.NetCounters{RXBytes: c.RXBytes, TXBytes: c.TXBytes}
	}
	return out
}

func readHostProcesses(
	_ context.Context, _ environment.Environment, targets []inventory.HostProcessTarget,
) (inventory.HostProcessSnapshot, error) {
	pTargets := make([]platform.ProcessTarget, len(targets))
	for i, target := range targets {
		pTargets[i] = platform.ProcessTarget(target)
	}
	raw := platform.ReadHostProcessesSample("", pTargets)
	out := inventory.HostProcessSnapshot{
		HostCPUTicks: raw.HostCPUTicks,
		HostCPUKnown: raw.HostCPUKnown,
		LogicalCPUs:  raw.LogicalCPUs,
		Instances:    make(map[string]inventory.HostProcessSample, len(raw.Instances)),
	}
	for name, sample := range raw.Instances {
		procs := make([]inventory.HostProcessTick, len(sample.Processes))
		for i, p := range sample.Processes {
			procs[i] = inventory.HostProcessTick(p)
		}
		out.Instances[name] = inventory.HostProcessSample{
			Processes:   procs,
			MemoryBytes: sample.MemoryBytes,
			MemoryKnown: sample.MemoryKnown,
		}
	}
	return out, nil
}

func acquireInstance() (*singleinstance.Server, error) {
	dir, err := platform.SocketDir()
	if err != nil {
		return nil, err
	}
	return singleinstance.Acquire(dir)
}

// serve answers other copies of the application until the returned function is
// called. instance is nil if the check is unavailable.
func serve(instance *singleinstance.Server, logger *slog.Logger, onFocus func()) (stop func()) {
	if instance == nil {
		return func() {
			// Nothing was started.
		}
	}
	var group sync.WaitGroup
	group.Go(func() { instance.Serve(logger, onFocus) })
	return func() {
		if err := instance.Close(); err != nil {
			logger.Warn("close single instance channel", "error", err)
		}
		group.Wait()
	}
}
