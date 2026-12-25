package notes

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/impostorwatch/alerts/internal/outbox"
)

var day = time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)

func box(t *testing.T) *outbox.Box {
	t.Helper()
	b, err := outbox.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWhoHearsWhat(t *testing.T) {
	similar := Finding{Name: "stelar", Verdict: looksSimilar, Reasons: []string{"name\nresembles"}}
	bad := Finding{Name: "stelar", Verdict: knownMalicious, Reasons: []string{"listed"}}
	b := box(t)
	Queue(b, []Finding{similar, {Name: "fine", Verdict: "ordinary"}}, day)
	Queue(b, []Finding{similar}, day.Add(time.Hour)) // no news
	if len(b.Waiting) != 1 || b.Waiting[0].To != Maintainers {
		t.Fatalf("got %+v", b.Waiting)
	}
	if text := b.Waiting[0].Text; !strings.Contains(text, "not an accusation") || !strings.Contains(text, "- stelar: name?resembles") {
		t.Errorf("text:\n%s", text)
	}
	// The same package becomes confirmed malware: that is news for everybody.
	Queue(b, []Finding{bad}, day.Add(2*time.Hour))
	if len(b.Waiting) != 2 || b.Waiting[1].To != Public || !strings.Contains(b.Waiting[1].Text, "Do not install") {
		t.Fatalf("got %+v", b.Waiting)
	}
}

// Nothing unconfirmed may reach the public.
func TestThePublicNeverHearsAboutSuspects(t *testing.T) {
	b := box(t)
	Queue(b, []Finding{{Name: "suspect", Verdict: looksSimilar}, {Name: "broken", Verdict: unknown}, {Name: "bad", Verdict: knownMalicious}}, day)
	if len(b.Waiting) != 3 {
		t.Fatalf("%d messages, want 3", len(b.Waiting))
	}
	for _, m := range b.Waiting {
		if m.To == Public && (strings.Contains(m.Text, "suspect") || strings.Contains(m.Text, "broken")) {
			t.Errorf("public message:\n%s", m.Text)
		}
	}
}

func TestAFailureIsReportedOnceUntilItIsOver(t *testing.T) {
	var broken []Finding
	for i := range 280 {
		broken = append(broken, Finding{Name: fmt.Sprint("name", i), Verdict: unknown})
	}
	b := box(t)
	for hour, step := range []struct {
		findings []Finding
		want     int
	}{{broken, 1}, {broken[:3], 1}, {[]Finding{}, 1}, {broken, 2}} {
		Queue(b, step.findings, day.Add(time.Duration(hour)*time.Hour))
		if len(b.Waiting) != step.want {
			t.Fatalf("hour %d: %d messages, want %d", hour, len(b.Waiting), step.want)
		}
	}
	if !strings.HasSuffix(b.Waiting[0].Text, "and 270 more") {
		t.Errorf("text:\n%s", b.Waiting[0].Text)
	}
}

func TestRead(t *testing.T) {
	if got, err := Read(strings.NewReader("[]")); err != nil || len(got) != 0 {
		t.Errorf("an empty list is a finished scan: %v", err)
	}
	for _, in := range []string{"", "null", "{}", `[{"verdict":"unknown"}]`, `[{"name":"a","verdict":"evil"}]`} {
		if _, err := Read(strings.NewReader(in)); err == nil {
			t.Errorf("%q was accepted", in)
		}
	}
}
