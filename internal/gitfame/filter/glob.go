package filter

import (
	"fmt"
	"path/filepath"
)

func ValidatePatterns(patterns []string) error {
	for _, p := range patterns {
		if _, err := filepath.Match(p, ""); err != nil {
			return fmt.Errorf("pattern %q: %w", p, err)
		}
	}

	return nil
}

func matchedAnyPattern(patterns []string, path string) (bool, error) {
	for _, p := range patterns {
		matched, err := filepath.Match(p, path)
		if err != nil {
			return false, fmt.Errorf("pattern %q: %w", p, err)
		}

		if matched {
			return true, nil
		}
	}

	return false, nil
}
