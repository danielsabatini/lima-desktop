package inventory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"lima-desktop/internal/lima"
)

func TestRefresh(t *testing.T) {
	store, _ := newTestStore()
	failure := errors.New("boom")
	var err error
	list := func(context.Context) ([]lima.Instance, error) {
		if err != nil {
			return nil, err
		}
		return instances("a"), nil
	}

	if !Refresh(context.Background(), store, list) {
		t.Fatal("Refresh() = false")
	}
	if snapshot := store.Snapshot(); !snapshot.Loaded || len(snapshot.Instances) != 1 {
		t.Errorf("Snapshot() = %+v", snapshot)
	}

	err = failure
	Refresh(context.Background(), store, list)
	if snapshot := store.Snapshot(); !errors.Is(snapshot.Err, failure) || len(snapshot.Instances) != 1 {
		t.Errorf("Snapshot() = %+v", snapshot)
	}
}

func TestRefreshConcurrently(t *testing.T) {
	store := NewStore(nil)
	list := func(context.Context) ([]lima.Instance, error) { return instances("a"), nil }

	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			Refresh(context.Background(), store, list)
			store.Snapshot()
		})
	}
	group.Wait()

	if snapshot := store.Snapshot(); !snapshot.Loaded || snapshot.Outdated {
		t.Errorf("Snapshot() = %+v", snapshot)
	}
}
