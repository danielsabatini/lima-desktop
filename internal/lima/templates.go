package lima

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
)

const (
	// templateQueries is how many templates are read at the same time.
	templateQueries = 8
	// maxTemplateBytes limits a resolved template.
	maxTemplateBytes = 1 << 20
	listTemplates    = "list templates"
	templateQuery    = `{"vmType": .vmType, "os": .os, "arch": .arch, "images": [.images[] | {"location": .location, "arch": .arch}]} | to_json(0)`
)

// Template describes an official template and its first image for the target architecture.
type Template struct {
	Name, Driver, OS, Arch, Image string
	LocalImage                    bool
}

// Templates returns the templates of Lima that this computer can
// run. A template that requires a virtualization driver which Lima does not
// report as available is left out, as are internal and experimental templates and
// those Lima cannot load.
func (c Client) Templates(ctx context.Context) ([]Template, error) {
	output, err := c.query(ctx, listTemplates, maxInfoBytes, "info")
	if err != nil {
		return nil, err
	}
	var info struct {
		VMTypes   []string `json:"vmTypes"`
		Templates []struct {
			Name string `json:"name"`
		} `json:"templates"`
	}
	if err := json.Unmarshal(output, &info); err != nil {
		return nil, unreadableOutput(listTemplates, err)
	}

	var names []string
	for _, template := range info.Templates {
		if templatePattern.MatchString(template.Name) && !strings.Contains(template.Name, "experimental/") {
			names = append(names, template.Name)
		}
	}
	slices.Sort(names)
	return c.runnable(ctx, names, info.VMTypes)
}

// runnable keeps the templates that use one of the drivers. If none remains, the
// error explains the first failure.
func (c Client) runnable(ctx context.Context, names, drivers []string) ([]Template, error) {
	resolved := make([]Template, len(names))
	failures := make([]error, len(names))
	var group sync.WaitGroup
	slots := make(chan struct{}, templateQueries)
	for i, name := range names {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			resolved[i], failures[i] = c.resolveTemplate(ctx, name)
		})
	}
	group.Wait()

	var runnable []Template
	for i, template := range resolved {
		// Without a required driver, Lima chooses one of the available.
		if failures[i] == nil && (template.Driver == "" || slices.Contains(drivers, template.Driver)) {
			runnable = append(runnable, template)
		}
	}
	if len(runnable) > 0 {
		return runnable, nil
	}

	failure := &Error{
		Context: listTemplates, Cause: "no template can run on this computer",
		Retryable: true, SuggestedAction: "Try again",
	}
	if i := slices.IndexFunc(failures, func(err error) bool { return err != nil }); i >= 0 {
		var structured *Error
		if errors.As(failures[i], &structured) {
			failure.Cause, failure.Err = structured.Cause, failures[i]
			failure.SuggestedAction = templateSuggestion(structured.Cause, failure.SuggestedAction)
		}
	}
	return nil, failure
}

// resolveTemplate asks Lima for the template's effective architecture and images.
// Nothing is created or downloaded.
func (c Client) resolveTemplate(ctx context.Context, name string) (Template, error) {
	output, err := c.query(ctx, listTemplates, maxTemplateBytes,
		"template", "yq", "template:"+name, templateQuery)
	if err != nil {
		return Template{}, err
	}
	var metadata struct {
		Driver string                            `json:"vmType"`
		OS     string                            `json:"os"`
		Arch   string                            `json:"arch"`
		Images []struct{ Arch, Location string } `json:"images"`
	}
	if err := json.Unmarshal(output, &metadata); err != nil {
		return Template{}, unreadableOutput(listTemplates, err)
	}
	if len(metadata.Images) == 0 || !imageArchPattern.MatchString(metadata.Arch) {
		return Template{}, unreadableOutput(listTemplates, errors.New("template images or architecture are missing or invalid"))
	}
	template := Template{Name: name, Driver: metadata.Driver, OS: metadata.OS, Arch: metadata.Arch}
	for _, image := range metadata.Images {
		if image.Arch == metadata.Arch {
			template.Image = image.Location
			template.LocalImage = IsLocalLocation(image.Location)
			break
		}
	}
	return template, nil
}
