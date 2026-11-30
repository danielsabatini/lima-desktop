//go:build integration

package lima

import (
	"context"
	"testing"
	"time"
)

func TestIntegrationWatch(t *testing.T) {
	runner, version := integrationRunner(t)
	supported, err := AtLeast("v"+version, WatchMinimumVersion)
	if err != nil {
		t.Fatal(err)
	}
	if !supported {
		t.Skipf("Lima %s has no watch command", version)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := (Client{Runner: runner}).Watch(ctx, func(Event) {}); err != nil {
		t.Errorf("Watch() = %v", err)
	}
}
