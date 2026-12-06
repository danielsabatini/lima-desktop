//go:build integration

package lima

import (
	"context"
	"errors"
	"testing"
)

func TestIntegrationGuestMetricsDoesNotStartStoppedInstance(t *testing.T) {
	runner, _ := integrationRunner(t)
	const name = "metrics-stopped"
	createInstance(t, runner, name)
	client := Client{Runner: runner}

	if _, err := client.GuestMetrics(context.Background(), name); err == nil {
		t.Fatal("GuestMetrics() on stopped instance succeeded, want error")
	}
	after := listInstances(t, runner)
	if len(after) != 1 || after[0]["status"] != "Stopped" {
		t.Fatalf("instance state after GuestMetrics = %+v, want Stopped", after)
	}

	if _, err := client.GuestMetrics(context.Background(), "--start"); !errors.Is(err, ErrInvalidName) {
		t.Errorf("GuestMetrics() invalid name error = %v, want ErrInvalidName", err)
	}
}
