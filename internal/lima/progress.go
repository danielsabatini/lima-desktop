package lima

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

// maxStepRunes limits the text of a step, which comes from Lima.
const maxStepRunes = 120

// Step is a phase of an operation, as reported by limactl while it runs. A step
// with the same Key as the previous one replaces its text.
type Step struct {
	Key  string
	Text string
	// Warning marks a step that deserves attention, such as a forced shutdown.
	Warning bool
}

// ProgressFunc receives the steps of an operation. It is called from a goroutine
// of the operation.
type ProgressFunc func(Step)

// The messages of limactl that describe progress. Their text is not a contract of
// Lima: a message that changes only stops being shown.
var (
	downloading = regexp.MustCompile(`^Downloading the (.+?) \(`)
	// Lima 2.3.0: "( 1/5) 🕐 SSH connection (essential)".
	numberedPhase = regexp.MustCompile(`^\(\s*(\d+)/(\d+)\) 🕐 (.+?)(?: \((?:essential|optional|final)\))?$`)
	// Lima 2.0.0: `Waiting for the essential requirement 1 of 3: "ssh"`.
	awaitedPhase = regexp.MustCompile(`^Waiting for the (essential|optional|final) requirement (\d+) of (\d+): (.+)$`)
	forcedKill   = regexp.MustCompile(`^QEMU did not exit in ([^,]+), forcibly killing`)
)

// progressReader turns the lines of the standard error of limactl into steps.
type progressReader struct {
	report   ProgressFunc
	redactor Redactor
	// artifact is the file that limactl is obtaining.
	artifact string
	// booting reports that the virtual machine was started. Phases seen before
	// belong to a previous boot, which Lima 2.0.0 repeats when restarting.
	booting bool
	last    Step
}

// line reads one line, which is either a JSON log message or plain text.
func (p *progressReader) line(line []byte) {
	line = bytes.TrimSpace(line)
	var entry logLine
	if err := json.Unmarshal(line, &entry); err != nil || entry.Level == "" {
		if match := downloading.FindSubmatch(line); match != nil {
			p.file(string(match[1]), "Downloading the ", ": not in the cache yet")
		}
		return
	}
	message := strings.TrimPrefix(entry.Msg, "[hostagent] ")
	switch entry.Level {
	case "info":
		p.message(message)
	case "warning":
		if match := forcedKill.FindStringSubmatch(message); match != nil {
			p.send(Step{
				Key:     "force",
				Text:    cleanText("The guest did not respond in "+match[1]+": Lima is forcing the shutdown", p.redactor),
				Warning: true,
			})
		}
	}
}

// message reads the text of a log message.
func (p *progressReader) message(message string) {
	if artifact, found := strings.CutPrefix(message, "Attempting to download the "); found {
		p.file(artifact, "Preparing the ", "")
		return
	}
	switch {
	case strings.HasPrefix(message, "Using cache ") && p.artifact != "":
		p.file(p.artifact, "Using the ", " already downloaded")
	case strings.HasPrefix(message, "Resize instance "):
		p.step("disk", "Preparing the disk")
	case strings.HasPrefix(message, "Starting QEMU"), strings.HasPrefix(message, "Starting VZ"):
		p.booting = true
		p.step("boot", "Booting the virtual machine")
	case strings.HasPrefix(message, "Shutting down QEMU with the power button"),
		message == "Sending QMP system_powerdown command":
		p.step("powerdown", "Asking the guest to shut down")
	case message == "Waiting for the instance to shut down":
		p.step("shutdown", "Waiting for the instance to shut down")
	case !p.booting:
		return
	case message == "Waiting for the guest agent to be running":
		p.step("agent", "Waiting for the guest agent")
	default:
		p.phase(message)
	}
}

// phase reads a numbered phase of the boot.
func (p *progressReader) phase(message string) {
	if match := numberedPhase.FindStringSubmatch(message); match != nil {
		p.step("phase "+match[1]+" "+match[3], "Step "+match[1]+" of "+match[2]+": "+match[3])
		return
	}
	if match := awaitedPhase.FindStringSubmatch(message); match != nil {
		kind := strings.ToUpper(match[1][:1]) + match[1][1:]
		description := strings.Trim(match[4], "\"`")
		p.step(match[1]+" "+match[2], kind+" step "+match[2]+" of "+match[3]+": "+description)
	}
}

// file reports the situation of a file that limactl needs.
func (p *progressReader) file(artifact, before, after string) {
	p.artifact = artifact
	name := artifact
	switch artifact {
	case "image":
		name = "system image"
	case "nerdctl archive":
		name = "container tools"
	}
	p.step("file "+artifact, before+name+after)
}

// step reports a step with a text that is safe to show.
func (p *progressReader) step(key, text string) {
	p.send(Step{Key: key, Text: cleanText(text, p.redactor)})
}

func (p *progressReader) send(step Step) {
	if step == p.last {
		return
	}
	p.last = step
	p.report(step)
}

// cleanText redacts text from Lima and fits it for a single line.
func cleanText(text string, redactor Redactor) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, redactor.Redact(text))
	if runes := []rune(text); len(runes) > maxStepRunes {
		text = string(runes[:maxStepRunes-1]) + "…"
	}
	return text
}
