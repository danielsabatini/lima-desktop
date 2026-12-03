package inventory

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"lima-desktop/internal/environment"
	"lima-desktop/internal/lima"
)

const (
	// confirmationWindow is how long the expected state is awaited after limactl
	// succeeds, and confirmationPause is the wait between two listings.
	confirmationWindow = 10 * time.Second
	confirmationPause  = time.Second
	// Above these durations the interface warns that an operation is slow. The
	// operation is never failed because of time.
	slowStartThreshold = 3 * time.Minute
	slowStopThreshold  = time.Minute
	// A creation downloads the system image of a template used for the first time.
	slowCreateThreshold = 10 * time.Minute
	// OutcomeUnconfirmed is an operation that ended without the expected state.
	OutcomeUnconfirmed Outcome = "Unconfirmed"
)

// ErrOperationInProgress reports a second operation on the same instance.
var ErrOperationInProgress = errors.New("another operation is in progress for this instance")

// State is the phase of an operation. It belongs to the application and is never
// the state of the instance, which only Lima reports.
type State string

// Possible values of State.
const (
	StateRequested   State = "Requested"
	StateRunning     State = "Running"
	StateConfirming  State = "Confirming"
	StateSucceeded   State = "Succeeded"
	StateFailed      State = "Failed"
	StateUnconfirmed State = "Unconfirmed"
	StateDiscarded   State = "Discarded"
	// StateInterrupted is a start ended by a stop requested by the user.
	StateInterrupted State = "Interrupted"
	// StateForced is a shutdown completed forcibly after the guest did not exit.
	StateForced State = "Forced"
)

// OperationResult is how an operation ended.
type OperationResult struct {
	Outcome Outcome
	// Context, Cause, Retryable and SuggestedAction describe a failure.
	Context         string
	Cause           string
	Retryable       bool
	SuggestedAction string
	// Message summarizes the result.
	Message    string
	Diagnostic lima.Diagnostic
}

// TargetType is the kind of resource an operation acts on.
type TargetType string

// Possible values of TargetType. An empty one means an instance.
const (
	TargetInstance TargetType = "Instance"
	TargetDisk     TargetType = "Disk"
	TargetNetwork  TargetType = "Network"
)

// Operation is an action requested by the user on an instance, a disk or a
// network.
type Operation struct {
	// ID tells the operations of a session apart.
	ID     uint64
	Action lima.Action
	// Target says what InstanceName names. Instances, disks and networks have
	// separate names: they may be called the same.
	Target TargetType
	// InstanceName is the name of the instance, or of the disk or network that
	// Target says.
	InstanceName string
	// TargetName holds the new name of an ActionRename operation, or the name
	// of the copy of an ActionClone one.
	TargetName string
	// Snapshot is the name of the snapshot of a snapshot operation.
	Snapshot string
	// Attaching are the disks that the operation attaches.
	Attaching []string
	// AttachingNetworks are the networks that the operation connects.
	AttachingNetworks []string
	// Copying reserves the source and destination disks until the clone ends.
	Copying   []string
	StartedAt time.Time
	// FinishedAt is zero while the operation is active.
	FinishedAt time.Time
	State      State
	// Result is nil while the operation is active.
	Result *OperationResult
	// Steps are the phases reported while the action ran, oldest first.
	Steps []Step
	// Recognized reports an operation started outside this window.
	Recognized bool
	// Interrupted is set on an active start when the user asks to stop.
	Interrupted bool
}

// Type is the kind of resource the operation acts on.
func (o Operation) Type() TargetType {
	return targetType(o.Target)
}

// targetType reads an empty target as an instance.
func targetType(target TargetType) TargetType {
	if target == "" {
		return TargetInstance
	}
	return target
}

func (o Operation) onInstance() bool {
	return o.Type() == TargetInstance
}

// Active reports an operation that has not ended.
func (o Operation) Active() bool {
	return o.State == StateRequested || o.State == StateRunning || o.State == StateConfirming
}

// Elapsed is the duration of the operation, up to now if it is active.
func (o Operation) Elapsed(now time.Time) time.Duration {
	if !o.FinishedAt.IsZero() {
		now = o.FinishedAt
	}
	return now.Sub(o.StartedAt)
}

// SlowThreshold is the duration expected for the action.
func (o Operation) SlowThreshold() time.Duration {
	// Disks and networks are changed in moments.
	if !o.onInstance() {
		return slowStopThreshold
	}
	switch o.Action {
	case lima.ActionStop, lima.ActionDelete, lima.ActionProtect, lima.ActionUnprotect,
		lima.ActionEdit, lima.ActionRename, lima.ActionShell, lima.ActionConsole, lima.ActionDisplay:
		return slowStopThreshold
	case lima.ActionCreate:
		return slowCreateThreshold
	default:
		return slowStartThreshold
	}
}

// Slow reports an active operation that takes longer than expected.
func (o Operation) Slow(now time.Time) bool {
	return o.Active() && o.Elapsed(now) > o.SlowThreshold()
}

// RunFunc performs an action, normally lima.Client.Do. For a creation it runs
// lima.Client.Create with the data chosen by the user.
type RunFunc func(
	ctx context.Context, action lima.Action, name string, progress lima.ProgressFunc,
) (lima.Diagnostic, error)

// TerminalLaunched confirms the local launch, not a connection to the guest.
const TerminalLaunched = "Terminal launched"

// ViewerLaunched confirms the launch of the viewer of the display, not a
// connection to the guest.
const ViewerLaunched = "Viewer launched"

// Request describes an operation to perform.
type Request struct {
	Env        environment.Environment
	Action     lima.Action
	Name       string
	TargetName string
	// Target is what Name names; an instance if empty.
	Target TargetType
	List   ListFunc
	Run    RunFunc
	// Snapshot and Snapshots are required by the snapshot actions: the name, and
	// how to list those of the instance.
	Snapshot  string
	Snapshots SnapshotListFunc
	// Disks lists the disks of Lima. It is required by the operations on a
	// disk, and by RequireDisks.
	Disks DiskListFunc
	// DiskSizeGiB is the size asked by a resize, to be larger than the observed
	// one.
	DiskSizeGiB int
	// CloneDisks are the copies of the disks that a clone makes.
	CloneDisks []lima.DiskCopy
	// Networks lists the networks of Lima. It is required by the operations on a
	// network, and by RequireNetworks.
	Networks NetworkListFunc
	// Network is what a creation of a network asks for.
	Network lima.NetworkRequest
	// RequireNetworks names the networks that an edit connects: they must exist
	// when it runs, and are not deleted until it ends.
	RequireNetworks []string
	// RequireDisks names disks that must exist in a new listing before the
	// action runs, such as those an edit attaches.
	RequireDisks []string
	// Recheck validates action-specific prerequisites against the new listing.
	Recheck func(instance lima.Instance) error
	// Confirm overrides the default post-action state check when non-nil.
	Confirm func(instance lima.Instance, found bool) bool
}

// candidate is an external operation seen once and awaiting confirmation.
type candidate struct {
	action    lima.Action
	startedAt time.Time
	count     int
}

// Tracker runs operations and remembers each one of the session. A Stop may run
// while a Start is in progress. It is safe for concurrent use.
type Tracker struct {
	store *Store
	now   func() time.Time
	// wait pauses and reports false if ctx ended.
	wait     func(ctx context.Context, delay time.Duration) bool
	onChange func(Operation)

	// mu protects operations, settled, candidates, history and lastID.
	mu         sync.Mutex
	operations map[uint64]Operation
	// settled holds, by instance name, when the last operation of the
	// application that starts, stops, creates, deletes or renames it ended.
	// It outlives Forget, so that a phase older than it is never taken for an
	// operation done outside the application.
	settled map[string]time.Time
	// candidates holds external operations seen once and waiting to be
	// confirmed on the next observation.
	candidates map[string]candidate
	// history holds the recent operations, oldest first.
	history []Operation
	lastID  uint64
}

// NewTracker returns a tracker that records listings in store. onChange is
// called, from the goroutine of the operation, after each change of state. now,
// wait and onChange may be nil.
func NewTracker(
	store *Store,
	now func() time.Time,
	wait func(context.Context, time.Duration) bool,
	onChange func(Operation),
) *Tracker {
	if now == nil {
		now = time.Now
	}
	if wait == nil {
		wait = sleep
	}
	if onChange == nil {
		onChange = func(Operation) {
			// The caller does not follow the changes.
		}
	}
	return &Tracker{store: store, now: now, wait: wait, onChange: onChange, operations: map[uint64]Operation{}}
}

func sleep(ctx context.Context, delay time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(delay):
		return true
	}
}

// Start reserves the instance for an operation and returns the function that
// performs it, to be run away from the interface. The function blocks until the
// operation ends or ctx is cancelled while the result is being confirmed.
func (t *Tracker) Start(request Request) (execute func(context.Context), err error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.canStart(request) {
		return nil, ErrOperationInProgress
	}
	if request.Action == lima.ActionStop {
		t.interruptStarts(request.Name)
	}
	t.lastID++
	operation := Operation{
		ID:                t.lastID,
		Action:            request.Action,
		Target:            request.Target,
		InstanceName:      request.Name,
		TargetName:        request.TargetName,
		Snapshot:          request.Snapshot,
		Attaching:         request.RequireDisks,
		AttachingNetworks: request.RequireNetworks,
		Copying:           cloneDiskNames(request.CloneDisks),
		StartedAt:         t.now(),
		State:             StateRequested,
	}
	t.operations[operation.ID] = operation
	t.record(operation)
	id := operation.ID
	return func(ctx context.Context) { t.execute(ctx, id, request) }, nil
}

func (t *Tracker) execute(ctx context.Context, id uint64, request Request) {
	switch request.Target {
	case TargetDisk:
		t.executeDisk(ctx, id, request)
		return
	case TargetNetwork:
		t.executeNetwork(ctx, id, request)
		return
	}
	what := strings.ToLower(string(request.Action)) + " instance " + request.Name
	if isSnapshotChange(request.Action) {
		what = strings.ToLower(string(request.Action)) + " of instance " + request.Name
	}
	if request.Action == lima.ActionCreate {
		t.create(ctx, id, request, what)
		return
	}

	// The action is checked against a new listing right before it runs (FR-026).
	instances, err := t.observeAll(ctx, request)
	if err != nil {
		t.finish(id, StateDiscarded, failure(what, err, lima.Diagnostic{}))
		return
	}
	instance, found := findInstance(instances, request.Name)
	if !found {
		t.finish(id, StateDiscarded, failure(what,
			&lima.Error{Context: what, Cause: "the instance no longer exists"}, lima.Diagnostic{}))
		return
	}
	if err := t.checkInstanceAction(ctx, id, request, instance, instances); err != nil {
		if t.wasInterrupted(id) {
			t.finish(id, StateInterrupted, OperationResult{
				Outcome: OutcomeUnconfirmed, Context: what, Message: "Interrupted",
			})
			return
		}
		t.finish(id, StateDiscarded, failure(what, err, lima.Diagnostic{}))
		return
	}

	t.advance(id, StateRunning)
	diagnostic, err := request.Run(ctx, request.Action, request.Name, t.reporter(id))
	if err != nil {
		// The observed state is updated after a failure too (FR-030).
		if latest, ok, listErr := t.observe(ctx, request); listErr == nil && ok {
			diagnostic = diagnostic.WithInstance(latest)
		}
		if t.wasInterrupted(id) {
			t.finish(id, StateInterrupted, OperationResult{
				Outcome: OutcomeUnconfirmed, Context: what, Message: "Interrupted", Diagnostic: diagnostic,
			})
			return
		}
		result := failure(what, err, diagnostic)
		if request.Action == lima.ActionClone {
			result = t.withCleanup(ctx, request, result)
		}
		t.finish(id, StateFailed, result)
		return
	}

	if message, done := unverifiable(request.Action); done {
		t.finish(id, StateSucceeded, OperationResult{
			Outcome: OutcomeSucceeded, Context: what, Message: message, Diagnostic: diagnostic,
		})
		return
	}
	t.advance(id, StateConfirming)
	t.confirm(ctx, id, request, what, diagnostic)
}

func (t *Tracker) checkInstanceAction(ctx context.Context, id uint64, request Request, instance lima.Instance, instances []lima.Instance) error {
	activeAction := t.otherActiveAction(id, request.Name)
	if err := request.check(instance, activeAction, instances); err != nil {
		return err
	}
	if isSnapshotChange(request.Action) {
		if err := checkSnapshot(ctx, request); err != nil {
			return err
		}
	}
	if request.Action == lima.ActionClone && (len(request.CloneDisks) > 0 || len(instance.AdditionalDisks) > 0) {
		if err := checkCloneDisks(ctx, request, instance, instances); err != nil {
			return err
		}
	}
	return t.checkAttachments(ctx, id, request, instances)
}

// checkAttachments verifies that the disks and networks that the action
// connects are still there.
func (t *Tracker) checkAttachments(ctx context.Context, id uint64, request Request, instances []lima.Instance) error {
	if len(request.RequireDisks) > 0 {
		if err := t.attachedByAnother(id, request.RequireDisks); err != nil {
			return err
		}
		if err := requireDisks(ctx, request, instances); err != nil {
			return err
		}
	}
	if len(request.RequireNetworks) == 0 {
		return nil
	}
	if err := t.changing(request.RequireNetworks); err != nil {
		return err
	}
	return requireNetworks(ctx, request)
}

// unverifiable returns the result of an action that no listing can confirm: a
// terminal connection, or which snapshot the disk holds.
func unverifiable(action lima.Action) (message string, ok bool) {
	switch action {
	case lima.ActionShell, lima.ActionConsole:
		return TerminalLaunched, true
	case lima.ActionDisplay:
		return ViewerLaunched, true
	case lima.ActionSnapshotApply:
		return "Succeeded", true
	default:
		return "", false
	}
}

func (request Request) check(instance lima.Instance, activeAction lima.Action, instances []lima.Instance) error {
	if check := CheckAction(request.Env, instance, activeAction, request.Action); !check.Allowed {
		return errors.New(check.Reason)
	}
	if request.Action == lima.ActionRename || request.Action == lima.ActionClone {
		if err := checkTarget(request.Name, request.TargetName, instances); err != nil {
			return err
		}
	}
	if request.Recheck != nil {
		return request.Recheck(instance)
	}
	return nil
}

// checkTarget verifies that the second name of a rename or a clone is free.
func checkTarget(oldName, newName string, instances []lima.Instance) error {
	if newName == "" || newName == oldName || lima.ValidateName(newName) != nil {
		return errors.New("the new instance name is not valid")
	}
	if _, exists := findInstance(instances, newName); exists {
		return errors.New("an instance with this name already exists")
	}
	return nil
}

// create performs a creation, which unlike the other actions needs a name that
// no instance uses.
func (t *Tracker) create(ctx context.Context, id uint64, request Request, what string) {
	_, found, err := t.observe(ctx, request)
	switch {
	case err != nil:
		t.finish(id, StateDiscarded, failure(what, err, lima.Diagnostic{}))
		return
	case request.Env.Readiness != environment.Ready:
		t.finish(id, StateDiscarded, failure(what,
			&lima.Error{Context: what, Cause: "Lima is not ready"}, lima.Diagnostic{}))
		return
	case found:
		t.finish(id, StateDiscarded, failure(what,
			&lima.Error{Context: what, Cause: "an instance with this name already exists"}, lima.Diagnostic{}))
		return
	}

	t.advance(id, StateRunning)
	diagnostic, err := request.Run(ctx, request.Action, request.Name, t.reporter(id))
	if err == nil {
		t.advance(id, StateConfirming)
		t.confirm(ctx, id, request, what, diagnostic)
		return
	}
	latest, left, listErr := t.observe(ctx, request)
	left = left && listErr == nil
	if left {
		diagnostic = diagnostic.WithInstance(latest)
	}
	result := failure(what, err, diagnostic)
	// An instance that already existed was not left by this creation.
	if left && !strings.Contains(result.Cause, "already exists") {
		result.SuggestedAction = cleanupSuggestion(latest, result.SuggestedAction)
	}
	t.finish(id, StateFailed, result)
}

// withCleanup suggests removing the copy that a failed clone left behind.
func (t *Tracker) withCleanup(ctx context.Context, request Request, result OperationResult) OperationResult {
	instances, err := t.observeAll(ctx, request)
	copied, left := findInstance(instances, request.TargetName)
	// An instance that already existed was not left by this clone.
	if err == nil && left && !strings.Contains(result.Cause, "already exists") {
		disks := result.SuggestedAction
		result.SuggestedAction = cleanupSuggestion(copied, result.SuggestedAction)
		// The disks copied before the failure are left too.
		if strings.HasPrefix(disks, "Delete the copied disk") && result.SuggestedAction != disks {
			result.SuggestedAction += ". " + disks
		}
	}
	return result
}

// cleanupSuggestion tells how to remove what a failed creation left behind. The
// application only deletes stopped instances and never forces a deletion.
func cleanupSuggestion(instance lima.Instance, otherwise string) string {
	if instance.State == lima.StateStopped {
		return "Delete the incomplete instance " + instance.Name + " before trying again"
	}
	if command, ok := lima.ForceDeleteCommand(instance.Name); ok {
		return "Remove the incomplete instance with: " + command
	}
	return otherwise
}

// confirm waits until a listing started after limactl ended shows the expected
// state, or no longer shows a deleted instance. Success is never assumed from the
// exit code alone, and a failed listing proves nothing.
func (t *Tracker) confirm(ctx context.Context, id uint64, request Request, what string, diagnostic lima.Diagnostic) {
	deadline := t.now().Add(confirmationWindow)
	for {
		instance, found, confirmed, err := t.observeResult(ctx, request)
		if err == nil && confirmed {
			state, outcome, message := StateSucceeded, OutcomeSucceeded, "Succeeded"
			if request.Action == lima.ActionStop && t.hasWarningStep(id) {
				state, outcome = StateForced, OutcomeUnconfirmed
				message = "Stopped, but Lima forced the shutdown because the guest did not respond"
			}
			t.finish(id, state, OperationResult{
				Outcome: outcome, Context: what, Message: message, Diagnostic: diagnostic,
			})
			return
		}
		if !t.now().Before(deadline) {
			t.finish(id, StateUnconfirmed, OperationResult{
				Outcome: OutcomeUnconfirmed, Context: what, Retryable: true,
				Message:    unconfirmedMessage(request, instance, found, err),
				Diagnostic: diagnostic.WithInstance(instance),
			})
			return
		}
		if !t.wait(ctx, confirmationPause) {
			return
		}
	}
}

// observeResult performs the listing that can show the result of an action.
func (t *Tracker) observeResult(
	ctx context.Context, request Request,
) (instance lima.Instance, found, confirmed bool, err error) {
	if request.Target == TargetDisk {
		confirmed, err = diskConfirmed(ctx, request)
		return lima.Instance{}, false, confirmed, err
	}
	if request.Target == TargetNetwork {
		confirmed, err = networkConfirmed(ctx, request)
		return lima.Instance{}, false, confirmed, err
	}
	if isSnapshotChange(request.Action) {
		confirmed, err = snapshotConfirmed(ctx, request)
		return lima.Instance{}, false, confirmed, err
	}
	instances, err := t.observeAll(ctx, request)
	instance, found, confirmed = confirmObservation(request, instances)
	return instance, found, confirmed, err
}

func confirmObservation(request Request, instances []lima.Instance) (lima.Instance, bool, bool) {
	if request.Action == lima.ActionRename {
		_, oldFound := findInstance(instances, request.Name)
		newInst, newFound := findInstance(instances, request.TargetName)
		ok := !oldFound && newFound && (request.Confirm == nil || request.Confirm(newInst, true))
		return newInst, newFound, ok
	}
	instance, found := findInstance(instances, request.Name)
	if request.Action == lima.ActionClone {
		copied, copyFound := findInstance(instances, request.TargetName)
		// The source must still be there, and the copy must match it.
		ok := found && copyFound && sameResources(instance.Resources, copied.Resources) &&
			(request.Confirm == nil || request.Confirm(copied, true))
		return copied, copyFound, ok
	}
	confirmed := expectedState(request.Action, instance, found)
	if request.Confirm != nil {
		confirmed = request.Confirm(instance, found)
	}
	return instance, found, confirmed
}

// expectedState reports whether a listing shows what the action should produce.
func expectedState(action lima.Action, instance lima.Instance, found bool) bool {
	switch action {
	case lima.ActionDelete:
		return !found
	case lima.ActionCreate:
		return found
	case lima.ActionProtect:
		return found && instance.Protected
	case lima.ActionUnprotect:
		return found && !instance.Protected
	case lima.ActionStop:
		return found && instance.State == lima.StateStopped
	default:
		return found && instance.State == lima.StateRunning
	}
}

func unconfirmedMessage(request Request, instance lima.Instance, found bool, err error) string {
	action := request.Action
	switch request.Target {
	case TargetDisk:
		return unconfirmedDiskMessage(action, err)
	case TargetNetwork:
		return unconfirmedNetworkMessage(action, err)
	}
	switch {
	case err != nil:
		return "Completed, but the state could not be confirmed"
	case action == lima.ActionSnapshotCreate:
		return "Completed, but Lima does not list the snapshot"
	case action == lima.ActionSnapshotDelete:
		return "Completed, but Lima still lists the snapshot"
	case found && action == lima.ActionDelete:
		return "Completed, but Lima still reports the instance"
	case !found && action == lima.ActionCreate:
		return "Completed, but Lima does not report the instance"
	case action == lima.ActionRename:
		return "Completed, but Lima did not confirm the new name"
	case action == lima.ActionClone:
		return "Completed, but Lima did not confirm the copy"
	case !found:
		return "Completed, but Lima no longer reports the instance"
	case action == lima.ActionProtect || action == lima.ActionUnprotect:
		return "Completed, but Lima does not report the change"
	case action == lima.ActionEdit:
		return "Completed, but Lima reports different settings"
	default:
		return "Completed, but Lima reports " + string(instance.State)
	}
}

func (t *Tracker) observeAll(ctx context.Context, request Request) ([]lima.Instance, error) {
	observation := t.store.Begin()
	observation.Instances, observation.Err = request.List(ctx)
	t.store.Apply(observation)
	return observation.Instances, observation.Err
}

// observe performs a listing, records it and returns the instance of the request.
func (t *Tracker) observe(ctx context.Context, request Request) (lima.Instance, bool, error) {
	instances, err := t.observeAll(ctx, request)
	if err != nil {
		return lima.Instance{}, false, err
	}
	instance, found := findInstance(instances, request.Name)
	return instance, found, nil
}

func findInstance(instances []lima.Instance, name string) (lima.Instance, bool) {
	index := slices.IndexFunc(instances, func(i lima.Instance) bool { return i.Name == name })
	if index < 0 {
		return lima.Instance{}, false
	}
	return instances[index], true
}

// failure describes an error as the result of an operation.
func failure(what string, err error, diagnostic lima.Diagnostic) OperationResult {
	result := OperationResult{Outcome: OutcomeFailed, Context: what, Cause: err.Error(), Diagnostic: diagnostic}
	var structured *lima.Error
	if errors.As(err, &structured) {
		result.Cause = structured.Cause
		result.Retryable = structured.Retryable
		result.SuggestedAction = structured.SuggestedAction
	}
	result.Message = "Could not " + what + ": " + result.Cause
	return result
}

func (t *Tracker) advance(id uint64, state State) {
	t.update(id, func(operation *Operation) { operation.State = state })
}

func (t *Tracker) finish(id uint64, state State, result OperationResult) {
	t.update(id, func(operation *Operation) {
		operation.State = state
		operation.Result = &result
		operation.FinishedAt = t.now()
		operation.Steps = slices.Clone(operation.Steps)
		finishStep(operation.Steps, operation.FinishedAt)
		t.settle(*operation)
	})
}

// settle records when an operation of the application that changes whether an
// instance exists, its name or whether it runs ended. Call it with mu held.
func (t *Tracker) settle(operation Operation) {
	// A disk or a network does not change whether an instance of that name exists
	// or runs.
	if !operation.onInstance() {
		return
	}
	switch operation.Action {
	case lima.ActionStart, lima.ActionStop, lima.ActionRestart,
		lima.ActionCreate, lima.ActionDelete, lima.ActionRename, lima.ActionClone:
	default:
		return
	}
	if t.settled == nil {
		t.settled = map[string]time.Time{}
	}
	t.settled[operation.InstanceName] = operation.FinishedAt
	if operation.TargetName != "" {
		t.settled[operation.TargetName] = operation.FinishedAt
	}
}

// stalePhase reports that a phase began before the application last settled
// the instance, so it describes a previous life of the name, such as an
// instance renamed away. Call it with mu held.
func (t *Tracker) stalePhase(name string, phase Phase) bool {
	settledAt, ok := t.settled[name]
	return ok && phase.StartedAt.Before(settledAt)
}

func (t *Tracker) update(id uint64, change func(*Operation)) {
	t.mu.Lock()
	operation, ok := t.operations[id]
	if !ok {
		t.mu.Unlock()
		return
	}
	change(&operation)
	t.operations[id] = operation
	t.revise(operation)
	t.mu.Unlock()

	// Called without the lock, so that it may use the tracker.
	t.onChange(operation)
}

func (t *Tracker) canStart(request Request) bool {
	if request.TargetName != "" && t.hasActive(request.TargetName) {
		return false
	}
	var active []Operation
	copying := cloneDiskNames(request.CloneDisks)
	for _, operation := range t.operations {
		if operation.Active() && (diskConflict(request, copying, operation) || networkConflict(request, operation)) {
			return false
		}
		if operation.Active() && operation.Type() == targetType(request.Target) &&
			(operation.InstanceName == request.Name || operation.TargetName == request.Name) {
			active = append(active, operation)
		}
	}
	if len(active) == 0 {
		return true
	}
	return len(active) == 1 && allowedAlongside(active[0].Action, request.Action)
}

func diskConflict(request Request, copying []string, operation Operation) bool {
	if request.Target == TargetDisk {
		return slices.Contains(operation.Copying, request.Name)
	}
	if operation.Type() == TargetDisk {
		return slices.Contains(copying, operation.InstanceName)
	}
	return slices.ContainsFunc(copying, func(name string) bool {
		return slices.Contains(operation.Copying, name) || slices.Contains(operation.Attaching, name)
	}) || slices.ContainsFunc(request.RequireDisks, func(name string) bool {
		return slices.Contains(operation.Copying, name)
	})
}

// networkConflict refuses the deletion of a network that is being connected.
func networkConflict(request Request, operation Operation) bool {
	return request.Target == TargetNetwork && slices.Contains(operation.AttachingNetworks, request.Name)
}

func (t *Tracker) interruptStarts(name string) {
	for id, operation := range t.operations {
		if operation.onInstance() && operation.InstanceName == name && operation.Active() &&
			operation.Action == lima.ActionStart {
			operation.Interrupted = true
			t.operations[id] = operation
			t.revise(operation)
		}
	}
}

func (t *Tracker) wasInterrupted(id uint64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.operations[id].Interrupted
}

func (t *Tracker) hasWarningStep(id uint64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.ContainsFunc(t.operations[id].Steps, func(s Step) bool { return s.Warning })
}

// otherActiveAction returns the action of another active operation on name.
func (t *Tracker) otherActiveAction(self uint64, name string) lima.Action {
	t.mu.Lock()
	defer t.mu.Unlock()
	var found lima.Action
	for id, operation := range t.operations {
		// The second name of an operation is just as busy: a copy is listed
		// before it is complete.
		if id != self && operation.onInstance() && operation.Active() &&
			(operation.InstanceName == name || operation.TargetName == name) {
			if found != "" {
				return lima.ActionRestart
			}
			found = operation.Action
		}
	}
	return found
}

// attachedByAnother refuses a disk that an earlier active operation is
// attaching: no listing shows it yet.
func (t *Tracker) attachedByAnother(self uint64, disks []string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, operation := range t.operations {
		if id >= self || !operation.Active() {
			continue
		}
		for _, disk := range disks {
			if slices.Contains(operation.Attaching, disk) {
				return errors.New("another operation is attaching the disk " + disk)
			}
		}
	}
	return nil
}

// ActiveAction returns the action in progress on name, "" if none, or
// ActionRestart if more than one is active.
func (t *Tracker) ActiveAction(name string) lima.Action {
	return t.otherActiveAction(0, name)
}

func (t *Tracker) hasActive(name string) bool {
	for _, operation := range t.operations {
		if operation.onInstance() && operation.Active() &&
			(operation.InstanceName == name || operation.TargetName == name) {
			return true
		}
	}
	return false
}

// ActiveDisk reports whether the disk has an operation in progress.
func (t *Tracker) ActiveDisk(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, operation := range t.operations {
		if operation.Active() && (operation.Type() == TargetDisk && operation.InstanceName == name ||
			slices.Contains(operation.Copying, name)) {
			return true
		}
	}
	return false
}

// DiskOperation returns the latest operation of a disk.
func (t *Tracker) DiskOperation(name string) (Operation, bool) {
	return t.latest(name, TargetDisk)
}

// Operation returns the latest operation of an instance.
func (t *Tracker) Operation(name string) (Operation, bool) {
	return t.latest(name, TargetInstance)
}

func (t *Tracker) latest(name string, kind TargetType) (Operation, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var latest Operation
	found := false
	for _, operation := range t.operations {
		if operation.InstanceName != name || operation.Type() != kind {
			continue
		}
		if !found || operation.ID > latest.ID {
			latest, found = operation, true
		}
	}
	return latest, found
}

// Forget discards the finished operations of an instance, for example after it
// was deleted, so that a new instance with the same name starts without history.
func (t *Tracker) Forget(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, operation := range t.operations {
		if operation.onInstance() && operation.InstanceName == name && !operation.Active() {
			delete(t.operations, id)
		}
	}
}

// Active reports whether the instance has an operation in progress.
func (t *Tracker) Active(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hasActive(name)
}

// ActiveCount is the number of operations in progress.
func (t *Tracker) ActiveCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	count := 0
	for _, operation := range t.operations {
		if operation.Active() {
			count++
		}
	}
	return count
}

// LastFailure returns the most recently finished operation that did not succeed.
func (t *Tracker) LastFailure() (Operation, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var last Operation
	found := false
	for _, operation := range t.operations {
		if operation.Active() || operation.State == StateSucceeded || operation.State == StateInterrupted {
			continue
		}
		if !found || operation.FinishedAt.After(last.FinishedAt) {
			last, found = operation, true
		}
	}
	return last, found
}
