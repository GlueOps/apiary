package bee

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/glueops/apiary-agent/internal/store"
)

// A task interrupted by the reboot it asked for must still be RUNNING after the
// agent stops, in the phase it had reached, so the agent that comes back resumes
// it into the post-reboot verification. Finishing it as done — what happened
// while RebootHost returned as soon as the reboot was queued — leaves nothing to
// resume, and the verification never runs.
func TestATaskInterruptedByItsRebootIsLeftRunningToResume(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	task := store.Task{ID: "t-reboot", Kind: "fleet.host.dist-upgrade", Attempt: 1}
	if err := st.AcceptTask(ctx, task); err != nil {
		t.Fatal(err)
	}

	runCtx, stop := context.WithCancel(ctx)
	b := New(Options{Store: st}, map[string]Executor{
		task.Kind: func(ctx context.Context, _ store.Task, e *Env) error {
			e.Phase("rebooting")
			stop() // the reboot's SIGTERM
			<-ctx.Done()
			return ctx.Err() // what RebootHost now returns
		},
	})
	b.execute(runCtx, task)

	got, err := st.CurrentTask(ctx)
	if err != nil || got == nil {
		t.Fatalf("the task is gone after the interruption: %v", err)
	}
	if got.Status != store.TaskRunning {
		t.Fatalf("status %q, want %q: a finished task is never resumed after boot",
			got.Status, store.TaskRunning)
	}
	if got.Phase != "rebooting" {
		t.Fatalf("phase %q, want rebooting: that is what routes the resume into the verification", got.Phase)
	}
}
