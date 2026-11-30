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
	commandsLabel = "CLI commands"
	allActions    = "All actions"
)

// lifecycleActions are offered in this order everywhere (FR-052).
var lifecycleActions = []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart}

// panelActions adds the deletion, offered only in the details panel to avoid
// removing an instance by accident.
var panelActions = append(append([]lima.Action{}, lifecycleActions...), lima.ActionDelete)

// actionHandler receives the action chosen by the user, the instance and the
// control that was used.
type actionHandler func(action lima.Action, name string, opener fyne.Focusable)

// actionsPanel offers the actions on the selected instance in one row, with the
// reasons of those that are unavailable.
type actionsPanel struct {
	buttons  map[lima.Action]*widget.Button
	reasons  *widget.Label
	instance string
	content  *fyne.Container
	// commands shows the equivalent commands of the Lima command line (FR-058).
	commands *widget.Button
}

func newActionsPanel(onAction actionHandler, onCommands func(name string, opener fyne.Focusable)) *actionsPanel {
	panel := &actionsPanel{buttons: map[lima.Action]*widget.Button{}, reasons: captionLabel("")}
	panel.reasons.Wrapping = fyne.TextWrapWord
	row := container.NewHBox()
	for _, action := range panelActions {
		button := widget.NewButtonWithIcon(string(action), actionIcon(action), nil)
		button.OnTapped = func() { onAction(action, panel.instance, button) }
		if action == lima.ActionDelete {
			button.Importance = widget.DangerImportance
			// Away from the other actions, to avoid removing by accident.
			row.Add(layout.NewSpacer())
		}
		panel.buttons[action] = button
		row.Add(button)
	}
	panel.commands = widget.NewButtonWithIcon(commandsLabel, theme.ComputerIcon(), nil)
	panel.commands.OnTapped = func() { onCommands(panel.instance, panel.commands) }
	panel.content = container.New(layout.NewCustomPaddedVBoxLayout(0), row, panel.reasons)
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
	for _, action := range panelActions {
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
		if len(blocked[reason]) == len(panelActions) {
			names = allActions
		}
		lines = append(lines, names+": "+reason)
	}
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
	for _, action := range panelActions {
		if command, ok := lima.CLICommand(action, name); ok {
			content.Add(sectionTitle(string(action)))
			content.Add(commandRow(command))
		}
	}
	area := dialog.NewCustom(commandsLabel+" for "+name, "Close", container.NewVScroll(content), w.window)
	showDialog(w.window, area, troubleshootHeight, opener, nil)
}

func setEnabled(button *widget.Button, enabled bool) {
	if enabled {
		button.Enable()
	} else {
		button.Disable()
	}
}
