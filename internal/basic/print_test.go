package basic

import (
	"math"
	"strings"
	"testing"
)

func TestFormatNumber(t *testing.T) {
	for _, test := range []struct {
		n    float64
		want string
	}{
		{0, " 0."},
		{math.Copysign(0, -1), " 0."},
		{1, " 1."},
		{-2, "-2."},
		{123456789, " 123456789."},
		{.5, " .5"},
		{-.123, "-.123"},
		{1.5797000365, " 1.5797"},
		{.837585, " .837585"},
		{1.123445, " 1.12345"},
		{123456.9, " 123457."},
		{.9999999, " 1."},
		{.03456, " .03456"},
		{.03456789, " 3.45679 E-2"},
		{.000001, " .000001"},
		{.0000001, " 1. E-7"},
		{1e9, " 1. E9"},
		{math.SmallestNonzeroFloat64, " 4.94066 E-324"},
		{math.MaxFloat64, " 1.79769 E308"},
	} {
		if got := formatNumber(test.n); got != test.want {
			t.Errorf("formatNumber(%g) = %q, want %q", test.n, got, test.want)
		}
	}
}

func TestPrintRecords(t *testing.T) {
	for _, test := range []struct {
		name, operands, want string
	}{
		{"blank", "", "\n"},
		{"label bytes", "\" MiXeD ↑, \"", " MiXeD ↑, \n"},
		{"adjacent label and expression", "\"ROOT =\" .837585", "ROOT = .837585\n"},
		{"three columns", ".5, .866025, 1", " .5" + strings.Repeat(" ", 13) + ".866025" + strings.Repeat(" ", 8) + "1.\n"},
		{"label and value occupy two zones", "\"ROOTS =\" 3, -1", "ROOTS = 3." + strings.Repeat(" ", 20) + "-1.\n"},
		{"label column", "\"A\",\"B\"", "A" + strings.Repeat(" ", 14) + "B\n"},
		{"empty label column", "\"\",\"B\"", strings.Repeat(" ", 15) + "B\n"},
		{"label fills zone", "\"" + strings.Repeat("x", 15) + "\",2", strings.Repeat("x", 15) + " 2.\n"},
		{"six fields", "1, 2, 3, 4, 5, 6", " 1." + strings.Repeat(" ", 13) + "2." +
			strings.Repeat(" ", 13) + "3." + strings.Repeat(" ", 13) + "4." +
			strings.Repeat(" ", 13) + "5.\n 6.\n"},
		{"label fills record", "\"" + strings.Repeat("x", 75) + "\"", strings.Repeat("x", 75) + "\n"},
		{"comma at record boundary", "\"" + strings.Repeat("x", 75) + "\", 2", strings.Repeat("x", 75) + "\n 2.\n"},
		{"wrap Unicode label", "\"" + strings.Repeat("↑", 76) + "\"", strings.Repeat("↑", 75) + "\n↑\n"},
		{"number wraps intact", "\"" + strings.Repeat("x", 74) + "\" 2", strings.Repeat("x", 74) + "\n 2.\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			program := parseForRun(t, "10 PRINT "+test.operands+"\n20 END")
			var output strings.Builder
			if err := program.Run(&output); err != nil {
				t.Fatal(err)
			}
			if output.String() != test.want {
				t.Errorf("output = %q, want %q", output.String(), test.want)
			}
		})
	}
}
