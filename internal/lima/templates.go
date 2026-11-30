package lima

import (
	"bytes"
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
)

// Templates returns the names of the templates of Lima that this computer can
// run. A template that requires a virtualization driver which Lima does not
// report as available is left out, as are internal and experimental templates and
// those Lima cannot load.
func (c Client) Templates(ctx context.Context) ([]string, error) {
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
func (c Client) runnable(ctx context.Context, names, drivers []string) ([]string, error) {
	used := make([]string, len(names))
	failures := make([]error, len(names))
	var group sync.WaitGroup
	slots := make(chan struct{}, templateQueries)
	for i, name := range names {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			used[i], failures[i] = c.templateDriver(ctx, name)
		})
	}
	group.Wait()

	var runnable []string
	for i, name := range names {
		// Without a required driver, Lima chooses one of the available.
		if failures[i] == nil && (used[i] == "" || slices.Contains(drivers, used[i])) {
			runnable = append(runnable, name)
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

// templateDriver returns the virtualization driver a template requires, or "" if
// it leaves the choice to Lima. Nothing is created or downloaded.
func (c Client) templateDriver(ctx context.Context, name string) (string, error) {
	output, err := c.query(ctx, listTemplates, maxTemplateBytes,
		"template", "copy", "--fill", "template:"+name, "-")
	if err != nil {
		return "", err
	}
	driver, readable := "", false
	// Only a key at the start of a line is of the template itself: what scripts
	// contain is indented.
	for line := range bytes.Lines(output) {
		// Every template declares its images; without them this is not one.
		readable = readable || bytes.HasPrefix(line, []byte("images:"))
		if value, found := bytes.CutPrefix(line, []byte("vmType:")); found {
			if fields := strings.Fields(string(value)); len(fields) > 0 {
				driver = strings.Trim(fields[0], `"'`)
			}
		}
	}
	if !readable {
		return "", unreadableOutput(listTemplates, errors.New("images are missing"))
	}
	return driver, nil
}
