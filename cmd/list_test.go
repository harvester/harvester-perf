package cmd

import (
	"io"
	"os"
	"strings"
	"testing"

	_ "github.com/harvester/hvperf/internal/suites"
	"github.com/harvester/hvperf/pkg/suites"
)

// captureStdout runs fn with os.Stdout redirected and returns what it wrote.
func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() returned unexpected error: %v", err)
	}
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	done := make(chan []byte)
	go func() {
		b, _ := io.ReadAll(r)
		done <- b
	}()

	fnErr := fn()
	_ = w.Close()
	out := <-done
	if fnErr != nil {
		t.Fatalf("fn returned unexpected error: %v", fnErr)
	}
	return string(out)
}

// TestOutListTableColumns checks that every row lines up with the 4-column
// header: tabwriter aligns cells per column, so the REQUIREMENTS cell of each
// row must start at the header's REQUIREMENTS offset and hold that suite's
// comma-joined requirement names.
func TestOutListTableColumns(t *testing.T) {
	all := suites.All()
	if len(all) == 0 {
		t.Fatal("no suites registered")
	}

	out := captureStdout(t, func() error { return outList("table") })
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != len(all)+1 {
		t.Fatalf("got %d lines, want header + %d rows:\n%s", len(lines), len(all), out)
	}

	header := lines[0]
	for _, col := range []string{"NAME", "IS EXCLUSIVE", "DESCRIPTION", "REQUIREMENTS"} {
		if !strings.Contains(header, col) {
			t.Errorf("header %q missing column %q", header, col)
		}
	}
	reqCol := strings.Index(header, "REQUIREMENTS")

	for i, s := range all {
		t.Run(s.Name(), func(t *testing.T) {
			row := lines[i+1]
			var names []string
			for _, r := range s.Requirements() {
				names = append(names, r.Name)
			}
			want := strings.Join(names, ",")
			if len(row) < reqCol {
				t.Fatalf("row %q shorter than REQUIREMENTS offset %d", row, reqCol)
			}
			if got := strings.TrimSpace(row[reqCol:]); got != want {
				t.Errorf("REQUIREMENTS cell = %q, want %q (row %q)", got, want, row)
			}
			if !strings.HasPrefix(row, s.Name()) {
				t.Errorf("row %q does not start with suite name %q", row, s.Name())
			}
		})
	}
}
