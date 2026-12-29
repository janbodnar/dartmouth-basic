package basic

import (
	"math"
	"strconv"
	"strings"
)

const (
	printZone   = 15
	printMargin = 5 * printZone
	printDigits = 6
)

// formatNumber reserves the first position for the sign. It rounds finite
// magnitudes to six significant digits, with an exception for short integers.
func formatNumber(value float64) string {
	sign := " "
	if value < 0 {
		sign = "-"
	}
	magnitude := math.Abs(value)
	if magnitude < 1e9 && math.Trunc(magnitude) == magnitude {
		return sign + strconv.FormatFloat(magnitude, 'f', 0, 64) + "."
	}

	scientific := strconv.FormatFloat(magnitude, 'e', printDigits-1, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e")
	exponent, _ := strconv.Atoi(exponentText)
	if exponent < -1 {
		fixed := strconv.FormatFloat(magnitude, 'f', printDigits, 64)
		roundTrip, _ := strconv.ParseFloat(fixed, 64)
		if roundTrip == magnitude {
			return sign + strings.TrimRight(strings.TrimPrefix(fixed, "0"), "0")
		}
	}
	if exponent < -1 || exponent >= printDigits {
		return sign + strings.TrimRight(mantissa, "0") + " E" + strconv.Itoa(exponent)
	}

	digits := strings.Replace(mantissa, ".", "", 1)
	point := exponent + 1
	return sign + digits[:point] + "." + strings.TrimRight(digits[point:], "0")
}

type printLayout struct {
	text        strings.Builder
	position    int
	recordStart int
}

func (layout *printLayout) writeLabel(label string) {
	for _, char := range label {
		if layout.position == layout.recordStart+printMargin {
			layout.moveTo(layout.position)
		}
		layout.text.WriteRune(char)
		layout.position++
	}
}

func (layout *printLayout) writeNumber(number string) {
	if limit := layout.recordStart + printMargin; layout.position+len(number) > limit {
		layout.moveTo(limit)
	}
	layout.text.WriteString(number)
	layout.position += len(number)
}

func (layout *printLayout) nextField(minimum int) {
	nextZone := (layout.position + printZone - 1) / printZone * printZone
	layout.moveTo(max(minimum, nextZone))
}

func (layout *printLayout) moveTo(position int) {
	if position >= layout.recordStart+printMargin {
		layout.text.WriteByte('\n')
		layout.recordStart = position / printMargin * printMargin
		layout.position = layout.recordStart
	}
	layout.text.WriteString(strings.Repeat(" ", position-layout.position))
	layout.position = position
}
