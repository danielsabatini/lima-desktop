//go:build integration

package lima

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// brokenTemplatesVersion is the release whose archive lacks the files that its
// templates refer to (research.md R5 of the instance creation feature).
const brokenTemplatesVersion = "2.0.0"

// sharingTemplate writes a local template that shares a writable folder, so that
// the tests see the application remove it. Nothing is downloaded.
func sharingTemplate(t *testing.T, image string) string {
	t.Helper()
	return sharingTemplateFor(t, image, "")
}

// sharingTemplateFor is sharingTemplate for a driver, or for the default one of
// the computer when vmType is empty.
func sharingTemplateFor(t *testing.T, image, vmType string) string {
	t.Helper()
	dir := t.TempDir()
	driver := ""
	if vmType != "" {
		driver = "vmType: " + vmType + "\n"
	}
	content := fmt.Sprintf(driver+`cpus: 1
memory: 512MiB
disk: 1GiB
images:
- location: "%s"
mounts:
- location: %q
  writable: true
containerd:
  system: false
  user: false
`, image, dir)
	path := filepath.Join(dir, "template.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func emptyImage(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image.raw")
	if err := os.WriteFile(path, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// mounts returns the folders of an instance and whether each may be written.
func mounts(t *testing.T, runner ExecRunner, name string) map[string]bool {
	t.Helper()
	for _, instance := range listInstances(t, runner) {
		if instance["name"] != name {
			continue
		}
		config, ok := instance["config"].(map[string]any)
		if !ok {
			t.Fatal("list has no configuration")
		}
		found := map[string]bool{}
		list, _ := config["mounts"].([]any)
		for _, item := range list {
			mount, _ := item.(map[string]any)
			location, _ := mount["location"].(string)
			writable, _ := mount["writable"].(bool)
			found[location] = writable
		}
		return found
	}
	t.Fatalf("no instance %q", name)
	return nil
}

// TestIntegrationCreate checks that the instance has the chosen resources and
// only the chosen sharing (SC-002, SC-003).
func TestIntegrationCreate(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	template := sharingTemplate(t, emptyImage(t))
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	for name, share := range map[string]string{"private": "", "shared": home} {
		request := CreateRequest{
			Name: name, Template: "default", CPUs: 2, MemoryGiB: 1, DiskGiB: 6, ShareHome: share,
		}
		if diagnostic, err := client.create(context.Background(), request, template, nil); err != nil {
			t.Fatalf("create(%s) = %v %+v", name, err, diagnostic)
		}
	}

	instances, err := client.List(context.Background())
	if err != nil || len(instances) != 2 {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	for _, instance := range instances {
		r := instance.Resources
		if instance.State != StateStopped || r.CPUs == nil || *r.CPUs != 2 ||
			r.Memory == nil || *r.Memory != 1<<30 || r.Disk == nil || *r.Disk != 6<<30 {
			t.Errorf("instance = %+v", instance)
		}
	}
	if got := mounts(t, runner, "private"); len(got) != 0 {
		t.Errorf("private mounts = %v, want none", got)
	}
	// The application reads the same folders from the listing.
	for _, instance := range instances {
		if !instance.MountsKnown || (len(instance.Mounts) == 0) != (instance.Name == "private") {
			t.Errorf("%s mounts = %t %+v", instance.Name, instance.MountsKnown, instance.Mounts)
		}
	}
	got := mounts(t, runner, "shared")
	if writable, ok := got[home]; len(got) != 1 || !ok || writable {
		t.Errorf("shared mounts = %v, want only the home folder, read only", got)
	}
}

// TestIntegrationCreateFailures checks the refusals the application relies on.
func TestIntegrationCreateFailures(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	ctx := context.Background()
	request := CreateRequest{Name: "failed", Template: "default", CPUs: 1, MemoryGiB: 1, DiskGiB: 5}
	missing := sharingTemplate(t, filepath.Join(t.TempDir(), "missing.raw"))

	var structured *Error
	if _, err := client.create(ctx, request, missing, nil); !errors.As(err, &structured) {
		t.Fatalf("create() = %v, want a failure", err)
	}
	// What a failed download leaves behind can be deleted normally.
	instances, err := client.List(ctx)
	if err != nil || len(instances) != 1 || instances[0].State != StateStopped {
		t.Fatalf("List() = (%+v, %v)", instances, err)
	}
	if _, err := client.create(ctx, request, sharingTemplate(t, emptyImage(t)), nil); !errors.As(err, &structured) ||
		!strings.Contains(structured.Cause, "already exists") {
		t.Errorf("create() over an instance = %v", err)
	}
	if _, err := client.Do(ctx, ActionDelete, request.Name, nil); err != nil {
		t.Errorf("delete: %v", err)
	}
}

// TestIntegrationTemplates checks the list of templates and, on releases that can
// load them, creates an instance from one that downloads nothing new.
func TestIntegrationTemplates(t *testing.T) {
	runner, version := integrationRunner(t)

	templates, err := Client{Runner: runner}.Templates(context.Background())

	if version == brokenTemplatesVersion {
		var structured *Error
		if !errors.As(err, &structured) || structured.SuggestedAction != "Update Lima to 2.0.1 or later" {
			t.Errorf("Templates() = (%v, %v)", templates, err)
		}
		return
	}
	names := templateNames(templates)
	if err != nil || !slices.Contains(names, "default") || !slices.Contains(names, "alpine") {
		t.Fatalf("Templates() = (%v, %v)", templates, err)
	}
	// macOS guests need a driver that only macOS has, so a Linux computer is not
	// offered the template. A Mac is, because Lima can run it there. Most Linux
	// templates leave the driver to Lima.
	if offered := slices.Contains(names, "macos"); offered != (runtime.GOOS == "darwin") {
		t.Errorf("template macos offered = %t on %s", offered, runtime.GOOS)
	}
	if !slices.Contains(names, "ubuntu") || len(templates) < 40 {
		t.Errorf("templates = %v", templates)
	}
	t.Logf("%d templates", len(templates))
}

func TestIntegrationCreateWithLocalImage(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	dir := t.TempDir()
	image := filepath.Join(dir, `My "ISOs", x\new 'image'.raw`)
	contents := make([]byte, 1<<20)
	if err := os.WriteFile(image, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	template := filepath.Join(dir, "template.yaml")
	// The test is about choosing the image of an architecture, and any works. The
	// architecture of the computer is used because Lima needs a guest agent for
	// the architecture of the instance, and its macOS archive only brings its own.
	arch, otherArch := "x86_64", "aarch64"
	if runtime.GOARCH == "arm64" {
		arch, otherArch = otherArch, arch
	}
	const fixture = `arch: %[1]s
images:
- location: %[2]q
- arch: %[1]s
  location: %[3]q
- arch: %[4]s
  location: %[5]q
containerd:
  system: false
  user: false
`
	otherImage := filepath.Join(dir, "missing-other-arch.raw")
	config := fmt.Sprintf(fixture, arch, filepath.Join(dir, "missing.raw"), filepath.Join(dir, "fallback.raw"), otherArch, otherImage)
	if err := os.WriteFile(template, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	request := CreateRequest{Name: "local-image", Template: "default", CPUs: 1, MemoryGiB: 1, DiskGiB: 5,
		Image: image, ImageArch: arch}
	ctx := context.Background()
	if diagnostic, err := client.create(ctx, request, template, nil); err != nil {
		t.Fatalf("create: %v (%+v)", err, diagnostic)
	}
	instances, err := client.List(ctx)
	if err != nil || len(instances) != 1 || instances[0].Name != request.Name || instances[0].State != StateStopped {
		t.Fatalf("instances: %+v (%v)", instances, err)
	}
	createdTemplate := filepath.Join(os.Getenv("LIMA_HOME"), request.Name, "lima.yaml")
	result := mustRun(t, runner, "template", "yq", createdTemplate, `[.images[].location] | to_json(0)`)
	var locations []string
	if err := json.Unmarshal(result.Stdout, &locations); err != nil || !slices.Equal(locations, []string{image, image, otherImage}) {
		t.Fatalf("image locations = %q (%v)", result.Stdout, err)
	}
	//nolint:gosec // G304: The test reads its own fixture to check the original was not modified.
	original, err := os.ReadFile(image)
	if err != nil || !bytes.Equal(original, contents) {
		t.Fatalf("original image changed: %v", err)
	}

	request.Name, request.Image, request.ImageArch = "missing-image", "", ""
	if _, err := client.create(ctx, request, template, nil); err == nil ||
		!strings.Contains(err.Error(), "no such file or directory") {
		t.Fatalf("create without the override: %v", err)
	}
}

// TestIntegrationCreateProgress checks that a download is reported as a step
// while it happens, and the use of the cache afterwards (SC-008).
func TestIntegrationCreateProgress(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	// An empty cache, so that the user's is neither used nor changed.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	image := make([]byte, 1<<20)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "image.raw", time.Time{}, bytes.NewReader(image))
	}))
	defer server.Close()
	// Only a file with a digest is taken from the cache without asking again.
	template := sharingTemplate(t, fmt.Sprintf("%s/image.raw\"\n  digest: \"sha256:%x",
		server.URL, sha256.Sum256(image)))

	for attempt, want := range []string{
		"Downloading the system image: not in the cache yet",
		"Using the system image already downloaded",
	} {
		var texts []string
		request := CreateRequest{
			Name: fmt.Sprintf("progress-%d", attempt), Template: "default", CPUs: 1, MemoryGiB: 1, DiskGiB: 5,
		}
		diagnostic, err := client.create(context.Background(), request, template,
			func(step Step) { texts = append(texts, step.Text) })
		if err != nil {
			t.Fatalf("create() = %v %+v", err, diagnostic)
		}
		if !slices.Contains(texts, want) {
			t.Errorf("steps = %q, want %q", texts, want)
		}
	}
}

// TestIntegrationProtection checks that a protected instance is only deleted
// after the protection is removed (SC-009).
func TestIntegrationProtection(t *testing.T) {
	runner, _ := integrationRunner(t)
	client := Client{Runner: runner}
	ctx := context.Background()
	createInstance(t, runner, "guarded")
	protected := func() bool {
		t.Helper()
		instances, err := client.List(ctx)
		if err != nil || len(instances) != 1 {
			t.Fatalf("List() = (%+v, %v)", instances, err)
		}
		return instances[0].Protected
	}
	do := func(action Action) error {
		_, err := client.Do(ctx, action, "guarded", nil)
		return err
	}

	if err := do(ActionProtect); err != nil || !protected() {
		t.Fatalf("protect: %v", err)
	}
	var structured *Error
	if err := do(ActionDelete); !errors.As(err, &structured) ||
		structured.SuggestedAction != "Unprotect the instance before trying again" {
		t.Errorf("delete of a protected instance: %v", err)
	}
	if err := do(ActionUnprotect); err != nil || protected() {
		t.Fatalf("unprotect: %v", err)
	}
	if err := do(ActionDelete); err != nil {
		t.Errorf("delete: %v", err)
	}
}
