package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/inventory"
	"lima-desktop/internal/lima"
)

const (
	showCommandLabel = "Show CLI command"
	hideCommandLabel = "Hide CLI command"
)

// lifecycleActions are offered in this order everywhere (FR-052).
var lifecycleActions = []lima.Action{lima.ActionStart, lima.ActionStop, lima.ActionRestart}

// panelActions adds the deletion, offered only in the details panel to avoid
// removing an instance by accident.
var panelActions = append(append([]lima.Action{}, lifecycleActions...), lima.ActionDelete)

// actionHandler receives the action chosen by the user, the instance and the
// control that was used.
type actionHandler func(action lima.Action, name string, opener fyne.Focusable)

// actionControl is one action in the details panel.
type actionControl struct {
	button  *widget.Button
	toggle  *widget.Button
	reason  *widget.Label
	command *fyne.Container
}

// actionsPanel offers the actions on the selected instance, each with the
// equivalent command of the Lima command line (FR-058).
type actionsPanel struct {
	controls map[lima.Action]*actionControl
	instance string
	content  *fyne.Container
	// onResize places the parts again after a command is shown or hidden.
	onResize func()
}

func newActionsPanel(onAction actionHandler) *actionsPanel {
	panel := &actionsPanel{controls: map[lima.Action]*actionControl{}, content: container.NewVBox()}
	for _, action := range panelActions {
		control := &actionControl{
			reason:  wrappedLabel(""),
			command: container.NewStack(),
		}
		control.button = widget.NewButton(string(action), nil)
		control.button.OnTapped = func() { onAction(action, panel.instance, control.button) }
		control.toggle = widget.NewButton(showCommandLabel, func() { panel.toggleCommand(action) })
		control.toggle.Importance = widget.LowImportance
		if action == lima.ActionDelete {
			control.button.Importance = widget.DangerImportance
		}
		panel.controls[action] = control
		panel.content.Add(container.NewHBox(control.button, control.toggle))
		panel.content.Add(control.reason)
		panel.content.Add(control.command)
	}
	panel.content.Hide()
	return panel
}

// show updates the panel for an instance, or hides it if instance is nil.
func (p *actionsPanel) show(instance *lima.Instance, check func(lima.Action) inventory.Availability) {
	if instance == nil {
		p.instance = ""
		p.content.Hide()
		return
	}
	if instance.Name != p.instance {
		p.instance = instance.Name
		for action := range p.controls {
			p.hideCommand(action)
		}
	}
	previous := ""
	for i := len(panelActions) - 1; i >= 0; i-- {
		action := panelActions[i]
		control := p.controls[action]
		availability := check(action)
		setEnabled(control.button, availability.Allowed)
		control.reason.SetText(availability.Reason)
		// A reason shared with the action below is written only there.
		setVisible(control.reason, !availability.Allowed && availability.Reason != previous)
		previous = availability.Reason
		// A command exists only for names that are safe to paste into a shell.
		_, safe := lima.CLICommand(action, instance.Name)
		setVisible(control.toggle, safe)
	}
	p.content.Show()
}

func (p *actionsPanel) toggleCommand(action lima.Action) {
	control := p.controls[action]
	if len(control.command.Objects) > 0 {
		p.hideCommand(action)
	} else if command, ok := lima.CLICommand(action, p.instance); ok {
		control.command.Add(commandRow(command))
		control.toggle.SetText(hideCommandLabel)
	}
	p.content.Refresh()
	if p.onResize != nil {
		p.onResize()
	}
}

func (p *actionsPanel) hideCommand(action lima.Action) {
	control := p.controls[action]
	control.command.RemoveAll()
	control.toggle.SetText(showCommandLabel)
}

// button returns the button of an action.
func (p *actionsPanel) button(action lima.Action) *widget.Button {
	return p.controls[action].button
}

// commandToggle returns the control that reveals the command of an action.
func (p *actionsPanel) commandToggle(action lima.Action) *widget.Button {
	return p.controls[action].toggle
}

func setEnabled(button *widget.Button, enabled bool) {
	if enabled {
		button.Enable()
	} else {
		button.Disable()
	}
}
