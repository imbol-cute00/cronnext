package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cronnext:", err)
		os.Exit(1)
	}
}

// run parses the expression and flags, then prints the upcoming runs.
func run(args []string, out io.Writer) error {
	var exprParts []string
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		exprParts = append(exprParts, args[0])
		args = args[1:]
	}

	fs := flag.NewFlagSet("cronnext", flag.ContinueOnError)
	fs.SetOutput(out)
	count := fs.Int("count", 5, "how many run times to print")
	from := fs.String("from", "", "start time in RFC3339, defaults to now")
	asJSON := fs.Bool("json", false, "print a JSON array instead of plain lines")
	if err := fs.Parse(args); err != nil {
		return err
	}

	expr := strings.Join(exprParts, " ")
	if strings.TrimSpace(expr) == "" {
		return fmt.Errorf("usage: cronnext \"0,15,30,45 * * * *\" --count 5")
	}
	schedule, err := ParseSchedule(expr)
	if err != nil {
		return err
	}

	start := time.Now()
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			return fmt.Errorf("bad --from value: %w", err)
		}
		start = parsed
	}
	if *count < 1 || *count > 100 {
		return fmt.Errorf("--count must be between 1 and 100")
	}

	runs := schedule.NextRuns(start, *count)
	if *asJSON {
		return writeJSON(out, runs)
	}
	for _, r := range runs {
		fmt.Fprintln(out, r.Format(time.RFC3339))
	}
	return nil
}

// writeJSON prints the runs as an indented array of RFC3339 strings.
func writeJSON(out io.Writer, runs []time.Time) error {
	stamps := make([]string, 0, len(runs))
	for _, r := range runs {
		stamps = append(stamps, r.Format(time.RFC3339))
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(stamps)
}
