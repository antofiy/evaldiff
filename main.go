package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/antofiy/evaldiff/internal/evaldiff"
)

func main() {
	basePath, newPath, threshold, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		fmt.Fprintln(os.Stderr, "usage: evaldiff base.json new.json --threshold 0.02")
		os.Exit(2)
	}

	report, err := evaldiff.CompareFiles(basePath, newPath, threshold)
	if err != nil {
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		os.Exit(2)
	}

	printReport(report)
	if len(report.Regressions) > 0 {
		os.Exit(1)
	}
}

func parseArgs(args []string) (string, string, float64, error) {
	threshold := 0.02
	var paths []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--threshold":
			i++
			if i >= len(args) {
				return "", "", 0, fmt.Errorf("--threshold needs a value")
			}
			value, err := parseThreshold(args[i])
			if err != nil {
				return "", "", 0, err
			}
			threshold = value
		case strings.HasPrefix(arg, "--threshold="):
			value, err := parseThreshold(strings.TrimPrefix(arg, "--threshold="))
			if err != nil {
				return "", "", 0, err
			}
			threshold = value
		case arg == "-h" || arg == "--help":
			return "", "", 0, fmt.Errorf("help requested")
		case strings.HasPrefix(arg, "-"):
			return "", "", 0, fmt.Errorf("unknown flag %q", arg)
		default:
			paths = append(paths, arg)
		}
	}
	if len(paths) != 2 {
		return "", "", 0, fmt.Errorf("expected two run files")
	}
	return paths[0], paths[1], threshold, nil
}

func parseThreshold(raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, fmt.Errorf("threshold must be a non-negative number")
	}
	return value, nil
}

func printReport(report evaldiff.Report) {
	fmt.Printf("base: %s\n", report.BaseName)
	fmt.Printf("new: %s\n", report.NewName)
	fmt.Printf("threshold: %.4f\n", report.Threshold)
	if len(report.Regressions) == 0 {
		fmt.Println("no regressions")
	}
	for _, change := range report.Regressions {
		fmt.Printf("REGRESSED %s %.4f -> %.4f (%+.4f)\n", change.ID, change.BaseScore, change.NewScore, change.Delta)
	}
	for _, change := range report.Improvements {
		fmt.Printf("IMPROVED %s %.4f -> %.4f (%+.4f)\n", change.ID, change.BaseScore, change.NewScore, change.Delta)
	}
	for _, id := range report.MissingFromNew {
		fmt.Printf("MISSING %s\n", id)
	}
	for _, id := range report.AddedInNew {
		fmt.Printf("ADDED %s\n", id)
	}
	if report.Unchanged > 0 {
		fmt.Printf("unchanged: %d\n", report.Unchanged)
	}
}
