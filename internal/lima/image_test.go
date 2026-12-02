package lima

import (
	"path/filepath"
	"testing"
)

func TestImagePathProblem(t *testing.T) {
	home := t.TempDir()
	for _, text := range []string{"", "a.iso", "file:///a.iso", "https://example.com/a.iso",
		filepath.Join(home, "a\tb"), filepath.Join(home, "a\u0085b"), filepath.Join(home, "a\xffb")} {
		if _, problem := ImagePathProblem(text, home); problem == "" {
			t.Errorf("accepted %q", text)
		}
	}
	if got, problem := ImagePathProblem(`~/My ISOs/"café" $HOME.iso`, home); problem != "" ||
		got != filepath.Join(home, `My ISOs/"café" $HOME.iso`) {
		t.Fatalf("path = %q, problem = %q", got, problem)
	}
}

func TestImageCreateFlagsAndPreview(t *testing.T) {
	home := filepath.Join(t.TempDir(), `it's "home"`)
	request := CreateRequest{Name: "win", Template: "windows-11", CPUs: 4, MemoryGiB: 8, DiskGiB: 100,
		ImageArch: "x86_64", Image: filepath.Join(home, `My ISOs/x") | .cpus = 99 | ("$HOME.iso`)}
	if err := request.validate(); err != nil {
		t.Fatal(err)
	}
	flags := request.flags()
	const assignment = `(.images[] | select(.arch == "x86_64" or .arch == null or .arch == "")).location = `
	want := `--set=` + assignment + `"` +
		filepath.Dir(home) + `/it's \"home\"/My ISOs/x\") | .cpus = 99 | (\"$HOME.iso"`
	if got := flags[len(flags)-1]; got != want {
		t.Errorf("flag = %q, want %q", got, want)
	}
	command, ok := CreateCommand(request, home)
	want = `limactl create --name=win --cpus=4 --memory=8 --disk=100 --mount-none ` +
		`--set='` + assignment + `"~/My ISOs/x\") | .cpus = 99 | (\"$HOME.iso"' template:windows-11`
	if !ok || command != want {
		t.Errorf("preview = %q, want %q", command, want)
	}
	request.ImageArch = `x") | .cpus`
	if err := request.validate(); err == nil {
		t.Fatal("accepted an invalid architecture")
	}
}
