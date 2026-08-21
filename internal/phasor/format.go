package phasor

import (
	"fmt"
	"strconv"
	"strings"
)

func FormatPolar(p Phasor, precision int) string {
	return fmt.Sprintf("%.3f V / %.3f deg", p.Mag(), p.AngDeg())
}

func FormatRect(p Phasor, precision int) string {
	real := strconv.FormatFloat(p.real, 'g', precision, 64)
	imag := strconv.FormatFloat(mathAbs(p.imag), 'g', precision, 64)
	sign := "+"
	if p.imag < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s %s j%s", real, sign, imag)
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (p Phasor) String() string {
	return FormatPolar(p, 3)
}

func FormatDegrees(deg float64) string {
	return fmt.Sprintf("%.3f", deg)
}

func (p Phasor) PolarString() string {
	return fmt.Sprintf("%.3f∠%.3f°", p.Mag(), p.AngDeg())
}

func FormatSignedDegrees(deg float64) string {
	return fmt.Sprintf("%+.3f°", deg)
}

func FormatMagnitude(mag float64) string {
	return strconv.FormatFloat(mag, 'g', 6, 64)
}

func PhasorsToTable(ps []Phasor, names []string) string {
	var b strings.Builder
	for i, p := range ps {
		name := "?"
		if i < len(names) {
			name = names[i]
		}
		fmt.Fprintf(&b, "%-2s  mag=%s  ang=%s  rect=%s\n",
			name, FormatMagnitude(p.Mag()), FormatSignedDegrees(p.AngDeg()), FormatRect(p, 6))
	}
	return b.String()
}

func FormatPolarCompact(p Phasor) string {
	return fmt.Sprintf("%g∠%g°", p.Mag(), p.AngDeg())
}

func FormatComplexShort(p Phasor) string {
	return fmt.Sprintf("%.6g%+.6gi", p.real, p.imag)
}

func PhasorJSONCompact(p Phasor) string {
	return fmt.Sprintf(`{"mag":%g,"ang_deg":%g}`, p.Mag(), p.AngDeg())
}
