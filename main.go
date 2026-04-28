package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const usageText = `usage: healthpoll endpoints.ini [flags]

Poll every endpoint in the INI file and print one status table per round.
Exit codes: 0 all healthy, 1 usage or config error, 2 at least one failure.`

func main() {
	code, err := run(os.Args[1:], os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
	}
	os.Exit(code)
}

func run(args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	interval := fs.Duration("interval", 5*time.Second, "pause between rounds")
	timeout := fs.Duration("timeout", 0, "override every endpoint timeout")
	workers := fs.Int("workers", 4, "checks in flight at once")
	rounds := fs.Int("rounds", 0, "stop after N rounds, 0 runs until interrupted")
	jsonOut := fs.Bool("json", false, "print one JSON summary per round")
	once := fs.Bool("once", false, "shorthand for --rounds 1")
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageText)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 1, err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 1, fmt.Errorf("expected exactly one config path")
	}
	eps, err := ParseConfig(fs.Arg(0))
	if err != nil {
		return 1, err
	}
	if *timeout > 0 {
		for i := range eps {
			eps[i].Timeout = *timeout
		}
	}
	if *interval < 0 {
		return 1, fmt.Errorf("interval must not be negative")
	}
	total := *rounds
	if *once {
		total = 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poller := NewPoller(*workers)
	code := 0
	for round := 1; total == 0 || round <= total; round++ {
		summary := BuildSummary(poller.PollAll(ctx, eps), poller.Now())
		if *jsonOut {
			err = WriteJSON(stdout, summary)
		} else {
			err = WriteTable(stdout, summary)
		}
		if err != nil {
			return 1, err
		}
		if summary.Healthy < summary.Total {
			code = 2
		}
		if total != 0 && round == total {
			break
		}
		select {
		case <-ctx.Done():
			return code, nil
		case <-time.After(*interval):
		}
	}
	return code, nil
}
