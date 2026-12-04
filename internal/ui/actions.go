package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	commandsLabel       = "CLI"
	commandsDialogTitle = "CLI commands"
	allActions          = "All actions"
)

// lifecycleActions are offered in this order everywhere (FR-052).
var lifecycleActions = []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart}

// panelActions adds the deletion, offered only in the details panel to avoid
// removing an instance by accident.
var panelActions = append(append([]lima.Action{}, lifecycleActions...), lima.ActionDelete)

// commandActions are those whose command can be copied.
var commandActions = append(append(append([]lima.Action{}, panelActions...), protectionActions...), lima.ActionShell)

// availabilityActions includes Edit, Clone, Snapshots, Console and Display, which
// have buttons in the details panel; the commands of Console and Display are
// shown by CLI apart, since they depend on the instance.
var availabilityActions = append(append([]lima.Action{}, commandActions...),
	lima.ActionEdit, lima.ActionClone, lima.ActionSnapshots, lima.ActionConsole, lima.ActionDisplay)

// The prompt symbol distinguishes the interactive terminal from the CLI reference.
const shellGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M4 4h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zm0 2v12h16V6zm2 3 1.4-1.4 4.4 4.4-4.4 4.4L6 15l3-3zm7 5h5v2h-5z"/></svg>`

// displayGlyph depicts a desktop screen with a window, distinct from Console.
const displayGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M3 3h18a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1h-7v2h3v2H7v-2h3v-2H3a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1zm1 2v10h16V5H4zm2 2h8v5H6V7zm10 0h2v2h-2V7z"/></svg>`

// consoleGlyph depicts a serial/console screen distinct from Shell and CLI.
const consoleGlyph = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M3 5h18a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1zm1 2v10h16V7H4zm2 2h4v2H6V9zm0 4h12v2H6v-2zm6-4h6v2h-6V9z"/></svg>`

// actionHandler receives the action chosen by the user, the instance and the
// control that was used.
type actionHandler func(action lima.Action, name string, opener fyne.Focusable)

// actionsPanel offers the actions on the selected instance in one row. The
// reasons of those that are unavailable are shown by the details panel.
type actionsPanel struct {
	buttons  map[lima.Action]*widget.Button
	reasons  *widget.Label
	instance string
	content  *fyne.Container
	row      *fyne.Container
	// edit, clone and snapshots open their dialogs; commands shows the
	// equivalent CLI commands.
	edit           *widget.Button
	clone          *widget.Button
	snapshots      *widget.Button
	monitor        *widget.Button
	commands       *widget.Button
	restartSurface *restartSurface
}

func newActionsPanel(
	onAction actionHandler,
	onEdit, onClone, onSnapshots, onMonitor, onCommands func(name string, opener fyne.Focusable),
) *actionsPanel {
	panel := &actionsPanel{buttons: map[lima.Action]*widget.Button{}, reasons: captionLabel("")}
	panel.reasons.Wrapping = fyne.TextWrapWord
	row := container.NewHBox()
	panel.row = row
	add := func(action lima.Action) *widget.Button {
		button := widget.NewButtonWithIcon("", actionIcon(action), nil)
		button.OnTapped = func() { onAction(action, panel.instance, button) }
		panel.buttons[action] = button
		if action == lima.ActionRestart {
			button.Importance = widget.LowImportance
			panel.restartSurface = newRestartSurface(button)
			row.Add(panel.restartSurface)
			return button
		}
		row.Add(button)
		return button
	}
	// Management actions sit on the left below the instance name; lifecycle
	// controls sit on the right below the status, away from Delete and matching
	// the right-aligned quick controls of the instance list.
	// Icon buttons have no background, as in the top bar: a grey icon tells
	// that the action is unavailable, and the primary colour that a feature is
	// on, such as existing snapshots or enabled monitoring.
	for _, action := range protectionActions {
		add(action).Importance = widget.LowImportance
	}
	panel.edit = widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), nil)
	panel.edit.OnTapped = func() { onEdit(panel.instance, panel.edit) }
	panel.edit.Importance = widget.LowImportance
	panel.buttons[lima.ActionEdit] = panel.edit
	row.Add(panel.edit)
	panel.clone = widget.NewButtonWithIcon("", theme.ContentCopyIcon(), nil)
	panel.clone.OnTapped = func() { onClone(panel.instance, panel.clone) }
	panel.clone.Importance = widget.LowImportance
	panel.buttons[lima.ActionClone] = panel.clone
	row.Add(panel.clone)
	panel.snapshots = widget.NewButtonWithIcon("", theme.MediaPhotoIcon(), nil)
	panel.snapshots.OnTapped = func() { onSnapshots(panel.instance, panel.snapshots) }
	panel.snapshots.Importance = widget.LowImportance
	panel.buttons[lima.ActionSnapshots] = panel.snapshots
	row.Add(panel.snapshots)
	// Monitoring is always available: it only reads usage.
	panel.monitor = widget.NewButtonWithIcon("", resourcesIcon(), nil)
	panel.monitor.Importance = widget.LowImportance
	panel.monitor.OnTapped = func() { onMonitor(panel.instance, panel.monitor) }
	row.Add(panel.monitor)
	add(lima.ActionDelete).Importance = widget.DangerImportance
	row.Add(layout.NewSpacer())
	add(lima.ActionStart).Importance = widget.SuccessImportance
	add(lima.ActionStop).Importance = widget.WarningImportance
	add(lima.ActionRestart)

	shell := widget.NewButtonWithIcon(string(lima.ActionShell),
		theme.NewThemedResource(fyne.NewStaticResource("terminal.svg", []byte(shellGlyph))), nil)
	shell.OnTapped = func() { onAction(lima.ActionShell, panel.instance, shell) }
	panel.buttons[lima.ActionShell] = shell
	consoleBtn := widget.NewButtonWithIcon(string(lima.ActionConsole),
		theme.NewThemedResource(fyne.NewStaticResource("console.svg", []byte(consoleGlyph))), nil)
	consoleBtn.OnTapped = func() { onAction(lima.ActionConsole, panel.instance, consoleBtn) }
	panel.buttons[lima.ActionConsole] = consoleBtn
	displayBtn := widget.NewButtonWithIcon(string(lima.ActionDisplay),
		theme.NewThemedResource(fyne.NewStaticResource("display.svg", []byte(displayGlyph))), nil)
	displayBtn.OnTapped = func() { onAction(lima.ActionDisplay, panel.instance, displayBtn) }
	panel.buttons[lima.ActionDisplay] = displayBtn
	panel.commands = widget.NewButtonWithIcon(commandsLabel, theme.ComputerIcon(), nil)
	panel.commands.OnTapped = func() { onCommands(panel.instance, panel.commands) }
	panel.content = container.NewVBox(row)
	panel.content.Hide()
	return panel
}

func actionIcon(action lima.Action) fyne.Resource {
	switch action {
	case lima.ActionStart:
		return theme.MediaPlayIcon()
	case lima.ActionStop:
		return theme.MediaStopIcon()
	case lima.ActionDelete:
		return theme.DeleteIcon()
	case lima.ActionProtect, lima.ActionUnprotect:
		return protectionIcon(action)
	default:
		return theme.MediaReplayIcon()
	}
}

// show updates the panel for an instance, or hides it if instance is nil.
func (p *actionsPanel) show(instance *lima.Instance, check func(lima.Action) inventory.Availability) {
	if instance == nil {
		p.instance = ""
		p.content.Hide()
		return
	}
	p.instance = instance.Name
	// Actions unavailable for the same reason share one line.
	var reasons []string
	blocked := map[string][]lima.Action{}
	for _, action := range protectionActions {
		setVisible(p.buttons[action], applies(action, *instance))
	}
	offered := 0
	for _, action := range availabilityActions {
		if !applies(action, *instance) {
			continue
		}
		offered++
		availability := check(action)
		setEnabled(p.buttons[action], availability.Allowed)
		if availability.Allowed {
			continue
		}
		if _, known := blocked[availability.Reason]; !known {
			reasons = append(reasons, availability.Reason)
		}
		blocked[availability.Reason] = append(blocked[availability.Reason], action)
	}
	lines := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		names := actionNames(blocked[reason])
		if len(blocked[reason]) == offered {
			names = allActions
		}
		lines = append(lines, names+": "+reason)
	}
	p.restartSurface.Refresh()
	p.row.Refresh()
	p.reasons.SetText(strings.Join(lines, "\n"))
	setVisible(p.reasons, len(lines) > 0)
	// A command exists only for names that are safe to paste into a shell.
	setVisible(p.commands, lima.ValidateName(instance.Name) == nil)
	p.content.Show()
}

// actionNames writes a list such as "Start, Stop and Delete".
func actionNames(actions []lima.Action) string {
	names := make([]string, 0, len(actions))
	for _, action := range actions {
		names = append(names, string(action))
	}
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// button returns the button of an action.
func (p *actionsPanel) button(action lima.Action) *widget.Button {
	return p.buttons[action]
}

// showCommands lists the command of each action on an instance, without running
// any of them.
func (w *Window) showCommands(name string, opener fyne.Focusable) {
	content := container.NewVBox()
	for _, action := range commandActions {
		if command, ok := lima.CLICommand(action, name); ok {
			content.Add(sectionTitle(string(action)))
			content.Add(commandRow(command))
		}
	}
	for _, instance := range w.store.Snapshot().Instances {
		if instance.Name == name {
			if command, ok := lima.ConsoleCommand(instance); ok {
				content.Add(sectionTitle(string(lima.ActionConsole)))
				content.Add(commandRow(command))
			}
			if command, passwordFile, ok := lima.DisplayCommand(instance); ok {
				content.Add(sectionTitle(string(lima.ActionDisplay)))
				content.Add(commandRow(command))
				content.Add(captionLabel("The password is in " + passwordFile))
			}
			if command, ok := lima.SSHCommand(instance); ok {
				content.Add(sectionTitle("SSH"))
				content.Add(commandRow(command))
			}
			break
		}
	}
	area := dialog.NewCustom(commandsDialogTitle+" for "+name, "Close", container.NewVScroll(content), w.window)
	showDialog(w.window, area, troubleshootHeight, opener, nil)
}

func setEnabled(button *widget.Button, enabled bool) {
	if enabled {
		button.Enable()
	} else {
		button.Disable()
	}
}
