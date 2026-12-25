package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/impostorwatch/alerts/internal/sample"
)

// world is a folder with a state file and a server that receives messages.
type world struct {
	dir    string
	srv    *httptest.Server
	broken bool
	got    []string
	stderr bytes.Buffer
}

func newWorld(t *testing.T) *world {
	w := &world{dir: t.TempDir()}
	w.srv = httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if w.broken {
			rw.WriteHeader(http.StatusBadGateway)
			return
		}
		w.got = append(w.got, r.URL.Path+" "+string(body))
	}))
	t.Cleanup(w.srv.Close)
	return w
}

func (w *world) run(input, command string, args ...string) (int, string) {
	var out bytes.Buffer
	w.stderr.Reset()
	args = append([]string{command, "--state", filepath.Join(w.dir, "state.json")}, args...)
	code := run(context.Background(), args, env{
		in: strings.NewReader(input), out: &out, err: &w.stderr, http: w.srv.Client(), now: time.Now,
		getenv: func(name string) string { return w.srv.URL + "/" + name },
	})
	return code, out.String()
}

func TestSendOnceAndNeverLoseAMessage(t *testing.T) {
	w := newWorld(t)
	w.broken = true
	if code, out := w.run(string(sample.Results), "send"); code != 2 || out != "0 sent, 2 waiting\n" {
		t.Fatalf("exit %d: %s", code, out)
	}
	w.broken = false
	if code, out := w.run("[]", "send"); code != 0 || out != "2 sent, 0 waiting\n" {
		t.Fatalf("exit %d: %s%s", code, out, w.stderr.String())
	}
	if _, out := w.run(string(sample.Results), "send"); out != "0 sent, 0 waiting\n" {
		t.Fatal(out)
	}
	if len(w.got) != 2 || !strings.HasPrefix(w.got[0], "/PUBLIC_WEBHOOK ") || !strings.HasPrefix(w.got[1], "/MAINTAINER_WEBHOOK ") {
		t.Fatalf("got %q", w.got)
	}
}

func TestAccept(t *testing.T) {
	w := newWorld(t)
	if code, _ := w.run(string(sample.Results), "accept"); code != 0 {
		t.Fatalf("exit %d: %s", code, w.stderr.String())
	}
	w.run(string(sample.Results), "send")
	if len(w.got) != 0 {
		t.Fatalf("got %q", w.got)
	}
	if code, _ := w.run("", "accept"); code != 2 {
		t.Errorf("an empty scan was accepted: exit %d", code)
	}
}

func TestAFailedScanReachesTheMaintainersOnce(t *testing.T) {
	w := newWorld(t)
	for range 3 {
		if code, _ := w.run("", "send"); code != 2 {
			t.Fatalf("exit %d, want 2", code)
		}
	}
	if len(w.got) != 1 || !strings.HasPrefix(w.got[0], "/MAINTAINER_WEBHOOK ") {
		t.Fatalf("got %q", w.got)
	}
}

func TestPrintChangesNothing(t *testing.T) {
	w := newWorld(t)
	code, out := w.run(string(sample.Results), "send", "--print")
	if code != 0 || !strings.Contains(out, "--- to public") || len(w.got) != 0 {
		t.Fatalf("exit %d, sent %d:\n%s", code, len(w.got), out)
	}
	if _, err := os.Stat(filepath.Join(w.dir, "state.json")); err == nil {
		t.Error("the state was saved")
	}
}
