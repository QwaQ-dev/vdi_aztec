package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// File is the runtime YAML configuration for all Oracle feeds.
type File struct {
	Feeds []FeedFile `yaml:"feeds"`
}
type FeedFile struct {
	ID              string       `yaml:"id"`
	Group           Group        `yaml:"group"`
	Decimals        int          `yaml:"decimals"`
	DeviationPct    float64      `yaml:"deviation_pct"`
	Heartbeat       string       `yaml:"heartbeat"`
	MaxAge          string       `yaml:"max_age"`
	MaxDeviationPct float64      `yaml:"max_deviation_pct"`
	MinSources      int          `yaml:"min_sources"`
	Sources         []SourceFile `yaml:"sources"`
}
type SourceFile struct {
	Provider string `yaml:"provider"`
	Symbol   string `yaml:"symbol"`
}

func LoadFeeds(path string) ([]Feed, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read feed config: %w", err)
	}
	var file File
	if err := yaml.Unmarshal(b, &file); err != nil {
		return nil, fmt.Errorf("parse feed config: %w", err)
	}
	if len(file.Feeds) == 0 {
		return nil, fmt.Errorf("feed config has no feeds")
	}
	out := make([]Feed, 0, len(file.Feeds))
	seen := map[string]bool{}
	for _, x := range file.Feeds {
		if x.ID == "" || seen[x.ID] {
			return nil, fmt.Errorf("feed id empty or duplicated: %q", x.ID)
		}
		seen[x.ID] = true
		if x.Decimals < 0 || x.Decimals > 18 {
			return nil, fmt.Errorf("feed %s: decimals must be 0..18", x.ID)
		}
		if len(x.Sources) == 0 {
			return nil, fmt.Errorf("feed %s: no sources", x.ID)
		}
		heartbeat, err := parseDuration(x.Heartbeat, time.Hour)
		if err != nil {
			return nil, fmt.Errorf("feed %s heartbeat: %w", x.ID, err)
		}
		maxAge, err := parseDuration(x.MaxAge, 10*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("feed %s max_age: %w", x.ID, err)
		}
		f := Feed{ID: x.ID, Group: x.Group, Decimals: x.Decimals, DeviationPct: x.DeviationPct, Heartbeat: heartbeat, MaxAge: maxAge, MaxDeviationPct: x.MaxDeviationPct, MinSources: x.MinSources, Sources: map[string]string{}}
		for _, src := range x.Sources {
			if src.Provider == "" || src.Symbol == "" {
				return nil, fmt.Errorf("feed %s: source provider and symbol required", x.ID)
			}
			if _, ok := f.Sources[src.Provider]; ok {
				return nil, fmt.Errorf("feed %s: duplicate provider %s", x.ID, src.Provider)
			}
			f.Sources[src.Provider] = src.Symbol
		}
		if f.MinSources <= 0 {
			f.MinSources = 2
		}
		if f.MaxDeviationPct <= 0 {
			f.MaxDeviationPct = 3
		}
		out = append(out, f)
	}
	return out, nil
}

func parseDuration(raw string, fallback time.Duration) (time.Duration, error) {
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid positive duration %q", raw)
	}
	return d, nil
}
