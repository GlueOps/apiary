package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	agent "github.com/glueops/apiary-agent/cmd/agent"
)

// Stamped at build time with -ldflags "-X main.version=... -X main.commit=...".
// They are handed to the cobra package below rather than read from it, so the
// linker flags stay at their conventional main.* paths.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	agent.Version = version
	agent.Commit = commit
	agent.BuildDate = date

	os.Exit(run())
}

// run exists so the deferred stop() actually runs. log.Fatal calls os.Exit,
// which skips defers — leaving the signal handler registered on the way out.
// Harmless in a process that is ending, but it is the same shape as a defer that
// releases something that matters, and worth not teaching by example.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := agent.ExecuteContext(ctx); err != nil {
		// Stopped by a signal is a clean exit, not a failure. Reporting it as one
		// printed "Error: context canceled" with the usage text on every
		// `systemctl stop` and reboot, and exited 1, so systemd recorded each
		// ordinary stop as the service failing.
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return 0
		}
		log.Print(err)
		return 1
	}
	return 0
}
