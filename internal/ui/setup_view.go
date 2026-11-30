package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/environment"
)

const (
	checkAgainLabel = "Check again"
	checkingLabel   = "Checking…"
	adminNotice     = "Run in a terminal. Requires administrator privileges."
	userNotice      = "Run in a terminal."
)

// setupView guides the user to prepare the environment. It only shows commands:
// the application never runs them (FR-009).
type setupView struct {
	cards      *fyne.Container
	checkAgain *widget.Button
	content    fyne.CanvasObject
}

func newSetupView(onCheckAgain func()) *setupView {
	view := &setupView{
		cards:      container.NewVBox(),
		checkAgain: widget.NewButton(checkAgainLabel, onCheckAgain),
	}
	title := widget.NewLabelWithStyle("Lima is not ready", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	view.content = container.NewBorder(title, view.checkAgain, nil, nil, container.NewVScroll(view.cards))
	return view
}

// show lists one card for each prerequisite with a problem.
func (v *setupView) show(env environment.Environment) {
	v.cards.RemoveAll()
	for _, prerequisite := range env.Prerequisites {
		if prerequisite.Status != environment.Present {
			v.cards.Add(prerequisiteCard(prerequisite))
		}
	}
}

// setChecking disables the button while a discovery is running.
func (v *setupView) setChecking(checking bool) {
	if checking {
		v.checkAgain.SetText(checkingLabel)
		v.checkAgain.Disable()
		return
	}
	v.checkAgain.SetText(checkAgainLabel)
	v.checkAgain.Enable()
}

func prerequisiteCard(prerequisite environment.Prerequisite) fyne.CanvasObject {
	body := container.NewVBox(wrappedLabel(prerequisite.Problem))
	if guidance := prerequisite.Guidance; guidance != nil {
		body.Add(wrappedLabel(guidance.Summary))
		if len(guidance.Commands) > 0 {
			notice := userNotice
			if guidance.RequiresAdmin {
				notice = adminNotice
			}
			body.Add(wrappedLabel(notice))
		}
		for _, command := range guidance.Commands {
			body.Add(commandRow(command))
		}
		body.Add(documentationLink("Official documentation", guidance.DocumentationURL))
	}
	return widget.NewCard(prerequisite.Name, "", body)
}

// commandRow shows a command with a button to copy it.
func commandRow(command string) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(command, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	label.Selectable = true
	label.Wrapping = fyne.TextWrapBreak
	button := NewCopyButton(func() string { return command })
	return container.NewBorder(nil, nil, nil, container.NewCenter(button), label)
}

// pathRow shows a file path on one line, scrolling if needed, with a button to
// copy it.
func pathRow(path string) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(path, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	label.Selectable = true
	button := NewCopyButton(func() string { return path })
	return container.NewBorder(nil, nil, nil, container.NewCenter(button), container.NewHScroll(label))
}

// documentationLink returns a link to a fixed official page. An address that
// cannot be parsed is shown as text.
func documentationLink(text, address string) fyne.CanvasObject {
	link, err := url.Parse(address)
	if err != nil {
		return wrappedLabel(address)
	}
	return widget.NewHyperlink(text, link)
}

func wrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}
