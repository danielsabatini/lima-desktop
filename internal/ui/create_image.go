package ui

import (
	"context"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lima-desktop/internal/lima"
)

const (
	inspectTimeout     = 5 * time.Second
	imageUnreadable    = "The file cannot be read."
	imageRequired      = "Choose the installation image to create the instance."
	windowsDownloadURL = "https://www.microsoft.com/en-us/software-download/windows11"
)

type installationImage struct {
	section                  *fyne.Container
	path                     *confirmEntry
	title, expected, problem *widget.Label
	language                 *widget.Label
	download                 *fyne.Container
	template                 lima.Template

	cancel    context.CancelFunc
	checking  bool
	setting   bool
	choosing  bool
	validPath string
	size      int64
}

type imageInspection struct {
	size    int64
	problem string
}

func (d *createDialog) initImage() {
	image := &d.image
	image.path = newConfirmEntry(d.close)
	image.path.OnChanged = d.imagePathChanged
	choose := newKeyButton("Choose…", theme.FolderOpenIcon(), d.chooseImage, d.close)
	image.title = captionLabel("")
	image.expected = captionLabel("")
	image.expected.Wrapping = fyne.TextWrapWord
	image.problem = problemLabel(widget.DangerImportance)
	image.language = captionLabel("")
	image.language.Wrapping = fyne.TextWrapWord
	link, _ := url.Parse(windowsDownloadURL)
	image.download = container.NewHBox(widget.NewHyperlink("Download Windows 11", link))
	image.section = container.NewVBox(
		titled(image.title, container.NewBorder(nil, nil, nil, choose, image.path)),
		image.problem, image.expected, image.language, image.download,
	)
	image.section.Hide()
}

func (image *installationImage) stopInspection() {
	if image.cancel != nil {
		image.cancel()
		image.cancel = nil
	}
	image.checking = false
}

func (d *createDialog) selectImageTemplate(name string) {
	image := &d.image
	image.stopInspection()
	image.validPath, image.size = "", 0
	image.template = lima.Template{}
	image.setting = true
	image.path.SetText("")
	image.setting = false
	index := slices.IndexFunc(d.window.templates, func(template lima.Template) bool {
		return template.Name == name
	})
	if index >= 0 {
		image.template = d.window.templates[index]
	}
	setVisible(image.section, image.template.LocalImage)
	if !image.template.LocalImage {
		d.update()
		return
	}

	location := strings.TrimPrefix(image.template.Image, "file://")
	image.title.SetText("Installation image (" + image.template.Arch + ")")
	image.expected.SetText("The template expects " + filepath.Base(location) + " in " + filepath.Dir(location) + ".")
	windows := image.template.OS == "Windows"
	setVisible(image.language, windows)
	setVisible(image.download, windows)
	image.path.SetPlaceHolder("Choose the installation image")
	if windows {
		image.path.SetPlaceHolder("Choose the ISO file")
		image.language.SetText("Use the English (United States) ISO for " + image.template.Arch +
			"; other languages stop the installation.")
	}

	setProblem(image.problem, imageRequired)
	path, problem := lima.ImagePathProblem(location, d.window.services.Home)
	if problem != "" {
		d.update()
		return
	}
	d.checkImage(path, func(result imageInspection) {
		if result.problem == "" {
			image.setting = true
			image.path.SetText(path)
			image.setting = false
			d.applyImageInspection(path, result)
			return
		}
		message := imageRequired
		if result.problem == imageUnreadable {
			message = result.problem
		}
		setProblem(image.problem, message)
		d.update()
	})
}

func (d *createDialog) imagePathChanged(text string) {
	image := &d.image
	if image.setting || !image.template.LocalImage {
		return
	}
	image.stopInspection()
	image.validPath, image.size = "", 0
	path, problem := lima.ImagePathProblem(text, d.window.services.Home)
	setProblem(image.problem, problem)
	if problem != "" {
		d.update()
		return
	}
	d.checkImage(path, func(result imageInspection) {
		d.applyImageInspection(path, result)
	})
}

func (d *createDialog) applyImageInspection(path string, result imageInspection) {
	image := &d.image
	image.validPath, image.size = "", 0
	if result.problem == "" {
		image.validPath, image.size = path, result.size
	}
	setProblem(image.problem, result.problem)
	d.update()
}

func (d *createDialog) checkImage(path string, apply func(imageInspection)) {
	w, image := d.window, &d.image
	image.stopInspection()
	ctx, cancel := context.WithCancel(w.ctx)
	image.cancel, image.checking = cancel, true
	setProblem(image.problem, "")
	d.update()

	slots, inspect := w.imageReads, w.services.InspectFile
	w.run(func(context.Context) func() {
		deadline, stop := context.WithTimeout(ctx, inspectTimeout)
		defer stop()
		result := readInstallationImage(deadline, slots, inspect, path)
		return func() {
			if w.creating == d && ctx.Err() == nil {
				image.stopInspection()
				apply(result)
			}
		}
	})
}

func readInstallationImage(
	ctx context.Context, slots chan struct{}, inspect func(string) (int64, string), path string,
) imageInspection {
	failed := imageInspection{problem: imageUnreadable}
	if inspect == nil {
		return failed
	}
	result, ok := readImageResource(ctx, slots, func() imageInspection {
		size, problem := inspect(path)
		return imageInspection{size, problem}
	})
	if !ok {
		return failed
	}
	return result
}

// readImageResource limits the wait without accumulating blocked filesystem
// calls: the slot is held until the underlying read actually finishes.
func readImageResource[T any](ctx context.Context, slots chan struct{}, read func() T) (T, bool) {
	var zero T
	select {
	case <-ctx.Done():
		return zero, false
	case slots <- struct{}{}:
	}
	if ctx.Err() != nil {
		<-slots
		return zero, false
	}
	done := make(chan T, 1)
	go func() {
		defer func() { <-slots }()
		done <- read()
	}()
	select {
	case <-ctx.Done():
		return zero, false
	case result := <-done:
		return result, ctx.Err() == nil
	}
}

func (d *createDialog) chooseImage() {
	w, image := d.window, &d.image
	if image.choosing {
		return
	}
	image.choosing = true
	template := image.template
	home := w.services.Home
	path, _ := lima.ImagePathProblem(strings.TrimPrefix(template.Image, "file://"), home)
	slots := w.imageReads
	w.run(func(ctx context.Context) func() {
		deadline, stop := context.WithTimeout(ctx, inspectTimeout)
		defer stop()
		location, _ := readImageResource(deadline, slots, func() fyne.ListableURI {
			if path != "" {
				if initial, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(path))); err == nil {
					return initial
				}
			}
			initial, _ := storage.ListerForURI(storage.NewFileURI(home))
			return initial
		})
		return func() {
			image.choosing = false
			if w.creating == d && image.template == template {
				d.openImagePicker(location)
			}
		}
	})
}

func (d *createDialog) openImagePicker(location fyne.ListableURI) {
	picker := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			if d.window.creating == d {
				setProblem(d.image.problem, imageUnreadable)
				d.update()
			}
			return
		}
		if reader != nil {
			path := reader.URI().Path()
			_ = reader.Close()
			if d.window.creating == d {
				d.image.path.SetText(path)
			}
		}
	}, d.window.window)
	if location != nil {
		picker.SetLocation(location)
	}
	picker.Show()
}
