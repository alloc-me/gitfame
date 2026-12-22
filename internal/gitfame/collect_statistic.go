package gitfame

import (
	"context"
	"runtime"
	"sync"
)

func collectStatistics(cfg Config, filePaths []string) (map[string]*authorStatistic, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	workerCount := min(runtime.GOMAXPROCS(0), len(filePaths))

	jobs := make(chan string)
	results := make(chan fileResult, workerCount)
	totals := make(map[string]*authorStatistic)

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			worker(ctx, cfg, jobs, results)
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)

		for _, path := range filePaths {
			select {
			case jobs <- path:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		if result.Err != nil {
			return nil, result.Err
		}

		mergeFileStatistics(
			totals,
			result.Contributions,
			cfg.UseCommitter,
		)
	}

	return totals, nil
}
