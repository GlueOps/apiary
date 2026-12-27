package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// A task's result is written as it is produced, so it is still there for the
// terminal report after the agent restarts.
func TestATaskResultSurvivesReopening(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTask(ctx, Task{ID: "t1", Kind: "fleet.host.migrate-guests", Attempt: 1}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetResult(ctx, "t1", `{"moves":[]}`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	got, err := s.CurrentTask(ctx)
	if err != nil || got == nil {
		t.Fatalf("task after reopen: %v", err)
	}
	if got.Result != `{"moves":[]}` {
		t.Fatalf("result after reopen = %q", got.Result)
	}
}

// An agent that has been in the field since before the result column existed
// must still open its database, gain the column, and keep its task.
func TestADatabaseFromBeforeResultsStillOpens(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.ExecContext(ctx, `CREATE TABLE task (
		id TEXT PRIMARY KEY, kind TEXT NOT NULL, spec TEXT NOT NULL DEFAULT '{}',
		status TEXT NOT NULL, phase TEXT NOT NULL DEFAULT '', error TEXT NOT NULL DEFAULT '',
		attempt INTEGER NOT NULL DEFAULT 0, received_at TIMESTAMP NOT NULL,
		started_at TIMESTAMP, finished_at TIMESTAMP, reported INTEGER NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := old.ExecContext(ctx, `INSERT INTO task (id, kind, status, received_at) VALUES (?, ?, ?, ?)`,
		"t-old", "fleet.host.dist-upgrade", TaskRunning, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("an older database no longer opens: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	got, err := s.CurrentTask(ctx)
	if err != nil || got == nil || got.ID != "t-old" || got.Result != "" {
		t.Fatalf("the existing task after the upgrade: %+v, %v", got, err)
	}
	if err := s.SetResult(ctx, "t-old", `{"ok":true}`); err != nil {
		t.Fatalf("the new column is not usable: %v", err)
	}

	// And opening again (the column now exists) is still fine.
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("reopening a database that already has the column: %v", err)
	}
	_ = again.Close()
}
