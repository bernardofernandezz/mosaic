package main

import (
	"fmt"
	"io"
	"slices"
)

// metric is one line of the result.
type metric struct {
	name, unit string
	value      float64
}

// report prints a table for the README.md of the benchmarks.
func report(out io.Writer, mode string, runs [][]metric) error {
	fmt.Fprintf(out, "\n| Mode `%s` | Median | Lowest | Highest |\n| --- | ---: | ---: | ---: |\n", mode)
	for i, m := range runs[0] {
		var values []float64
		for _, r := range runs {
			values = append(values, r[i].value)
		}
		slices.Sort(values)
		if m.unit != "" {
			m.name += " (" + m.unit + ")"
		}
		_, err := fmt.Fprintf(out, "| %s | %.4g | %.4g | %.4g |\n", m.name, values[len(values)/2], values[0], values[len(values)-1])
		if err != nil {
			return err
		}
	}
	return nil
}
