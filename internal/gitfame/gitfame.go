package gitfame

import (
	"github.com/alloc-me/gitfame/internal/gitfame/filter"
	"github.com/alloc-me/gitfame/internal/gitfame/git"
)

func Run(cfg Config) error {
	if err := validate(cfg); err != nil {
		return err
	}

	filePaths, err := git.ListFileNames(cfg.Repository, cfg.Revision)
	if err != nil {
		return err
	}

	filterOpts := filter.Options{
		Extensions: cfg.Extensions,
		Languages:  cfg.Languages,
		Exclude:    cfg.Exclude,
		Include:    cfg.RestrictTo,
	}

	matchedFiles, err := filter.Apply(filePaths, filterOpts)
	if err != nil {
		return err
	}

	statistic, err := collectStatistics(cfg, matchedFiles)
	if err != nil {
		return err
	}

	sortedStatistic := sortStatistic(statistic, cfg.OrderBy)

	err = printResults(sortedStatistic, cfg.Format)
	if err != nil {
		return err
	}

	return nil
}
