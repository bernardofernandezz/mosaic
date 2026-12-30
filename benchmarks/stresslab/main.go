// Command stresslab runs synthetic agents with a fixed schedule, with and without MOSAIC, and
// prints what they and the daemon used. The README.md above it explains the modes and the rules for
// publishing a number.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// The program starts copies of itself. This variable tells them what they are.
const roleVariable = "STRESSLAB_ROLE"

func main() {
	switch os.Getenv(roleVariable) {
	case "agent":
		check(runAgent())
	case "helper":
		runHelper()
	case "burst":
		runBurst()
	default:
		check(lab(context.Background(), parseOptions(), os.Stdout))
	}
}

type options struct {
	modes    []string
	agents   int
	duration time.Duration
	runs     int
	mosaic   string
}

func parseOptions() options {
	var o options
	mode := flag.String("mode", "baseline,observed", "baseline, observed, or both separated by a comma")
	flag.IntVar(&o.agents, "agents", 8, "synthetic agents at the same time")
	flag.DurationVar(&o.duration, "duration", 60*time.Second, "length of one run, at least 20s")
	flag.IntVar(&o.runs, "runs", 3, "repetitions")
	flag.StringVar(&o.mosaic, "mosaic", "", "mosaic program to measure (default: build it from this repository)")
	flag.Parse()
	o.modes = strings.Split(*mode, ",")
	return o
}

func (o options) validate() error {
	for _, mode := range o.modes {
		switch mode {
		case "baseline", "observed":
		case "limited", "managed":
			return fmt.Errorf("mode %q needs MOSAIC v0.0.3, which does not exist yet", mode)
		default:
			return fmt.Errorf("unknown mode %q. Use baseline or observed", mode)
		}
	}
	if shortest := (quiet + 2) * period; o.duration < shortest {
		return fmt.Errorf("a run needs at least %v", shortest)
	}
	if o.agents < 1 || o.runs < 1 {
		return errors.New("agents and runs must be at least 1")
	}
	return nil
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stresslab:", err)
		os.Exit(1)
	}
}
