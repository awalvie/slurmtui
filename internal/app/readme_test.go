package app_test

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/awalvie/slurmtui/internal/app"
	"github.com/awalvie/slurmtui/internal/clock"
	"github.com/awalvie/slurmtui/internal/readme"
)

var helpFlag = regexp.MustCompile(`(?m)^\s+-(\S+)`)

func TestReadmeFlagsMatchHelp(t *testing.T) {
	var stderr bytes.Buffer
	code := app.Main(app.Process{
		Args:  []string{"-h"},
		Env:   map[string]string{},
		In:    strings.NewReader(""),
		Out:   &bytes.Buffer{},
		Err:   &stderr,
		Clock: clock.NewFake(startTime),
	})
	if code != 0 {
		t.Fatalf("slurmtui -h: exit %d: %s", code, stderr.String())
	}
	var flags []string
	for _, m := range helpFlag.FindAllStringSubmatch(stderr.String(), -1) {
		flags = append(flags, m[1])
	}
	if len(flags) == 0 {
		t.Fatalf("slurmtui -h shows no flags:\n%s", stderr.String())
	}

	var listed []string
	for _, tok := range readme.FirstColumn(readme.Section(t, "Quick start")) {
		listed = append(listed, strings.TrimLeft(tok, "-"))
	}
	for _, f := range flags {
		if !slices.Contains(listed, f) {
			t.Errorf("README.md Quick start: the flag table has no row for -%s", f)
		}
	}
	for _, f := range listed {
		if !slices.Contains(flags, f) {
			t.Errorf("README.md Quick start lists flag %q, but slurmtui -h does not show it", f)
		}
	}
}
