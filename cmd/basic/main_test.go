package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "program")
	if err := os.WriteFile(path, []byte("20 END\n10 PRINT 1"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		args []string
		code int
		diag string
	}{
		{"no command", nil, 2, "usage: basic run FILE"},
		{"wrong command", []string{"list", path}, 2, "usage: basic run FILE"},
		{"missing operand", []string{"run"}, 2, "usage: basic run FILE"},
		{"extra operand", []string{"run", path, "extra"}, 2, "usage: basic run FILE"},
		{"missing file", []string{"run", filepath.Join(dir, "missing.bas")}, 1, "missing.bas"},
		{"read failure", []string{"run", dir}, 1, "reading source"},
		{"valid with suffix", []string{"run", "../../testdata/adaptations/assignment.bas"}, 0, ""},
		{"valid without suffix", []string{"run", path}, 0, ""},
		{"invalid source", []string{"run", "../../testdata/invalid/end-before-print.bas"}, 1, "end-before-print.bas:2:1 (BASIC 20)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stderr bytes.Buffer
			code := run(test.args, &stderr)
			got := stderr.String()
			if code != test.code || (test.diag == "" && got != "") || !strings.Contains(got, test.diag) {
				t.Errorf("run(%q) = %d, stderr %q; want %d with diagnostic %q", test.args, code, got, test.code, test.diag)
			}
		})
	}
}
