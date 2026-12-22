package gitfame

import (
	"context"
	"fmt"

	"github.com/alloc-me/gitfame/internal/gitfame/git"
)

type fileResult struct {
	Contributions map[string]*git.CommitContribution
	Err           error
}

func worker(ctx context.Context, cfg Config, jobs chan string, results chan fileResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case path, ok := <-jobs:
			if !ok || ctx.Err() != nil {
				return
			}

			contributions, err := git.AnalyzeFile(ctx, cfg.Repository, cfg.Revision, path)
			if err != nil {
				err = fmt.Errorf("analyze %q: %w", path, err)
			}

			select {
			case results <- fileResult{Contributions: contributions, Err: err}:
			case <-ctx.Done():
				return
			}

			if err != nil {
				return
			}
		}
	}
}
