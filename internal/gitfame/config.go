package gitfame

import (
	"fmt"

	"github.com/alloc-me/gitfame/internal/gitfame/filter"
)

type Config struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Format       string
	Extensions   []string
	Languages    []string
	Exclude      []string
	RestrictTo   []string
}

func validate(cfg Config) error {
	if _, ok := printers[cfg.Format]; !ok {
		return fmt.Errorf("unknown format: %q", cfg.Format)
	}

	if _, ok := comparators[cfg.OrderBy]; !ok {
		return fmt.Errorf("unknown order-by: %q", cfg.OrderBy)
	}

	if err := filter.ValidatePatterns(cfg.Exclude); err != nil {
		return fmt.Errorf("invalid exclude: %w", err)
	}

	if err := filter.ValidatePatterns(cfg.RestrictTo); err != nil {
		return fmt.Errorf("invalid restrict-to: %w", err)
	}

	return nil
}
