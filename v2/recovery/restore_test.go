package recovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samclement/swhurl-platform/v2/adapters/kube"
	"github.com/samclement/swhurl-platform/v2/kernel"
	"github.com/samclement/swhurl-platform/v2/observe"
	"github.com/samclement/swhurl-platform/v2/recovery/rules"
)

// readFixture is one document the restore is given, from the kernel's own fixtures.
func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := "../testdata/" + name
	if name == "profile.json" {
		path = "../profile.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// revision is the commit the egress allocation records.
const revision = "0123456789abcdef0123456789abcdef01234567"

// allocationOf is the egress allocation that gives the fixture instance its own proxy port.
func allocationOf() []byte {
	return []byte(`{"kind":"v2-egress","version":1,"revision":"` + revision + `","instances":[
		{"application":"demo-orders","environment":"staging","port":30102,
		 "grants":["swhurl-platform-backups-110927251694.s3.eu-west-2.amazonaws.com:443"]}]}`)
}

// restoreTarget is the target the compiled fixture documents derive: the app's own objects.
func restoreTarget() observe.Target {
	namespace := "demo-orders-staging"
	return observe.Target{
		Namespace: namespace,
		Unit: observe.Ref{APIVersion: "kustomize.toolkit.fluxcd.io/v1", Kind: "Kustomization",
			Namespace: "flux-system", Name: "app-" + namespace},
		Release:  observe.Ref{APIVersion: "helm.toolkit.fluxcd.io/v2", Kind: "HelmRelease", Namespace: namespace, Name: "demo-orders"},
		Workload: observe.Ref{APIVersion: "apps/v1", Kind: "Deployment", Namespace: namespace, Name: "demo-orders"},
		Pods:     observe.Ref{APIVersion: "v1", Kind: "Pod", Namespace: namespace},
		Selector: "app.kubernetes.io/name=demo-orders", Container: "main", Replicas: 1,
		Backup: &observe.BackupTarget{
			CronJob:  observe.Ref{APIVersion: "batch/v1", Kind: "CronJob", Namespace: namespace, Name: "demo-orders-backup"},
			Pods:     observe.Ref{APIVersion: "v1", Kind: "Pod", Namespace: namespace},
			Selector: "platform.swhurl.com/backup=true,!" + kernel.RestoreLabel, Schedule: "35 3 * * *",
		},
	}
}

// readyPlan is what the restore command hands the use case after the bucket answered: an archive within its
// threshold whose metadata names this instance with both checksums and a table count.
func readyPlan(t *testing.T) rules.RestorePlan {
	t.Helper()
	plan := rules.RestoreOf(rules.RestoreInput{
		Namespace: "demo-orders-staging", Application: "demo-orders",
		Archive: rules.ArchiveReport{State: rules.BackupCurrent, Bucket: "backups",
			Prefix: "app-sqlite/demo-orders-staging/", Newest: "app-sqlite/demo-orders-staging/sqlite-20261026T082103Z.db.age",
			LastModified: "2026-10-26T08:21:10Z", Age: time.Hour, MaxAge: 26 * time.Hour},
		Metadata: &rules.ArchiveMetadata{SHA256: strings.Repeat("a", 64), PlainSHA256: strings.Repeat("b", 64),
			Tables: 2, Source: "demo-orders-staging/demo-orders"},
	})
	if !plan.Ready() {
		t.Fatalf("the fixture plan is %s/%s", plan.State, plan.Reason)
	}
	return plan
}

// inputs is one restore's inputs over the fixture records and a fake cluster.
func restoreInputs(t *testing.T, cluster *fakeCluster) RestoreInputs {
	t.Helper()
	started := time.Date(2026, 10, 27, 3, 4, 5, 0, time.UTC)
	clock := &clock{now: started}
	return RestoreInputs{
		Instance: readFixture(t, "sqlite.json"), Release: readFixture(t, "r43.json"),
		Profile: readFixture(t, "profile.json"), Egress: allocationOf(),
		Plan: readyPlan(t), Target: restoreTarget(),
		AgeIdentity: "AGE-SECRET-KEY-1" + strings.Repeat("Q", 58),
		ReadURL:     "https://backups.s3.eu-west-2.amazonaws.com/archive?X-Amz-Signature=0123",
		Cluster:     Cluster{Reader: cluster, Writer: cluster},
		Sleep:       clock.sleep, Now: clock.nowFunc,
	}
}

// clock is a test's own time: a sleep moves it forward, so a bounded wait ends without real waiting.
type clock struct{ now time.Time }

func (c *clock) sleep(d time.Duration) { c.now = c.now.Add(d) }
func (c *clock) nowFunc() time.Time    { return c.now }

// fakeCluster answers the five reads a restore makes and records every call in order. It is deliberately
// stateful: a patch changes the replica count that the next read answers, and creating the Job is what makes
// its pod findable, as the API server's controller would.
type fakeCluster struct {
	events   []string
	failOn   string // the event prefix that fails, and what it answers
	failErr  error
	replicas int32
	// neverAvailable reproduces a rollout that never finishes: the Deployment stays unavailable however long
	// the restore waits.
	neverAvailable bool
	// podsStay reproduces a pod that outlives its Job: nothing may then scale the app back up.
	podsStay bool
	// jobReadFailures makes the next Job reads fail, as a transient API error does during a wait.
	jobReadFailures int
	// cancelOn cancels the run's own context when the named event happens, so a test can show what the undo
	// runs on.
	cancelOn string
	cancel   context.CancelFunc
	// releaseSuspended and backupSuspended are the HelmRelease's and the CronJob's state as the cluster holds
	// them: a release or a schedule the operator suspended.
	releaseSuspended bool
	backupSuspended  bool
	// backupActive is how many more CronJob reads state an active run: a backup that was already writing.
	backupActive int
	available    int32
	jobStates    []string
	restorePods  int
	appPods      int
	log          string
}

func (f *fakeCluster) record(ctx context.Context, event string) error {
	// A request whose context is already done never reached the server, so it is not recorded: that is what
	// lets a test tell the undo's own context from a dead one.
	if err := ctx.Err(); err != nil {
		return err
	}
	f.events = append(f.events, event)
	if f.cancelOn != "" && strings.HasPrefix(event, f.cancelOn) && f.cancel != nil {
		f.cancel()
	}
	if f.failOn != "" && strings.HasPrefix(event, f.failOn) {
		if f.failErr == nil {
			return errors.New("failed: write: status")
		}
		return f.failErr
	}
	return nil
}

func (f *fakeCluster) Read(ctx context.Context, ref observe.Ref) (observe.Read, error) {
	if err := f.record(ctx, "read:"+ref.Kind); err != nil {
		return observe.Read{}, err
	}
	if ref.Kind == "Job" && f.jobReadFailures > 0 {
		f.jobReadFailures--
		return observe.Read{}, errors.New("failed: read: status")
	}
	switch ref.Kind {
	case "Deployment":
		available := f.replicas
		if f.available != 0 {
			available = f.available
		}
		if f.neverAvailable {
			available = 0
		}
		document := fmt.Sprintf(`{"metadata":{"generation":2},"spec":{"replicas":%d},`+
			`"status":{"observedGeneration":2,"availableReplicas":%d}}`, f.replicas, available)
		return observe.Read{Ref: ref, Status: observe.Present, Object: []byte(document)}, nil
	case "HelmRelease":
		return observe.Read{Ref: ref, Status: observe.Present,
			Object: []byte(fmt.Sprintf(`{"spec":{"suspend":%v}}`, f.releaseSuspended))}, nil
	case "CronJob":
		active := "[]"
		if f.backupActive > 0 {
			f.backupActive--
			active = `[{"name":"demo-orders-backup-1"}]`
		}
		return observe.Read{Ref: ref, Status: observe.Present,
			Object: []byte(fmt.Sprintf(`{"spec":{"suspend":%v},"status":{"active":%s}}`, f.backupSuspended, active))}, nil
	case "Job":
		state := f.nextJobState()
		return observe.Read{Ref: ref, Status: observe.Present, Object: []byte(`{"status":{"conditions":[{"type":"` +
			state + `","status":"True"}]}}`)}, nil
	}
	return observe.Read{Ref: ref, Status: observe.Absent, Reason: observe.ReasonNotFound}, nil
}

// nextJobState is the next state the Job reports, the last one repeating.
func (f *fakeCluster) nextJobState() string {
	if len(f.jobStates) == 0 {
		return "Complete"
	}
	state := f.jobStates[0]
	if len(f.jobStates) > 1 {
		f.jobStates = f.jobStates[1:]
	}
	return state
}

func (f *fakeCluster) List(ctx context.Context, ref observe.Ref, selector string) (observe.List, error) {
	if err := f.record(ctx, "list:"+selector); err != nil {
		return observe.List{}, err
	}
	switch {
	case selector == kernel.RestoreLabel:
		return observe.List{Ref: ref, Status: observe.Present, Items: pods(f.restorePods)}, nil
	case strings.HasPrefix(selector, kernel.RestoreLabel+"="):
		// The log's pod: it exists once the Job does, and stays when the fake was told the pod outlives it.
		if f.podsStay {
			return observe.List{Ref: ref, Status: observe.Present, Items: pods(1)}, nil
		}
		for _, event := range f.events {
			if strings.HasPrefix(event, "create:Job") && !f.deleted("Job") {
				return observe.List{Ref: ref, Status: observe.Present, Items: pods(1)}, nil
			}
		}
		return observe.List{Ref: ref, Status: observe.Present, Items: pods(0)}, nil
	}
	return observe.List{Ref: ref, Status: observe.Present, Items: pods(f.appPods)}, nil
}

// Restore never reads across namespaces; fail loudly if it begins to do so.
func (f *fakeCluster) ListAllNamespaces(context.Context, observe.Ref, string) (observe.List, error) {
	return observe.List{}, errors.New("unexpected all-namespaces read during restore")
}

func (f *fakeCluster) ListNamespace(context.Context, observe.Ref) (observe.List, error) {
	return observe.List{}, errors.New("unexpected namespace read during restore")
}

// deleted is whether this run has already deleted one kind.
func (f *fakeCluster) deleted(kind string) bool {
	created, removed := 0, 0
	for _, event := range f.events {
		if strings.HasPrefix(event, "create:"+kind) {
			created++
		}
		if strings.HasPrefix(event, "delete:"+kind) {
			removed++
		}
	}
	return removed >= created
}

func (f *fakeCluster) Patch(ctx context.Context, ref observe.Ref, patch []byte) error {
	if err := f.record(ctx, "patch:"+ref.Kind+":"+string(patch)); err != nil {
		return err
	}
	var change struct {
		Spec struct {
			Replicas *int32 `json:"replicas"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(patch, &change); err == nil && change.Spec.Replicas != nil {
		f.replicas = *change.Spec.Replicas
	}
	return nil
}

func (f *fakeCluster) Create(ctx context.Context, ref observe.Ref, _ []byte) error {
	return f.record(ctx, "create:"+ref.Kind+":"+ref.Name)
}

func (f *fakeCluster) Delete(ctx context.Context, ref observe.Ref) error {
	return f.record(ctx, "delete:"+ref.Kind+":"+ref.Name)
}

func (f *fakeCluster) Logs(ctx context.Context, ref observe.Ref, _ int64) (string, error) {
	if err := f.record(ctx, "logs:"+ref.Name); err != nil {
		return "", err
	}
	return f.log, nil
}

// pods is n listed pods, cheaply: only their names are read.
func pods(n int) [][]byte {
	items := make([][]byte, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, []byte(`{"metadata":{"name":"pod-`+strconv.Itoa(i)+`"}}`))
	}
	return items
}

// Restore order, once: claim, suspend, drain, stop, wait, job, wait, log, delete, delete, scale back, resume, wait.
func TestRestorePerformsTheSequence(t *testing.T) {
	cluster := &fakeCluster{replicas: 1, log: "[OK] Restored the archive into /data/app.db (2 tables, integrity ok)\n"}
	inputs := restoreInputs(t, cluster)
	outcome, err := Restore(context.Background(), inputs)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.State != RestoreRestored || outcome.App.State != AppRunning || !outcome.App.Available ||
		outcome.App.Replicas != 1 || outcome.Reason != "" {
		t.Fatalf("outcome %+v", outcome)
	}
	if outcome.Job.State != JobComplete || !strings.Contains(outcome.Job.Log, "2 tables") ||
		outcome.Job.LogReason != "" {
		t.Fatalf("the job's evidence: %+v", outcome.Job)
	}
	var names []string
	for _, step := range outcome.Steps {
		names = append(names, step.Name)
	}
	if got, want := strings.Join(names, " "), "claim suspend backup-suspend backup-drain scale-down pods-gone job "+
		"job-finished log job-result delete-job delete-secret backup-resume scale-up resume available"; got != want {
		t.Fatalf("steps\n%s\nwant\n%s", got, want)
	}
	for i, step := range outcome.Steps {
		if step.Outcome != StepDone {
			t.Fatalf("step %d (%s) is %s: %s", i, step.Name, step.Outcome, step.Detail)
		}
	}
	// The order is the safety contract: suspend before stopping, and resume only after scaling back.
	for _, pair := range [][2]string{
		{"create:Secret:", "patch:HelmRelease:{\"spec\":{\"suspend\":true}}"},
		{"patch:HelmRelease:{\"spec\":{\"suspend\":true}}", "patch:CronJob:{\"spec\":{\"suspend\":true}}"},
		{"patch:CronJob:{\"spec\":{\"suspend\":true}}", "patch:Deployment:{\"spec\":{\"replicas\":0}}"},
		{"delete:Secret:", "patch:CronJob:{\"spec\":{\"suspend\":false}}"},
		{"patch:CronJob:{\"spec\":{\"suspend\":false}}", "patch:Deployment:{\"spec\":{\"replicas\":1}}"},
		{"create:Secret:", "create:Job:"},
		{"delete:Job:", "delete:Secret:"},
		{"patch:Deployment:{\"spec\":{\"replicas\":1}}", "patch:HelmRelease:{\"spec\":{\"suspend\":false}}"},
	} {
		first, second := indexOf(cluster.events, pair[0]), indexOf(cluster.events, pair[1])
		if first < 0 || second < 0 || first > second {
			t.Fatalf("%s must come before %s:\n%s", pair[0], pair[1], strings.Join(cluster.events, "\n"))
		}
	}
	if !strings.Contains(outcome.Job.Name, "demo-orders-restore-") {
		t.Fatalf("the Job's name is %q", outcome.Job.Name)
	}
}

// indexOf is the first event with this prefix, or -1.
func indexOf(events []string, prefix string) int {
	for i, event := range events {
		if strings.HasPrefix(event, prefix) {
			return i
		}
	}
	return -1
}

// timedOut is a write whose answer never came: the server may have applied it.
var timedOut = &kube.Error{Code: kube.Failed, Subject: "write", Reason: observe.ReasonTimedOut}

// Every failure from the first change onward puts the app back, and a failure before the first change is a
// refusal with nothing written.
func TestRestoreUndoesAndRefuses(t *testing.T) {
	for _, tt := range []struct {
		name     string
		prepare  func(*fakeCluster)
		want     []string // the steps recorded after the failing one
		appState string
		reason   string
		// replicas is the live count the run leaves the Deployment at: 1 when it was put back, 0 when a pod
		// that may still hold the claim stopped it.
		replicas  int32
		suspended bool
		// backupSuspended is whether the run leaves the backup schedule suspended: the undo stops before
		// putting it back while a restore pod may still hold the claim.
		backupSuspended bool
	}{
		// A suspend whose answer never came may have been applied, so the undo puts it back all the same.
		{"the release's suspend has no answer", func(f *fakeCluster) {
			f.failOn, f.failErr = `patch:HelmRelease:{"spec":{"suspend":true}}`, timedOut
		}, []string{"delete-secret", "resume"}, AppUnknown, "suspend", 1, false, false},
		{"the schedule's suspend has no answer", func(f *fakeCluster) {
			f.failOn, f.failErr = `patch:CronJob:{"spec":{"suspend":true}}`, timedOut
		}, []string{"delete-secret", "backup-resume", "resume"}, AppUnknown, "backup-suspend", 1, false, false},
		{"the schedule cannot be read", func(f *fakeCluster) { f.failOn = "read:CronJob" },
			[]string{"delete-secret", "resume"}, AppUnknown, "backup-suspend", 1, false, false},
		{"app pods do not stop", func(f *fakeCluster) { f.appPods = 1 }, []string{"delete-secret", "backup-resume", "scale-up", "resume"}, AppUnknown, "pods-gone", 1, false, false},
		{"a backup run does not finish", func(f *fakeCluster) { f.backupActive = 1000 },
			[]string{"delete-secret", "backup-resume", "resume"}, AppUnknown, "backup-drain", 1, false, false},
		// Once the Job may have run, the app comes back only on evidence the database is in place: the job's
		// own line in its log. Without it the app, its release and its schedule stay stopped.
		{"job is refused", func(f *fakeCluster) {
			f.failOn, f.failErr = "create:Job", &kube.Error{Code: kube.Failed, Subject: "write", Reason: observe.ReasonStatus}
		}, []string{"delete-job", "delete-secret", "backup-resume", "scale-up", "resume"}, AppUnknown, "job", 1, false, false},
		{"job create has no answer", func(f *fakeCluster) { f.failOn, f.failErr = "create:Job", timedOut },
			[]string{"delete-job", "delete-secret", "database"}, AppStopped, "job", 0, true, true},
		{"job fails with the database in place", func(f *fakeCluster) {
			f.jobStates, f.log = []string{"Running", "Failed"}, "[ERROR] 3 tables, expected 2\n"+databaseInPlace+"\n"
		}, []string{"delete-job", "delete-secret", "backup-resume", "scale-up", "resume"}, AppUnknown, "job-result", 1, false, false},
		{"job fails without saying the database is in place", func(f *fakeCluster) { f.jobStates = []string{"Running", "Failed"} },
			[]string{"delete-job", "delete-secret", "database"}, AppStopped, "job-result", 0, true, true},
		{"job fails and its log cannot be read", func(f *fakeCluster) {
			f.jobStates, f.failOn, f.log = []string{"Failed"}, "logs:", databaseInPlace+"\n"
		}, []string{"delete-job", "delete-secret", "database"}, AppStopped, "job-result", 0, true, true},
		{"job times out", func(f *fakeCluster) { f.jobStates = []string{"Running"} },
			[]string{"log", "delete-job", "delete-secret", "database"}, AppStopped, "job-finished", 0, true, true},
		{"job cannot be deleted", func(f *fakeCluster) { f.failOn = "delete:Job" },
			[]string{"delete-job", "delete-secret"}, AppStopped, "delete-job", 0, true, true},
		{"the restore pod outlives its Job", func(f *fakeCluster) { f.podsStay = true },
			[]string{"delete-job", "delete-secret"}, AppStopped, "delete-job", 0, true, true},
		{"the app does not scale back", func(f *fakeCluster) { f.failOn = "patch:Deployment:{\"spec\":{\"replicas\":1}}" },
			[]string{"scale-up", "resume"}, AppStopped, "scale-up", 0, false, false},
		{"the release does not resume", func(f *fakeCluster) { f.failOn = "patch:HelmRelease:{\"spec\":{\"suspend\":false}}" },
			[]string{"resume"}, AppStopped, "resume", 1, true, false},
		{"the app does not come back", func(f *fakeCluster) { f.neverAvailable = true },
			nil, AppUnknown, "available", 1, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cluster := &fakeCluster{replicas: 1, log: "[OK] Restored\n"}
			tt.prepare(cluster)
			outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
			if err == nil {
				t.Fatal("a failed restore returned no error")
			}
			var refusal *Refusal
			if errors.As(err, &refusal) {
				t.Fatalf("a failure part-way was reported as a refusal: %v", err)
			}
			if outcome.State != RestoreFailed || outcome.App.State != tt.appState || outcome.Reason != tt.reason {
				t.Fatalf("outcome %+v, want state %s reason %s", outcome, tt.appState, tt.reason)
			}
			// Everything after the first failed step is the undo, recorded whether it succeeded or not.
			var names []string
			failed := false
			for _, step := range outcome.Steps {
				if failed {
					names = append(names, step.Name)
				}
				if step.Outcome == StepFailed && !failed {
					failed = true
				}
			}
			if !failed || !sameSteps(names, tt.want) {
				t.Fatalf("after the failure the run did %v, want %v\n%+v", names, tt.want, outcome.Steps)
			}
			// The live count, not the outcome's copy of the target: a run that could not put the app back must
			// leave it where it is and say so.
			if cluster.replicas != tt.replicas || outcome.App.Suspended != tt.suspended ||
				outcome.BackupSuspended != tt.backupSuspended {
				t.Fatalf("the app is at %d replicas, suspended %v, backup suspended %v; want %d/%v/%v",
					cluster.replicas, outcome.App.Suspended, outcome.BackupSuspended, tt.replicas, tt.suspended,
					tt.backupSuspended)
			}
		})
	}
}

// sameSteps is whether two step lists are the same, in order.
func sameSteps(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// Nothing changed is a refusal: a plan that is not ready, a restore already running, or an app that is not
// there. Each is reported by type, and no call is made that could change anything.
func TestRestoreRefusesBeforeChangingAnything(t *testing.T) {
	stale := readyPlan(t)
	stale.State, stale.Reason = rules.RestoreStale, rules.ReasonNotRestorableStale
	noDeployment := func(f *fakeCluster) { f.failOn = "read:Deployment" }
	for _, tt := range []struct {
		name    string
		plan    rules.RestorePlan
		prepare func(*fakeCluster)
	}{
		{"plan not ready", stale, nil},
		{"restore in progress", readyPlan(t), func(f *fakeCluster) { f.restorePods = 1 }},
		{"deployment unreadable", readyPlan(t), noDeployment},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cluster := &fakeCluster{replicas: 1}
			if tt.prepare != nil {
				tt.prepare(cluster)
			}
			inputs := restoreInputs(t, cluster)
			inputs.Plan = tt.plan
			_, err := Restore(context.Background(), inputs)
			var refusal *Refusal
			if !errors.As(err, &refusal) {
				t.Fatalf("error %v is not a refusal", err)
			}
			for _, event := range cluster.events {
				if strings.HasPrefix(event, "patch:") || strings.HasPrefix(event, "create:") ||
					strings.HasPrefix(event, "delete:") {
					t.Fatalf("a refused restore changed something: %s", event)
				}
			}
		})
	}
}

// The pod's log is evidence, not the decision: an unreadable log does not fail a restore that completed.
func TestRestoreReadsTheLogAsEvidence(t *testing.T) {
	cluster := &fakeCluster{replicas: 1, log: "[OK] Restored the archive\n"}
	outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil || outcome.Job.Log == "" {
		t.Fatalf("log %q, %v", outcome.Job.Log, err)
	}

	cluster = &fakeCluster{replicas: 1, failOn: "logs:"}
	unreadable, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil || unreadable.State != RestoreRestored {
		t.Fatalf("an unreadable log failed a restore: %+v %v", unreadable, err)
	}
	logged := stepNamed(unreadable.Steps, "log")
	if logged.Outcome != StepNotRead || logged.Detail == "" || unreadable.Job.LogReason == "" {
		t.Fatalf("the log step is %+v, reason %q", logged, unreadable.Job.LogReason)
	}
}

// stepNamed is one recorded step by name.
func stepNamed(steps []RestoreStep, name string) RestoreStep {
	for _, step := range steps {
		if step.Name == name {
			return step
		}
	}
	return RestoreStep{}
}

// One failed read during a wait is retried: a refused request is not evidence that the work stopped, and the
// restore still completes. Three in a row are the wait's answer, and the run then unwinds.
func TestRestoreRetriesATransientRead(t *testing.T) {
	// Two, and three, are stated rather than derived from maxReadFailures: a test that reads the constant
	// cannot catch the constant changing.
	cluster := &fakeCluster{replicas: 1, jobReadFailures: 2, jobStates: []string{"Running", "Complete"}}
	outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil || outcome.State != RestoreRestored || outcome.Job.State != JobComplete {
		t.Fatalf("a transient read error failed the restore: %+v %v", outcome, err)
	}

	cluster = &fakeCluster{replicas: 1, jobReadFailures: 3}
	outcome, err = Restore(context.Background(), restoreInputs(t, cluster))
	if err == nil || outcome.State != RestoreFailed || outcome.Reason != "job-finished" {
		t.Fatalf("reads that keep failing did not fail the step: %+v %v", outcome, err)
	}
}

// An app that was stopped before the run stays stopped: the restore returns it to what it was, and that is
// not "running".
func TestRestoreOfAStoppedAppReportsStopped(t *testing.T) {
	cluster := &fakeCluster{replicas: 0}
	outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil {
		t.Fatal(err)
	}
	if outcome.State != RestoreRestored || outcome.App.State != AppStopped || outcome.App.Available ||
		outcome.App.Replicas != 0 {
		t.Fatalf("the app block is %+v", outcome.App)
	}
}

// The undo runs on a context of its own: a run whose own context died must still put the app back. The fake
// refuses any request whose context is done, so the deletes and patches below only happen on a live context.
func TestRestoreUnwindsOnItsOwnContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cluster := &fakeCluster{replicas: 1, cancelOn: `patch:Deployment:{"spec":{"replicas":0}}`, cancel: cancel}
	outcome, err := Restore(ctx, restoreInputs(t, cluster))
	if err == nil {
		t.Fatal("a run whose context was cancelled returned no error")
	}
	if outcome.State != RestoreFailed {
		t.Fatalf("outcome %+v", outcome)
	}
	for _, event := range []string{"delete:Secret:", `patch:Deployment:{"spec":{"replicas":1}}`,
		`patch:HelmRelease:{"spec":{"suspend":false}}`} {
		if indexOf(cluster.events, event) < 0 {
			t.Fatalf("%s did not run on the undo's own context:\n%s", event, strings.Join(cluster.events, "\n"))
		}
	}
}

// A schedule the operator had already suspended stays suspended: the run does not resume a schedule it did not
// stop, and it does not claim to have left one behind.
func TestRestoreLeavesAnAlreadySuspendedBackupAlone(t *testing.T) {
	cluster := &fakeCluster{replicas: 1, backupSuspended: true}
	outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil {
		t.Fatal(err)
	}
	if outcome.State != RestoreRestored || outcome.BackupSuspended {
		t.Fatalf("outcome %+v", outcome)
	}
	if indexOf(cluster.events, `patch:CronJob:{"spec":{"suspend":false}}`) >= 0 {
		t.Fatal("it resumed a schedule the operator had suspended")
	}
	if stepNamed(outcome.Steps, "backup-resume").Outcome != StepDone {
		t.Fatalf("the schedule's own state is not recorded: %+v", outcome.Steps)
	}
}

// A release the operator had already suspended stays suspended, whether the run completes or unwinds: the run
// does not resume a release it did not stop, and it does not claim to have left one behind.
func TestRestoreLeavesAnAlreadySuspendedReleaseAlone(t *testing.T) {
	for _, failOn := range []string{"", `patch:Deployment:{"spec":{"replicas":0}}`} {
		t.Run("fail on "+failOn, func(t *testing.T) {
			cluster := &fakeCluster{replicas: 1, releaseSuspended: true, failOn: failOn}
			outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
			if (err != nil) != (failOn != "") || outcome.App.Suspended {
				t.Fatalf("outcome %+v %v", outcome, err)
			}
			if indexOf(cluster.events, `patch:HelmRelease:{"spec":{"suspend":false}}`) >= 0 {
				t.Fatal("it resumed a release the operator had suspended")
			}
			if stepNamed(outcome.Steps, "resume").Outcome != StepDone {
				t.Fatalf("the release's own state is not recorded: %+v", outcome.Steps)
			}
		})
	}
}

// An instance that renders no backup has no archive to restore, and the run refuses before it changes anything.
func TestRestoreRefusesAnInstanceWithNoBackup(t *testing.T) {
	cluster := &fakeCluster{replicas: 1}
	inputs := restoreInputs(t, cluster)
	inputs.Target.Backup = nil
	_, err := Restore(context.Background(), inputs)
	var refusal *Refusal
	if !errors.As(err, &refusal) || refusal.Reason != "no_backup" {
		t.Fatalf("error %v is not a no-backup refusal", err)
	}
	for _, event := range cluster.events {
		if strings.HasPrefix(event, "patch:") || strings.HasPrefix(event, "create:") ||
			strings.HasPrefix(event, "delete:") {
			t.Fatalf("a refused restore changed something: %s", event)
		}
	}
}

// The claim comes before any change. A claim the server refused — another run's Secret, most often — is a
// refusal, and one whose answer never came is a failure; neither changes or deletes anything, because the
// Secret may be another run's.
func TestRestoreClaimsTheInstanceFirst(t *testing.T) {
	for _, tt := range []struct {
		name    string
		reason  string
		refused bool
	}{
		{"the claim is held", observe.ReasonStatus, true},
		{"the claim's answer never came", observe.ReasonTimedOut, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cluster := &fakeCluster{replicas: 1, failOn: "create:Secret",
				failErr: &kube.Error{Code: kube.Failed, Subject: "write", Reason: tt.reason}}
			outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
			var refusal *Refusal
			if errors.As(err, &refusal) != tt.refused {
				t.Fatalf("error %v: refused %v, want %v", err, !tt.refused, tt.refused)
			}
			if tt.refused && (refusal.Subject != "restore.claim" || len(outcome.Steps) != 0) {
				t.Fatalf("refusal %+v, steps %+v", refusal, outcome.Steps)
			}
			if !tt.refused && (outcome.State != RestoreFailed || outcome.Reason != "claim" || len(outcome.Steps) != 1 ||
				outcome.App.State != AppUnknown) {
				t.Fatalf("outcome %+v", outcome)
			}
			for _, event := range cluster.events {
				if strings.HasPrefix(event, "patch:") || strings.HasPrefix(event, "delete:") ||
					strings.HasPrefix(event, "create:") && !strings.HasPrefix(event, "create:Secret:") {
					t.Fatalf("a run without the claim changed something: %s", event)
				}
			}
		})
	}
}

// A backup already running when the schedule is suspended is waited out before the app is stopped: the
// suspension stops new runs, not one copying the database.
func TestRestoreDrainsARunningBackup(t *testing.T) {
	// The suspend's own read and two drain reads state an active run; the fourth states none.
	cluster := &fakeCluster{replicas: 1, backupActive: 3}
	outcome, err := Restore(context.Background(), restoreInputs(t, cluster))
	if err != nil || outcome.State != RestoreRestored {
		t.Fatalf("outcome %+v %v", outcome, err)
	}
	reads := 0
	for _, event := range cluster.events[:indexOf(cluster.events, `patch:Deployment:{"spec":{"replicas":0}}`)] {
		if event == "read:CronJob" {
			reads++
		}
	}
	if reads != 4 {
		t.Fatalf("the app was stopped after %d schedule reads, want 4:\n%s", reads, strings.Join(cluster.events, "\n"))
	}
}
