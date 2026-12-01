package console

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/samclement/swhurl-platform/v2/pages"
)

// jobRecords is a job store in memory: the records as written, which pods are alive, and every save it received.
type jobRecords struct {
	mu         sync.Mutex
	records    map[int]string
	alive      map[string]bool
	saves      []map[int]*string
	loads      int
	loadErr    error
	saveErr    error
	beforeSave func(context.Context, map[int]*string) error
}

func newJobRecords() *jobRecords {
	return &jobRecords{records: map[int]string{}, alive: map[string]bool{}}
}

func (s *jobRecords) Load(context.Context) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loads++
	if s.loadErr != nil {
		return nil, s.loadErr
	}
	found := make([]string, 0, len(s.records))
	for _, raw := range s.records {
		found = append(found, raw)
	}
	return found, nil
}

func (s *jobRecords) Save(ctx context.Context, records map[int]*string) error {
	if s.beforeSave != nil {
		if err := s.beforeSave(ctx, records); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saves = append(s.saves, maps.Clone(records))
	if s.saveErr != nil {
		return s.saveErr
	}
	for id, raw := range records {
		if raw == nil {
			delete(s.records, id)
			continue
		}
		s.records[id] = *raw
	}
	return nil
}

func (s *jobRecords) Alive(_ context.Context, owner string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.alive[owner], nil
}

// saved is every save the store received, oldest first.
func (s *jobRecords) saved() []map[int]*string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.saves)
}

// holds is whether the store still holds one job's record.
func (s *jobRecords) holds(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, known := s.records[id]
	return known
}

// kept is the record the store holds for one job, decoded.
func (s *jobRecords) kept(t *testing.T, id int) pages.Job {
	t.Helper()
	s.mu.Lock()
	raw, known := s.records[id]
	s.mu.Unlock()
	if !known {
		t.Fatalf("no record for job %d", id)
	}
	job, ok := decodeJob(raw)
	if !ok {
		t.Fatalf("record %q is not a job", raw)
	}
	return job
}

// auditLog is the registry's audit events, read while a job may still be writing them.
type auditLog struct {
	mu       sync.Mutex
	events   []JobEvent
	finished chan struct{}
	finish   sync.Once
}

// add keeps one event.
func (a *auditLog) add(event JobEvent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, event)
	if event.State != "started" {
		a.finish.Do(func() { close(a.finished) })
	}
}

// awaitFinished waits for the first terminal audit event, after the final store save attempt.
// Seeing the in-memory terminal state alone does not mean either effect has completed.
func (a *auditLog) awaitFinished(t *testing.T) {
	t.Helper()
	select {
	case <-a.finished:
	case <-time.After(2 * time.Second):
		t.Fatal("job never emitted its terminal audit event")
	}
}

// all is the events so far.
func (a *auditLog) all() []JobEvent {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.events)
}

// jobInputs is a registry with a fixed clock, a real pause and its audit events collected.
func jobInputs(store *jobRecords) (JobsInputs, *auditLog) {
	audit := &auditLog{finished: make(chan struct{})}
	now := time.Date(2026, time.November, 9, 12, 0, 0, 0, time.UTC)
	return JobsInputs{Store: store, Owner: "console-pod", Now: func() time.Time { return now },
		Sleep: time.Sleep, Audit: audit.add}, audit
}

// await is one job at the state a test waits for.
func await(t *testing.T, jobs *Jobs, id int, state string) pages.Job {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if job, known := jobs.Get(context.Background(), id); known && job.State == state {
			return job
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("job %d never reached %s", id, state)
	return pages.Job{}
}

// A job runs once per target, keeps the lines its work reports, its link, and its record.
func TestJobsRunOneJobPerTargetAndRecordItsLines(t *testing.T) {
	store := newJobRecords()
	inputs, audit := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	release := make(chan struct{})
	work := func(_ context.Context, line func(string)) (string, error) {
		line("first")
		<-release
		line("second")
		return "https://github.com/owner/repo/pull/42", nil
	}
	started, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil, work)
	if err != nil || started.State != "running" || started.ID != 1 || !started.Live {
		t.Fatalf("started %+v, %v", started, err)
	}
	if _, err := jobs.Start(context.Background(), "suspend", "gw", "sam@swhurl.com", nil, work); err == nil ||
		err.Error() != "a job for gw is already running" {
		t.Fatalf("a second job for the same target: %v", err)
	}
	close(release)
	ended := await(t, jobs, 1, "succeeded")
	if strings.Join(ended.Lines, ",") != "first,second" || ended.Link != "https://github.com/owner/repo/pull/42" {
		t.Fatalf("job %+v", ended)
	}
	audit.awaitFinished(t)
	if kept := store.kept(t, 1); kept.State != "succeeded" || len(kept.Lines) != 2 || kept.Owner != "console-pod" {
		t.Fatalf("record %+v", kept)
	}
	lines := audit.all()
	if len(lines) != 2 || lines[0].State != "started" || lines[1].State != "succeeded" ||
		lines[1].ID != 1 || lines[1].Action != "reconcile" || lines[1].Target != "gw" ||
		lines[1].Link != "https://github.com/owner/repo/pull/42" {
		t.Fatalf("audit %+v", lines)
	}
}

// A failed job's error is its last line, and the audit says it failed.
func TestAJobsErrorIsItsLastLine(t *testing.T) {
	store := newJobRecords()
	inputs, audit := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	work := func(_ context.Context, line func(string)) (string, error) {
		line("requesting")
		return "", errors.New("Kustomization gw reconciliation failed: health check failed")
	}
	if _, err := jobs.Start(context.Background(), "resume", "gw", "sam@swhurl.com", nil, work); err != nil {
		t.Fatal(err)
	}
	failed := await(t, jobs, 1, "failed")
	if failed.Lines[len(failed.Lines)-1] != "[ERROR] Kustomization gw reconciliation failed: health check failed" {
		t.Fatalf("lines %q", failed.Lines)
	}
	audit.awaitFinished(t)
	lines := audit.all()
	if last := lines[len(lines)-1]; last.State != "failed" || last.ID != 1 {
		t.Fatalf("audit %+v", lines)
	}
}

// A record keeps the newest jobKept jobs and deletes the ones beyond it: the oldest leaves the store when the new
// job's own record is written, in the same change.
func TestJobsKeepTheNewestRecordsOnly(t *testing.T) {
	store := newJobRecords()
	for id := 1; id <= jobKept; id++ {
		store.records[id] = *recordOf(pages.Job{ID: id, Action: "suspend", Unit: "gw", Identity: "x",
			Started: time.Now(), State: "succeeded"}, nil)
	}
	inputs, _ := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	started, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil,
		func(context.Context, func(string)) (string, error) { return "", nil })
	if err != nil {
		t.Fatal(err)
	}
	await(t, jobs, started.ID, "succeeded")
	saves := store.saved()
	deleted := slices.ContainsFunc(saves, func(save map[int]*string) bool {
		raw, deleting := save[1]
		return deleting && raw == nil
	})
	if !deleted || store.holds(1) {
		t.Fatalf("the oldest record was not deleted: %v", saves)
	}
	if !store.holds(started.ID) || !store.holds(jobKept) {
		t.Fatalf("the newest records were not kept: %v", saves)
	}
}

// A record is cut from the front until it fits, and every line is capped: the end says how the job went.
func TestAJobsRecordIsCutFromTheFront(t *testing.T) {
	lines := make([]string, 50)
	for i := range lines {
		lines[i] = strings.Repeat(string(rune('a'+i%26)), 2_000)
	}
	lines[len(lines)-1] = "the end"
	raw := recordOf(pages.Job{ID: 1, Action: "reconcile", Unit: "gw", Identity: "x", Started: time.Now(),
		State: "succeeded", Lines: lines}, nil)
	if len(*raw) > jobRecordBytes {
		t.Fatalf("record is %d bytes", len(*raw))
	}
	job, ok := decodeJob(*raw)
	if !ok {
		t.Fatal("the record does not decode")
	}
	if job.Lines[0] != earlierOutput || job.Lines[len(job.Lines)-1] != "the end" {
		t.Fatalf("lines %d..%q", len(job.Lines), job.Lines[0])
	}
	for _, line := range job.Lines {
		if len([]rune(line)) > jobLineChars {
			t.Fatalf("a line of %d characters", len([]rune(line)))
		}
	}
	var keys map[string]any
	if err := json.Unmarshal([]byte(*raw), &keys); err != nil {
		t.Fatal(err)
	}
	found := slices.Sorted(maps.Keys(keys))
	want := []string{"action", "finished", "id", "identity", "lines", "link", "outcomes", "owner", "reached", "resume", "started", "state", "unit"}
	if !slices.Equal(found, want) {
		t.Fatalf("keys %v, want %v", found, want)
	}
}

// A job whose pod is gone is interrupted when the next process reads the record; a job whose pod is alive is not.
func TestJobsSettleAJobWhosePodIsGone(t *testing.T) {
	store := newJobRecords()
	started := time.Date(2026, time.November, 9, 11, 0, 0, 0, time.UTC)
	for _, job := range []pages.Job{
		{ID: 1, Action: "reconcile", Unit: "gw", Identity: "x", Started: started, State: "running", Owner: "gone"},
		{ID: 2, Action: "suspend", Unit: "gw2", Identity: "x", Started: started, State: "running", Owner: "alive"},
	} {
		store.records[job.ID] = *recordOf(job, nil)
	}
	store.alive["alive"] = true
	inputs, audit := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	gone, _ := jobs.Get(context.Background(), 1)
	if gone.State != "interrupted" || !strings.Contains(gone.Lines[len(gone.Lines)-1], "interrupted") {
		t.Fatalf("job 1: %+v", gone)
	}
	if kept := store.kept(t, 1); kept.State != "interrupted" {
		t.Fatalf("the record still says %s", kept.State)
	}
	if running, _ := jobs.Get(context.Background(), 2); running.State != "running" {
		t.Fatalf("a job whose pod is alive is %s", running.State)
	}
	lines := audit.all()
	if len(lines) != 1 || lines[0].State != "interrupted" || lines[0].ID != 1 {
		t.Fatalf("audit %+v", lines)
	}
}

// A record another pod wrote is read as it is, and cannot be reached by this one while it runs; a job of our own can
// be, once.
func TestJobsReadAnotherPodsRecords(t *testing.T) {
	store := newJobRecords()
	store.records[7] = *recordOf(pages.Job{ID: 7, Action: "reconcile", Unit: "gw", Identity: "x",
		Started: time.Now(), State: "running", Owner: "other-pod"}, nil)
	store.alive["other-pod"] = true
	inputs, _ := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	foreign, known := jobs.Get(context.Background(), 7)
	if !known || foreign.Live {
		t.Fatalf("another pod's job: %+v %v", foreign, known)
	}
	if _, err := jobs.Start(context.Background(), "suspend", "gw", "sam@swhurl.com", nil,
		func(context.Context, func(string)) (string, error) { return "", nil }); err == nil {
		t.Fatal("a job for another pod's running target was started")
	}
	jobs.Reach(context.Background(), 7)
	if after, _ := jobs.Get(context.Background(), 7); after.Reached != "" {
		t.Fatalf("another pod's job was reached: %q", after.Reached)
	}
	mine, err := jobs.Start(context.Background(), "suspend", "gw2", "sam@swhurl.com", nil,
		func(context.Context, func(string)) (string, error) { return "", nil })
	if err != nil {
		t.Fatal(err)
	}
	jobs.Reach(context.Background(), mine.ID)
	reached := await(t, jobs, mine.ID, "succeeded").Reached
	if reached == "" || store.kept(t, mine.ID).Reached != reached {
		t.Fatalf("reached %q", reached)
	}
	jobs.Reach(context.Background(), mine.ID)
	if twice := await(t, jobs, mine.ID, "succeeded").Reached; twice != reached {
		t.Fatalf("reached twice: %q then %q", reached, twice)
	}
}

// A pending terminal save cannot overwrite the target and reached time recorded after it.
func TestJobOutcomesSurviveAPendingTerminalSave(t *testing.T) {
	store := newJobRecords()
	inputs, audit := jobInputs(store)
	pending, release := make(chan struct{}), make(chan struct{})
	var unblock sync.Once
	releaseSave := func() { unblock.Do(func() { close(release) }) }
	t.Cleanup(releaseSave)
	store.beforeSave = func(_ context.Context, records map[int]*string) error {
		for _, raw := range records {
			if raw == nil {
				continue
			}
			job, _ := decodeJob(*raw)
			if job.State == "succeeded" && job.Target == nil && job.Reached == "" {
				close(pending)
				<-release
			}
		}
		return nil
	}
	jobs := NewJobs(context.Background(), inputs)
	started, err := jobs.Start(context.Background(), "promote", "web/prod", "x", nil,
		func(context.Context, func(string)) (string, error) { return "https://github.com/o/r/pull/41", nil })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-pending:
	case <-time.After(2 * time.Second):
		t.Fatal("terminal save never started")
	}
	// The store is blocked inside the terminal Save: no later mutation may acquire the registry lock yet.
	if jobs.mu.TryLock() {
		jobs.mu.Unlock()
		releaseSave()
		audit.awaitFinished(t)
		t.Fatal("terminal state was released before its store write completed; outcomes can overtake it")
	}
	target := pages.Render{Records: "records-1", Settings: "settings-1", Digest: "sha256:x"}
	amending, amended := make(chan struct{}), make(chan struct{})
	go func() {
		close(amending)
		jobs.Capture(context.Background(), started.ID, target)
		jobs.Reach(context.Background(), started.ID)
		close(amended)
	}()
	<-amending
	releaseSave()
	audit.awaitFinished(t)
	select {
	case <-amended:
	case <-time.After(2 * time.Second):
		t.Fatal("outcomes never saved after terminal save completed")
	}
	kept := store.kept(t, started.ID)
	live, _ := jobs.Get(context.Background(), started.ID)
	if kept.State != "succeeded" || kept.Target == nil || *kept.Target != target || kept.Reached == "" ||
		kept.Reached != live.Reached {
		t.Fatalf("terminal save overwrote outcomes: kept %+v, live %+v", kept, live)
	}
}

// A stalled background save reaches its own deadline before releasing the registry, without failing the job.
func TestJobsBoundStalledSavesAndKeepFailuresBestEffort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newJobRecords()
		inputs, audit := jobInputs(store)
		var failures []error
		store.beforeSave = func(ctx context.Context, records map[int]*string) error {
			raw := records[1]
			if raw == nil {
				return nil
			}
			job, _ := decodeJob(*raw)
			if job.Running() {
				return nil
			}
			if _, bounded := ctx.Deadline(); !bounded {
				return errors.New("save has no deadline")
			}
			<-ctx.Done()
			failures = append(failures, ctx.Err())
			return ctx.Err()
		}
		jobs := NewJobs(context.Background(), inputs)
		began := time.Now()
		started, err := jobs.Start(context.Background(), "promote", "web/prod", "x", nil,
			func(context.Context, func(string)) (string, error) { return "", nil })
		if err != nil {
			t.Fatal(err)
		}
		<-audit.finished
		if elapsed := time.Since(began); elapsed != jobSaveTimeout {
			t.Fatalf("terminal save took %s, want %s", elapsed, jobSaveTimeout)
		}
		// An outcome's timed-out save is lost from storage, but stays in memory and does not wedge readers.
		jobs.Reach(context.Background(), started.ID)
		if elapsed := time.Since(began); elapsed != 2*jobSaveTimeout {
			t.Fatalf("terminal and outcome saves took %s, want %s", elapsed, 2*jobSaveTimeout)
		}
		live, _ := jobs.Get(context.Background(), started.ID)
		if live.State != "succeeded" || live.Reached == "" || len(jobs.Recent(context.Background())) != 1 {
			t.Fatalf("job did not finish in memory: %+v", live)
		}
		if kept := store.kept(t, started.ID); kept.State != "running" || kept.Reached != "" {
			t.Fatalf("timed-out writes reached storage: %+v", kept)
		}
		if len(failures) != 2 || !errors.Is(failures[0], context.DeadlineExceeded) ||
			!errors.Is(failures[1], context.DeadlineExceeded) {
			t.Fatalf("save failures: %v", failures)
		}
		// An earlier caller deadline must win over the save's own limit.
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		jobs.Capture(ctx, started.ID, pages.Render{Digest: "sha256:x"})
		if elapsed := time.Since(began); elapsed != 2*jobSaveTimeout+time.Second {
			t.Fatalf("save ignored caller deadline: elapsed %s", elapsed)
		}
		if len(failures) != 3 || !errors.Is(failures[2], context.DeadlineExceeded) {
			t.Fatalf("caller deadline failure: %v", failures)
		}
		if live, _ := jobs.Get(context.Background(), started.ID); live.Target == nil || store.kept(t, started.ID).Target != nil {
			t.Fatal("failed capture must stay in memory only")
		}
		if _, err := jobs.Start(context.Background(), "reconcile", "gw", "x", nil,
			func(context.Context, func(string)) (string, error) { return "", nil }); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if !jobs.Drain(time.Second) {
			t.Fatal("timed-out save prevented draining")
		}
	})
}

// An earlier pod's record, written before the console kept outcomes, is reached and given its target here; both
// outlive this registry, so a pod that replaces it reads them back with the marker that it kept them.
func TestARecordsOutcomesSurviveANewLoad(t *testing.T) {
	store := newJobRecords()
	store.records[7] = `{"id":7,"action":"promote","unit":"web/prod","identity":"x","started":"2026-11-09T08:00:00Z",` +
		`"finished":"2026-11-09T08:02:00Z","state":"succeeded","link":"https://github.com/o/r/pull/41","owner":"old-pod",` +
		`"resume":null,"reached":"","lines":["Opened"]}`
	inputs, _ := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	if before, _ := jobs.Get(context.Background(), 7); before.Outcomes || before.Target != nil {
		t.Fatalf("a record from before the marker: %+v", before)
	}
	target := pages.Render{Records: "records-1", Settings: "settings-1", Digest: "sha256:x"}
	jobs.Capture(context.Background(), 7, target)
	jobs.Reach(context.Background(), 7)
	again := NewJobs(context.Background(), inputs)
	kept, _ := again.Get(context.Background(), 7)
	if !kept.Outcomes || kept.Target == nil || *kept.Target != target || kept.Reached != "2026-11-09T12:00:00Z" {
		t.Fatalf("after a new load: outcomes %v target %+v reached %q", kept.Outcomes, kept.Target, kept.Reached)
	}
	if kept.State != "succeeded" || kept.Owner != "old-pod" || !slices.Equal(kept.Lines, []string{"Opened"}) {
		t.Fatalf("the rest of the record changed: %+v", kept)
	}
}

// A merged change's target is kept the first time it is captured: a later capture neither changes nor writes it.
func TestATargetIsCapturedOnce(t *testing.T) {
	store := newJobRecords()
	inputs, audit := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	started, err := jobs.Start(context.Background(), "promote", "web/prod", "x", nil,
		func(context.Context, func(string)) (string, error) { return "https://github.com/o/r/pull/41", nil })
	if err != nil {
		t.Fatal(err)
	}
	audit.awaitFinished(t)
	first := pages.Render{Records: "records-1", Settings: "settings-1", Digest: "sha256:x"}
	jobs.Capture(context.Background(), started.ID, first)
	saves := len(store.saved())
	jobs.Capture(context.Background(), started.ID, pages.Render{Records: "records-2"})
	if len(store.saved()) != saves {
		t.Fatal("a second capture wrote the record again")
	}
	if kept := store.kept(t, started.ID); kept.Target == nil || *kept.Target != first || !kept.Outcomes {
		t.Fatalf("kept target %+v, outcomes %v", kept.Target, kept.Outcomes)
	}
	if live, _ := jobs.Get(context.Background(), started.ID); *live.Target != first {
		t.Fatalf("this process's job targets %+v", live.Target)
	}
	jobs.Capture(context.Background(), 99, first)
	if len(store.saved()) != saves {
		t.Fatal("a job nobody remembers was written")
	}
}

// A job outlives the request that started it: cancelling the caller's context does not cancel the work.
func TestAJobOutlivesTheRequestThatStartedIt(t *testing.T) {
	inputs, _ := jobInputs(newJobRecords())
	jobs := NewJobs(context.Background(), inputs)
	request, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	started, err := jobs.Start(request, "reconcile", "gw", "sam@swhurl.com", nil,
		func(ctx context.Context, _ func(string)) (string, error) {
			<-release
			return "", ctx.Err()
		})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	close(release)
	if ended := await(t, jobs, started.ID, "succeeded"); ended.State != "succeeded" {
		t.Fatalf("job %+v", ended)
	}
}

// Another pod's records are read again only while one this registry remembers is running, and a record it never
// loaded is not adopted: its id may be this pod's next.
func TestJobsReadAgainOnlyARunningRecordTheyRemember(t *testing.T) {
	store := newJobRecords()
	store.records[7] = *recordOf(pages.Job{ID: 7, Action: "reconcile", Unit: "gw", Identity: "x",
		Started: time.Now(), State: "succeeded", Owner: "other-pod"}, nil)
	inputs, _ := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	store.mu.Lock()
	store.records[8] = *recordOf(pages.Job{ID: 8, Action: "reconcile", Unit: "gw2", Identity: "x",
		Started: time.Now(), State: "running", Owner: "other-pod"}, nil)
	store.mu.Unlock()
	if _, known := jobs.Get(context.Background(), 8); known {
		t.Fatal("a record this registry never loaded was adopted")
	}
	if store.loads != 1 {
		t.Fatalf("the store was read %d times with no remembered job running", store.loads)
	}

	store = newJobRecords()
	store.alive["other-pod"] = true
	store.records[7] = *recordOf(pages.Job{ID: 7, Action: "reconcile", Unit: "gw", Identity: "x",
		Started: time.Now(), State: "running", Owner: "other-pod"}, nil)
	inputs, _ = jobInputs(store)
	jobs = NewJobs(context.Background(), inputs)
	store.mu.Lock()
	store.records[7] = *recordOf(pages.Job{ID: 7, Action: "reconcile", Unit: "gw", Identity: "x",
		Started: time.Now(), State: "running", Owner: "other-pod", Lines: []string{"grew"}}, nil)
	store.mu.Unlock()
	if grown, _ := jobs.Get(context.Background(), 7); len(grown.Lines) != 1 {
		t.Fatalf("a remembered running record was not read again: %+v", grown)
	}
}

// Draining stops new work and waits for what is running; a job left running is the next pod's to interrupt.
func TestJobsDrainWaitsAndRefusesNewWork(t *testing.T) {
	store := newJobRecords()
	inputs, _ := jobInputs(store)
	inputs.Now = func() time.Time { return time.Now() }
	jobs := NewJobs(context.Background(), inputs)
	release := make(chan struct{})
	if _, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil,
		func(context.Context, func(string)) (string, error) {
			<-release
			return "", nil
		}); err != nil {
		t.Fatal(err)
	}
	if jobs.Drain(20 * time.Millisecond) {
		t.Fatal("draining finished with a job still running")
	}
	if _, err := jobs.Start(context.Background(), "suspend", "gw2", "sam@swhurl.com", nil,
		func(context.Context, func(string)) (string, error) { return "", nil }); err == nil ||
		!strings.Contains(err.Error(), "restarting") {
		t.Fatalf("a new job while draining: %v", err)
	}
	close(release)
	if !jobs.Drain(time.Second) {
		t.Fatal("draining did not finish after the job did")
	}
}

// A store that cannot be read, written or asked about its pods never fails a job.
func TestJobsSurviveAnUnusableStore(t *testing.T) {
	store := newJobRecords()
	store.loadErr, store.saveErr = errors.New("no configmap"), errors.New("no configmap")
	inputs, _ := jobInputs(store)
	inputs.Owner = "gone"
	jobs := NewJobs(context.Background(), inputs)
	if len(jobs.Recent(context.Background())) != 0 {
		t.Fatal("an unreadable store is not no records")
	}
	if _, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil,
		func(_ context.Context, line func(string)) (string, error) {
			line("done")
			return "", nil
		}); err != nil {
		t.Fatal(err)
	}
	if ended := await(t, jobs, 1, "succeeded"); ended.Lines[0] != "done" {
		t.Fatalf("job %+v", ended)
	}
}

// Every line a job reports is redacted on the way in, so a secret is in neither the page nor the record.
func TestJobsRedactEveryLine(t *testing.T) {
	store := newJobRecords()
	inputs, _ := jobInputs(store)
	inputs.Redact = func(text string) string { return strings.ReplaceAll(text, "tok-123", "<redacted>") }
	jobs := NewJobs(context.Background(), inputs)
	if _, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil,
		func(_ context.Context, line func(string)) (string, error) {
			line("fetched with tok-123")
			return "", nil
		}); err != nil {
		t.Fatal(err)
	}
	ended := await(t, jobs, 1, "succeeded")
	if ended.Lines[0] != "fetched with <redacted>" || strings.Contains(store.kept(t, 1).Lines[0], "tok-123") {
		t.Fatalf("lines %q", ended.Lines)
	}
}

// A job's lines are capped as it reports them, not only when its record is written.
func TestJobsCapEveryLine(t *testing.T) {
	store := newJobRecords()
	inputs, _ := jobInputs(store)
	jobs := NewJobs(context.Background(), inputs)
	long := strings.Repeat("x", jobLineChars+50)
	if _, err := jobs.Start(context.Background(), "reconcile", "gw", "sam@swhurl.com", nil,
		func(_ context.Context, line func(string)) (string, error) {
			line(long)
			return "", nil
		}); err != nil {
		t.Fatal(err)
	}
	if ended := await(t, jobs, 1, "succeeded"); len([]rune(ended.Lines[0])) != jobLineChars {
		t.Fatalf("a line of %d characters", len([]rune(ended.Lines[0])))
	}
}

// newAppCatalogue is the typed stack catalogue a stored new-app record is read against.
func newAppCatalogue() pages.StackCatalogue {
	return pages.StackCatalogue{Stacks: []pages.StackInfo{{Name: "typescript"}},
		Types: []pages.AppType{{Key: "web-app", Title: "Web app", Stacks: []string{"typescript"},
			Exposure: "authenticated-web", Kind: "web",
			Answers: []pages.NamedValue{{Name: "kind", Value: "web"}}}}}
}

// A new app's choices survive the JSON a pod keeps: the job's stored document reads back as the typed record, and a
// record written before the version is kept as job metadata but refused to finish, never translated.
func TestANewAppsChoicesSurviveTheStoredJob(t *testing.T) {
	chosen, err := pages.NewAppChoose(map[string][]string{"name": {"shop-web"}, "type": {"web-app"},
		"stack": {"typescript"}, "team": {"shop"}, "calls": {"demo-api"}},
		newAppCatalogue(), map[string]pages.TeamInfo{"shop": {}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	stored := recordOf(pages.Job{ID: 4, Action: pages.NewAppJob, Unit: "shop-web/staging", Identity: "sam@swhurl.com",
		Started: time.Now(), State: "failed", Resume: chosen.Record}, nil)
	job, ok := decodeJob(*stored)
	if !ok {
		t.Fatal("the stored job does not decode")
	}
	kept, err := pages.NewAppFromRecord(job.Resume, newAppCatalogue())
	if err != nil {
		t.Fatalf("the stored choices do not resume: %v", err)
	}
	if kept.Name != "shop-web" || kept.Team != "shop" || kept.Exposure != "authenticated-web" ||
		!slices.Equal(kept.Calls, []string{"demo-api"}) {
		t.Fatalf("resumed choices = %+v", kept)
	}

	legacy := recordOf(pages.Job{ID: 5, Action: pages.NewAppJob, Unit: "demo/staging", Identity: "sam@swhurl.com",
		Started: time.Now(), State: "failed", Lines: []string{"Rendering the template"},
		Resume: map[string]any{"kind": "new-app", "name": "demo", "stack": "typescript", "description": "",
			"type": "web-app", "answers": map[string]any{"kind": "web"}, "extra": []any{"team=shop"}}}, nil)
	old, ok := decodeJob(*legacy)
	if !ok {
		t.Fatal("the stored legacy job does not decode")
	}
	if old.Unit != "demo/staging" || !slices.Equal(old.Lines, []string{"Rendering the template"}) ||
		old.Resume["name"] != "demo" {
		t.Fatalf("the legacy job's metadata was not kept: %+v", old)
	}
	if _, err := pages.NewAppFromRecord(old.Resume, newAppCatalogue()); err == nil ||
		!strings.Contains(err.Error(), "states no version") {
		t.Fatalf("a legacy record resumed: %v", err)
	}
}

// Work keeps the operation the HTTP edge resolved, rather than a name to look up again.
func TestChangeWorkCarriesResolvedOperation(t *testing.T) {
	operation, ok := ChangeNamed("scale")
	if !ok {
		t.Fatal("scale is not declared")
	}
	operation.Title = "the resolved review"
	proposal := ChangeProposal{Operation: operation, Identity: "operator@example.test", Repository: "owner/repo",
		Address: "channel input\n", Request: Request{App: "web", Env: "staging"}}
	refusal := errors.New("publication refused")
	for _, outcome := range []struct {
		name, link string
		err        error
	}{{name: "opened", link: "https://github.com/owner/repo/pull/7"}, {name: "refused", err: refusal}} {
		t.Run(outcome.name, func(t *testing.T) {
			var lines []string
			called := false
			work := ChangeWork(proposal, func(ctx context.Context, got ChangeProposal, line func(string)) (string, error) {
				called = true
				if ctx != t.Context() || got.Operation.Title != operation.Title || got.Operation.ID != "scale" ||
					!slices.Equal(got.Operation.Operations, operation.Operations) || got.Identity != proposal.Identity ||
					got.Repository != proposal.Repository || got.Address != proposal.Address ||
					got.Request.App != "web" || got.Request.Env != "staging" {
					t.Fatalf("proposal changed: %+v", got)
				}
				line("Opening review")
				return outcome.link, outcome.err
			})
			link, err := work(t.Context(), func(line string) { lines = append(lines, line) })
			if !called || link != outcome.link || !errors.Is(err, outcome.err) || !slices.Equal(lines, []string{"Opening review"}) {
				t.Fatalf("work returned %q, %v; called %v, lines %v", link, err, called, lines)
			}
		})
	}
}
