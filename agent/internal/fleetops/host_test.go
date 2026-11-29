package fleetops

import (
	"context"
	"errors"
	"testing"
	"time"
)

func stubReboot(t *testing.T, err error) *int {
	t.Helper()
	calls := 0
	prevReq, prevGrace := requestReboot, rebootGrace
	requestReboot = func(context.Context) error { calls++; return err }
	t.Cleanup(func() { requestReboot, rebootGrace = prevReq, prevGrace })
	return &calls
}

// THE BUG THIS EXISTS FOR. `systemctl reboot` returns as soon as the reboot is
// queued. Returning then finished the upgrade task as succeeded BEFORE the
// reboot, so nothing resumed it afterwards and the post-reboot verification
// never ran. RebootHost must not return success at all: it waits until the
// reboot's SIGTERM cancels the context, and reports that as cancellation, which
// the executor turns into "leave it RUNNING and resume after boot".
func TestRebootHostWaitsToBeStoppedByTheReboot(t *testing.T) {
	stubReboot(t, nil)
	rebootGrace = time.Minute
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RebootHost(ctx) }()

	select {
	case err := <-done:
		t.Fatalf("returned (%v) while the reboot was only queued; the task would finish before the reboot", err)
	case <-time.After(50 * time.Millisecond):
	}

	cancel() // what systemd's SIGTERM does to the agent
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled so the task is resumed after boot", err)
		}
	case <-time.After(time.Second):
		t.Fatal("did not return once the context was cancelled")
	}
}

// A host that said it was rebooting and did not is a failure, never a success.
func TestRebootHostFailsWhenTheRebootNeverComes(t *testing.T) {
	stubReboot(t, nil)
	rebootGrace = 20 * time.Millisecond
	err := RebootHost(context.Background())
	if err == nil {
		t.Fatal("a reboot that never happened was reported as success")
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal("reported as an interruption, so the task would wait to resume after a reboot that is not coming")
	}
}

func TestRebootHostReportsARefusedRequestWithoutWaiting(t *testing.T) {
	calls := stubReboot(t, errors.New("systemctl reboot: exit status 1: Access denied"))
	rebootGrace = time.Hour
	start := time.Now()
	if err := RebootHost(context.Background()); err == nil {
		t.Fatal("a refused reboot was reported as success")
	}
	if time.Since(start) > time.Second {
		t.Fatal("waited for a reboot systemd had already refused")
	}
	if *calls != 1 {
		t.Fatalf("requested %d times, want 1", *calls)
	}
}
