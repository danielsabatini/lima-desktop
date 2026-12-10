// Command fakeapp stands in for the Lima Desktop binary in the tests of the
// packaging scripts: it answers --version like cmd/lima-desktop and nothing else.
package main

import (
	"fmt"
	"os"
	"runtime"
)

var version = "0.1.0"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("Lima Desktop %s\nCommit: abc1234\nBuilt: 2026-12-10T18:00:00Z\nPlatform: %s/%s\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}
	os.Exit(1)
}
