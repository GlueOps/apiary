package database

import (
	"context"
	"net"
	"os"
	"testing"
	"time"
)

func TestOpenControlDBWithRetryGivesUpAfterTheWait(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close() // nothing listens: connection refused

	start := time.Now()
	_, err = OpenControlDBWithRetry(context.Background(),
		"postgres://u:p@"+addr+"/db?sslmode=disable&connect_timeout=1", 1500*time.Millisecond)
	if err == nil {
		t.Fatal("opened a database that is not there")
	}
	if took := time.Since(start); took < 400*time.Millisecond || took > 5*time.Second {
		t.Fatalf("took %v: it should retry for about the wait, then give up", took)
	}
}

func TestOpenControlDBWithRetryConnectsWhenTheDatabaseIsUp(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := OpenControlDBWithRetry(context.Background(), dsn, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := db.DB()
	_ = s.Close()
}
