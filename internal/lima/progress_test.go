package lima

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func logged(message string) string {
	quoted, err := json.Marshal(message)
	if err != nil {
		panic(err)
	}
	return `{"level":"info","msg":` + string(quoted) + `}`
}

// steps feeds lines to a reader and returns what it reports.
func steps(lines ...string) []Step {
	var reported []Step
	reader := progressReader{
		report:   func(step Step) { reported = append(reported, step) },
		redactor: NewRedactor("/home/ana", ""),
	}
	for _, line := range lines {
		reader.line([]byte(line))
	}
	return reported
}

func texts(reported []Step) []string {
	var all []string
	for _, step := range reported {
		all = append(all, step.Text)
	}
	return all
}

// The lines are those printed by Lima 2.0.0 and 2.3.0 (research.md R8).
func TestProgressOfACreation(t *testing.T) {
	got := steps(
		logged("Terminal is not available, proceeding without opening an editor"),
		logged("Attempting to download the image"),
		"Downloading the image (image.raw)",
		logged("Downloaded the image from `http://x/image.raw`"),
		logged("Resize instance dev's disk from 4MiB to 5GiB"),
		logged("Attempting to download the nerdctl archive"),
		logged("Using cache `/home/ana/.cache/lima/data`"),
		logged("Run `limactl start dev` to start the instance."),
	)

	want := []string{
		"Preparing the system image",
		"Downloading the system image: not in the cache yet",
		"Preparing the disk",
		"Preparing the container tools",
		"Using the container tools already downloaded",
	}
	if !slices.Equal(texts(got), want) {
		t.Fatalf("steps = %q, want %q", texts(got), want)
	}
	// The states of one file are the same step.
	if got[0].Key != got[1].Key || got[1].Key == got[3].Key || got[3].Key != got[4].Key {
		t.Errorf("steps = %+v", got)
	}
}

func TestProgressOfAStart(t *testing.T) {
	for name, test := range map[string]struct {
		lines []string
		want  []string
	}{
		"2.3.0": {
			[]string{
				logged("[hostagent] Starting QEMU (hint: to watch the boot progress, see `x`)"),
				logged("( 1/5) 🕐 SSH connection (essential)"),
				logged("( 1/5) ✅ SSH connection"),
				logged("(12/12) 🕐 Boot scripts to be finished"),
				logged("READY. Run `limactl shell p` to open the shell."),
			},
			[]string{"Booting the virtual machine", "Step 1 of 5: SSH connection",
				"Step 12 of 12: Boot scripts to be finished"},
		},
		"2.0.0": {
			[]string{
				// A restart first repeats the end of the previous boot.
				logged(`[hostagent] Waiting for the guest agent to be running`),
				logged(`[hostagent] Waiting for the final requirement 1 of 1: "boot scripts must have finished"`),
				logged(`[hostagent] Starting QEMU (hint: to watch the boot progress, see "x")`),
				logged(`[hostagent] Waiting for the essential requirement 1 of 3: "ssh"`),
				logged(`[hostagent] The essential requirement 1 of 3 is satisfied`),
				logged(`[hostagent] Waiting for the guest agent to be running`),
				logged(`[hostagent] Waiting for the final requirement 1 of 1: "boot scripts must have finished"`),
			},
			[]string{"Booting the virtual machine", "Essential step 1 of 3: ssh", "Waiting for the guest agent",
				"Final step 1 of 1: boot scripts must have finished"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := texts(steps(test.lines...)); !slices.Equal(got, test.want) {
				t.Errorf("steps = %q, want %q", got, test.want)
			}
		})
	}
}

func TestProgressIgnoresWhatItDoesNotKnow(t *testing.T) {
	got := steps("", "{", "panic: boom", logged("Something new"), logged("Using cache `x`"),
		`{"level":"warning","msg":"Attempting to download the image"}`,
		logged("( 1/5) ✅ SSH connection"))
	if len(got) != 0 {
		t.Errorf("steps = %+v", got)
	}
}

func TestProgressTextIsCleaned(t *testing.T) {
	got := steps(logged("Starting QEMU"),
		logged("( 1/2) 🕐 /home/ana/a\x1b[31m\tb "+strings.Repeat("é", 300)))
	got = got[1:]
	if len(got) != 1 {
		t.Fatalf("steps = %+v", got)
	}
	text := got[0].Text
	if strings.Contains(text, "/home/ana") || strings.ContainsAny(text, "\x1b\t\n") ||
		len([]rune(text)) > maxStepRunes || !strings.HasSuffix(text, "…") {
		t.Errorf("text = %q", text)
	}
}

func TestProgressOfAShutdown(t *testing.T) {
	got := steps(
		// Repeated phases from the previous boot in Lima 2.0.0 must be ignored.
		logged(`[hostagent] Waiting for the guest agent to be running`),
		logged("[hostagent] Shutting down QEMU with the power button"),
		logged("[hostagent] Sending QMP system_powerdown command"),
		`{"level":"warning","msg":"[hostagent] QEMU did not exit in 3m0s, forcibly killing QEMU"}`,
		logged("Waiting for the instance to shut down"),
	)

	want := []string{
		"Asking the guest to shut down",
		"The guest did not respond in 3m0s: Lima is forcing the shutdown",
		"Waiting for the instance to shut down",
	}
	if !slices.Equal(texts(got), want) {
		t.Fatalf("steps = %q, want %q", texts(got), want)
	}
	if got[0].Warning || !got[1].Warning || got[2].Warning {
		t.Errorf("warnings = %+v", got)
	}
}
