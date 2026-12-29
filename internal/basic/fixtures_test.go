package basic

import (
	"os"
	"strings"
	"testing"
)

func TestSummationFixtures(t *testing.T) {
	for _, test := range []struct {
		name      string
		statement string
	}{
		{"sum.bas", "20 FOR I = 1 TO 5"},
		{"sum-step2.bas", "20 FOR I = 1 TO 5 STEP 2"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source, err := os.ReadFile("../../testdata/original/" + test.name)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Join([]string{
				"10 LET S = 0",
				test.statement,
				"30 LET S = S + I",
				"40 NEXT I",
				"50 PRINT S",
				"60 END",
				"",
			}, "\n")
			if string(source) != want {
				t.Errorf("fixture = %q, want %q", source, want)
			}
		})
	}
}
