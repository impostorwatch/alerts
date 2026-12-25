// Package notes decides what is new in a scan, who should hear about it first,
// and writes the text.
package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/impostorwatch/alerts/internal/channel"
	"github.com/impostorwatch/alerts/internal/outbox"
)

// The two groups of readers.
const (
	// Public is for everybody who subscribed.
	Public = "public"
	// Maintainers check a name before anybody else hears about it.
	Maintainers = "maintainers"
)

// The verdicts that lead to a message. They come from impostorwatch and are
// never changed here.
const (
	knownMalicious = "known malicious"
	looksSimilar   = "looks similar"
	unknown        = "unknown"
)

var verdicts = []string{knownMalicious, looksSimilar, unknown, "official", "ordinary", "not published"}

// Finding is one package, as "impostorwatch scan --json" prints it.
type Finding struct {
	Name    string   `json:"name"`
	Verdict string   `json:"verdict"`
	Reasons []string `json:"reasons"`
}

// Read reads the output of a scan. An empty list is a good result: the scan
// finished and there is nothing to report. No list at all is an error.
func Read(r io.Reader) ([]Finding, error) {
	var findings []Finding
	if err := json.NewDecoder(io.LimitReader(r, 64<<20)).Decode(&findings); err != nil {
		return nil, fmt.Errorf("these are not results from impostorwatch scan --json: %w", err)
	}
	if findings == nil {
		return nil, errors.New("there is no list of results")
	}
	for _, f := range findings {
		if f.Name == "" {
			return nil, errors.New("a result has no name")
		}
		if !slices.Contains(verdicts, f.Verdict) {
			return nil, fmt.Errorf("unknown verdict %q; is this program older than impostorwatch?", f.Verdict)
		}
	}
	return findings, nil
}

// Queue adds at most one message for each group of readers.
func Queue(box *outbox.Box, findings []Finding, now time.Time) {
	fresh := map[string][]Finding{}
	failing := false
	for _, f := range findings {
		switch f.Verdict {
		case unknown:
			// The network fails for many names at once, so this is one problem.
			failing = true
			fresh[unknown] = append(fresh[unknown], f)
		case knownMalicious, looksSimilar:
			if box.See(f.Verdict+"|"+f.Name, now) {
				fresh[f.Verdict] = append(fresh[f.Verdict], f)
			}
		}
	}

	if list := fresh[knownMalicious]; len(list) > 0 {
		add(box, now, Public, fmt.Sprintf(
			"impostorwatch: %s now listed as malware in a public security database. Do not install:\n\n%s",
			count(len(list), "package is", "packages are"), lines(list)))
	}
	if list := fresh[looksSimilar]; len(list) > 0 {
		add(box, now, Maintainers, fmt.Sprintf(
			"impostorwatch: %s an official package. This is about the name only and is not an accusation. Please look before anything is published:\n\n%s",
			count(len(list), "new name looks like", "new names look like"), lines(list)))
	}
	if failing && !box.Problems[unknown] {
		list := fresh[unknown]
		add(box, now, Maintainers, fmt.Sprintf(
			"impostorwatch: %s not be checked. Until this works again, silence does not mean that all is well:\n\n%s",
			count(len(list), "name could", "names could"), lines(list)))
	}
	if failing {
		box.Problems[unknown] = true
	} else {
		delete(box.Problems, unknown)
	}
}

func add(box *outbox.Box, now time.Time, to, text string) {
	box.Add(outbox.Message{ID: "message|" + to + "|" + text[:min(len(text), 40)] + "|" + now.UTC().Format(time.RFC3339Nano), To: to, Text: text}, now)
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func lines(list []Finding) string {
	const most = 10
	var out []string
	for i, f := range list {
		if i == most {
			out = append(out, fmt.Sprintf("and %d more", len(list)-most))
			break
		}
		var reasons []string
		for _, r := range f.Reasons {
			reasons = append(reasons, channel.Clean(r))
		}
		out = append(out, fmt.Sprintf("- %s: %s", channel.Clean(f.Name), strings.Join(reasons, "; ")))
	}
	return strings.Join(out, "\n")
}
