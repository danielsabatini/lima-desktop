package inventory

import "slices"

// historyLimit is the number of operations remembered. It lives in memory only:
// the permanent record is the log.
const historyLimit = 50

// History returns the recent operations, newest first. Active operations are
// always included.
func (t *Tracker) History() []Operation {
	t.mu.Lock()
	defer t.mu.Unlock()
	history := slices.Clone(t.history)
	slices.Reverse(history)
	return history
}

// record adds a new operation. The caller holds the lock.
func (t *Tracker) record(operation Operation) {
	t.history = append(t.history, operation)
	t.trim()
}

// revise replaces the remembered version of an operation. The caller holds the
// lock.
func (t *Tracker) revise(operation Operation) {
	index := slices.IndexFunc(t.history, func(o Operation) bool { return o.ID == operation.ID })
	if index >= 0 {
		t.history[index] = operation
	}
	t.trim()
}

// trim removes the oldest finished operations above the limit.
func (t *Tracker) trim() {
	for len(t.history) > historyLimit {
		oldest := slices.IndexFunc(t.history, func(o Operation) bool { return !o.Active() })
		if oldest < 0 {
			return
		}
		t.history = slices.Delete(t.history, oldest, oldest+1)
	}
}
