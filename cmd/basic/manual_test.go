package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const manualSubdivisionHeader = "ROOT OF FUNCTION.\nFUNCTION IS - AT  0 AND + AT 1\n"

func TestMayWorkedPrograms(t *testing.T) {
	const quadratic = `QUADRATIC EQUATION

 1.            -2.            -3.            TWO REAL ROOTS
ROOTS = 3.                    -1.

 1.            -4.             4.            ONE ROOT
ROOT = 2.

 1.             0.             2.            COMPLEX ROOTS
REAL PART= 0.                 IMAGINARY PART= 1.41421

`
	for _, test := range []struct{ file, stdout string }{
		{"transcriptions/logarithms.bas", "AVERAGE OF 100 LOGS\n 1.5797\n"},
		{"adaptations/quadratic.bas", quadratic},
		{"transcriptions/subdivision.bas", manualSubdivisionHeader + "ROOT = .837585\n"},
		{"adaptations/subdivision-exp.bas", manualSubdivisionHeader + "ROOT = .693176\n"},
	} {
		t.Run(test.file, func(t *testing.T) {
			checkManualRun(t, "../../testdata/"+test.file, 0, test.stdout, "")
		})
	}
}

func TestMaySubdivisionStoppingStep(t *testing.T) {
	for _, test := range []struct{ name, file, definition, fields string }{
		{"polynomial", "transcriptions/subdivision.bas", "", " 1.             13723.\n"},
		{"exponential", "adaptations/subdivision-exp.bas", "", " 1.             11357.\n"},
		{"exact zero", "transcriptions/subdivision.bas", "30 DEF FNF(Z) = Z-.5", " 4096.          8192.\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := readManualFixture(t, test.file)
			if test.definition != "" {
				source = strings.Replace(source, "30 DEF FNF(Z) = Z↑5 +Z↑3 -1", test.definition, 1)
			}
			// Scale the dyadic values so their final step and position print
			// exactly. The first step below .0001 is 1/16384.
			trace := strings.Replace(source, `200 PRINT "ROOT =" X`, "200 PRINT D*16384, X*16384", 1)
			path := writeManualVariant(t, "subdivision-trace.bas", trace)
			checkManualRun(t, path, 0, manualSubdivisionHeader+test.fields, "")
		})
	}
}

func TestMayErrorListing(t *testing.T) {
	const formula = ":3:12 (BASIC 30): invalid scalar name \"XY\" (expected a letter with an optional digit)\n"
	const original = "../../testdata/invalid/manual-errors.bas"
	checkManualRun(t, original, 1, "", original+formula)

	// The saved-file parser reports its first failure. Reintroduce each
	// original defect into the corrected p. 20 listing to check it alone.
	corrected := readManualFixture(t, "transcriptions/manual-corrected.bas")
	for _, test := range []struct{ name, old, replacement, diagnostic string }{
		{"formula", "X*Y", "XY", formula},
		{"label", `PRINT "LESS THAN 5"`, `PRINT "LESS THAN 5`, ":5:10 (BASIC 45): unterminated quoted label\n"},
		{"end", "100 END\n", "100 END\n110 GOTO 20\n", ":10:1 (BASIC 100): END must be the last instruction in BASIC number order\n"},
		{"target", "50 GO TO 60\n", "", ":4:1 (BASIC 40): undefined destination BASIC 50\n"},
		{"no-data", "80 DATA 2,3\n", "", ":2:1 (BASIC 20): READ requires DATA in the program\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := strings.Replace(corrected, test.old, test.replacement, 1)
			path := writeManualVariant(t, test.name+".bas", source)
			checkManualRun(t, path, 1, "", path+test.diagnostic)
		})
	}
}

func TestMayTutorialListings(t *testing.T) {
	const sines = " .5             .866025        1.\n"
	for _, test := range []struct{ file, stdout string }{
		{"transcriptions/assignment.bas", " 5.\n"},
		{"transcriptions/print-variables.bas", "-.123          -.12269\n"},
		{"transcriptions/print-formulas.bas", "-.123          -.12269\n"},
		{"transcriptions/sine-degrees-unlabeled.bas", sines},
		{"transcriptions/sine-degrees.bas", "SINE OF 30, 60, 90 DEGREES.\n" + sines},
		{"transcriptions/fifth-powers.bas", "Sum of 100 fifth powers.\n 1.71708 E11\n"},
		{"transcriptions/fifth-powers-even.bas", "Sum of fifth powers of even numbers to 100\n 8.84167 E10\n"},
		{"adaptations/fifth-powers-bound.bas", "Sum of 100 fifth powers.\n 12201.\n"},
		{"transcriptions/sine-maximum.bas", " 1.57           1.\n"},
		{"adaptations/def-polynomial.bas", " 2.6\n"},
		{"adaptations/def-degrees-and-logs.bas", " .5             2.\n"},
		{"adaptations/read-across-data.bas", " 1.             2.             3.             4.             5.\n 6.             7.\n"},
		{"adaptations/read-pairs.bas", " 1.             2.             1.             2.\n" +
			" 1.             2.             3.             3.\n 1.             2.             4.            -2.\n"},
		{"transcriptions/data-polynomial.bas", " 1.23           2.14377\n-.2345          .302385\n 12.3           1999.86\n" +
			" 1. E-17       -1. E-17\n 1.23456 E20    1.88164 E60\n"},
		{"transcriptions/manual-corrected.bas", "LESS THAN 5\nOK\nOK\n"},
	} {
		t.Run(test.file, func(t *testing.T) {
			checkManualRun(t, "../../testdata/"+test.file, 0, test.stdout, "")
		})
	}
}

func TestMayTutorialTables(t *testing.T) {
	for _, test := range []struct {
		file, heading string
		rows          int
		start, step   float64
		value         func(float64) float64
	}{
		{"exponential-table.bas", "X              EXP(X)", 21, 0, 1, math.Exp},
		{"logarithm-table.bas", "X              LN(X)", 101, 1, .01, math.Log},
	} {
		t.Run(test.file, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			path := "../../testdata/transcriptions/" + test.file
			if status := run([]string{"run", path}, &stdout, &stderr); status != 0 || stderr.Len() != 0 {
				t.Fatalf("status = %d, stderr = %q", status, stderr.String())
			}
			records := strings.Split(stdout.String(), "\n")
			if len(records) != test.rows+2 || records[0] != test.heading || records[len(records)-1] != "" {
				t.Fatalf("want heading %q, %d rows and a final LF, got %q", test.heading, test.rows, stdout.String())
			}
			for row, record := range records[1 : len(records)-1] {
				if len(record) < 17 || record[0] != ' ' || record[15] != ' ' {
					t.Fatalf("row %d does not have positive fields in zones 1 and 2: %q", row, record)
				}
				x, errX := strconv.ParseFloat(strings.TrimSpace(record[:15]), 64)
				y, errY := strconv.ParseFloat(strings.ReplaceAll(record[15:], " ", ""), 64)
				wantX := test.start + float64(row)*test.step
				wantY := test.value(wantX)
				if errX != nil || errY != nil || math.Abs(x-wantX) > 1e-12 ||
					math.Abs(y-wantY) > 5e-6*math.Abs(wantY) {
					t.Errorf("row %d = %q, want %g and %g to display precision", row, record, wantX, wantY)
				}
			}
		})
	}
}

func checkManualRun(t *testing.T, path string, wantStatus int, wantStdout, wantStderr string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", path}, &stdout, &stderr)
	if status != wantStatus || stdout.String() != wantStdout || stderr.String() != wantStderr {
		t.Errorf("status = %d, stdout = %q, stderr = %q\nwant %d, %q, %q",
			status, stdout.String(), stderr.String(), wantStatus, wantStdout, wantStderr)
	}
}

func readManualFixture(t *testing.T, file string) string {
	t.Helper()
	source, err := os.ReadFile("../../testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func writeManualVariant(t *testing.T, name, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
