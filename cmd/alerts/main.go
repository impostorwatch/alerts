// Command alerts sends what is new in the results of impostorwatch.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/impostorwatch/alerts/internal/channel"
	"github.com/impostorwatch/alerts/internal/notes"
	"github.com/impostorwatch/alerts/internal/outbox"
	"github.com/impostorwatch/alerts/internal/sample"
)

const usage = `alerts sends what is new in the results of impostorwatch.

Usage:
  impostorwatch scan --json | alerts send
  alerts send [--state FILE] [--print] [results.json]
      read results, then send what is new
  alerts accept [--state FILE] [results.json]
      remember these results without sending anything; use it for the first scan
  alerts send --sample
      print the messages for an invented scan, offline

Flags go before the file name. Without a file, results are read from standard input.
  --state  remembers what was sent (default "state.json")
  --print  print the messages, send nothing and remember nothing

Environment variables:
  PUBLIC_WEBHOOK      receives packages that are listed as malware
  MAINTAINER_WEBHOOK  receives new lookalike names and failed scans

Exit codes:
  0  finished
  2  wrong usage, unreadable results, or a message could not be delivered
     (it is kept and tried again next time)
`

var variables = map[string]string{
	notes.Public:      "PUBLIC_WEBHOOK",
	notes.Maintainers: "MAINTAINER_WEBHOOK",
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], env{os.Stdin, os.Stdout, os.Stderr, os.Getenv, http.DefaultClient, time.Now}))
}

// env is everything outside the program. Tests replace it.
type env struct {
	in       io.Reader
	out, err io.Writer
	getenv   func(string) string
	http     *http.Client
	now      func() time.Time
}

func run(ctx context.Context, args []string, e env) int {
	wrong := func() int {
		fmt.Fprint(e.err, usage)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(e.err, err)
		return 2
	}
	if len(args) == 0 || args[0] != "send" && args[0] != "accept" {
		return wrong()
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(e.err)
	flags.Usage = func() { fmt.Fprint(e.err, usage) }
	stateFile := flags.String("state", "state.json", "")
	print, useSample := new(bool), new(bool)
	if args[0] == "send" {
		flags.BoolVar(print, "print", false, "")
		flags.BoolVar(useSample, "sample", false, "")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if flags.NArg() > 1 || *useSample && flags.NArg() > 0 {
		return wrong()
	}

	box := &outbox.Box{Known: map[string]time.Time{}, Problems: map[string]bool{}}
	in := e.in
	if *useSample {
		*print = true
		in = bytes.NewReader(sample.Results)
	} else {
		var err error
		if box, err = outbox.Open(*stateFile); err != nil {
			return fail(err)
		}
		if flags.NArg() == 1 {
			f, err := os.Open(flags.Arg(0))
			if err != nil {
				return fail(err)
			}
			defer f.Close()
			in = f
		}
	}
	findings, readErr := notes.Read(in)

	if args[0] == "accept" {
		if readErr != nil {
			return fail(readErr)
		}
		// Messages that were waiting before stay.
		waiting := box.Waiting
		notes.Queue(box, findings, e.now())
		box.Waiting = waiting
		if err := box.Save(); err != nil {
			return fail(err)
		}
		fmt.Fprintf(e.out, "%d results remembered, nothing sent\n", len(findings))
		return 0
	}

	const failedScan = "the scan itself"
	code := 0
	if readErr != nil {
		code = fail(readErr)
		if !box.Problems[failedScan] {
			box.Problems[failedScan] = true
			box.Add(outbox.Message{
				ID:   failedScan + e.now().UTC().Format(time.RFC3339Nano),
				To:   notes.Maintainers,
				Text: "impostorwatch: the last scan gave no usable results. Until this is repaired, silence does not mean that all is well.",
			}, e.now())
		}
	} else {
		delete(box.Problems, failedScan)
		notes.Queue(box, findings, e.now())
	}

	if *print {
		for _, m := range box.Waiting {
			fmt.Fprintf(e.out, "--- to %s\n%s\n\n", m.To, m.Text)
		}
		fmt.Fprintf(e.out, "--- %d to send\n", len(box.Waiting))
		return code
	}
	if err := box.Save(); err != nil {
		return fail(err)
	}
	sent, err := box.Deliver(ctx, func(ctx context.Context, m outbox.Message) error {
		name := variables[m.To]
		address := e.getenv(name)
		if address == "" {
			return fmt.Errorf("the environment variable %s is not set", name)
		}
		hook, err := channel.NewWebhook(address, e.http)
		if err != nil {
			return err
		}
		return hook.Send(ctx, m.Text)
	})
	fmt.Fprintf(e.out, "%d sent, %d waiting\n", sent, len(box.Waiting))
	if err != nil {
		return fail(err)
	}
	return code
}
