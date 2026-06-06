package evaldiff

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Case struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

type Run struct {
	Name  string `json:"name"`
	Cases []Case `json:"cases"`
}

type Change struct {
	ID        string  `json:"id"`
	BaseScore float64 `json:"base_score"`
	NewScore  float64 `json:"new_score"`
	Delta     float64 `json:"delta"`
}

type Report struct {
	BaseName       string
	NewName        string
	Threshold      float64
	Regressions    []Change
	Improvements   []Change
	MissingFromNew []string
	AddedInNew     []string
	Unchanged      int
}

func CompareFiles(basePath, newPath string, threshold float64) (Report, error) {
	base, err := LoadRun(basePath)
	if err != nil {
		return Report{}, err
	}
	next, err := LoadRun(newPath)
	if err != nil {
		return Report{}, err
	}
	return Compare(base, next, threshold)
}

func LoadRun(path string) (Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Run{}, fmt.Errorf("read %s: %w", path, err)
	}
	run, err := ParseRun(data)
	if err != nil {
		return Run{}, fmt.Errorf("%s: %w", path, err)
	}
	if run.Name == "" {
		run.Name = filepath.Base(path)
	}
	return run, nil
}

func ParseRun(data []byte) (Run, error) {
	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return Run{}, fmt.Errorf("decode run: %w", err)
	}
	if err := validateRun(run); err != nil {
		return Run{}, err
	}
	return run, nil
}

func validateRun(run Run) error {
	seen := make(map[string]struct{}, len(run.Cases))
	for _, item := range run.Cases {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			return fmt.Errorf("case id is empty")
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate case id %q", id)
		}
		seen[id] = struct{}{}
		if math.IsNaN(item.Score) || math.IsInf(item.Score, 0) {
			return fmt.Errorf("case %q has a non-finite score", id)
		}
	}
	return nil
}

func Compare(base, next Run, threshold float64) (Report, error) {
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 {
		return Report{}, fmt.Errorf("threshold must be a non-negative number")
	}
	report := Report{
		BaseName:  base.Name,
		NewName:   next.Name,
		Threshold: threshold,
	}
	baseScores := make(map[string]float64, len(base.Cases))
	for _, item := range base.Cases {
		baseScores[item.ID] = item.Score
	}
	nextScores := make(map[string]float64, len(next.Cases))
	for _, item := range next.Cases {
		nextScores[item.ID] = item.Score
	}
	for _, item := range base.Cases {
		score, ok := nextScores[item.ID]
		if !ok {
			report.MissingFromNew = append(report.MissingFromNew, item.ID)
			continue
		}
		delta := score - item.Score
		change := Change{ID: item.ID, BaseScore: item.Score, NewScore: score, Delta: delta}
		switch {
		case delta < -threshold:
			report.Regressions = append(report.Regressions, change)
		case delta > threshold:
			report.Improvements = append(report.Improvements, change)
		default:
			report.Unchanged++
		}
	}
	for _, item := range next.Cases {
		if _, ok := baseScores[item.ID]; !ok {
			report.AddedInNew = append(report.AddedInNew, item.ID)
		}
	}
	sort.Slice(report.Regressions, func(i, j int) bool {
		if report.Regressions[i].Delta == report.Regressions[j].Delta {
			return report.Regressions[i].ID < report.Regressions[j].ID
		}
		return report.Regressions[i].Delta < report.Regressions[j].Delta
	})
	sort.Slice(report.Improvements, func(i, j int) bool {
		if report.Improvements[i].Delta == report.Improvements[j].Delta {
			return report.Improvements[i].ID < report.Improvements[j].ID
		}
		return report.Improvements[i].Delta > report.Improvements[j].Delta
	})
	sort.Strings(report.MissingFromNew)
	sort.Strings(report.AddedInNew)
	return report, nil
}
