package gitfame

import "github.com/alloc-me/gitfame/internal/gitfame/git"

type authorStatistic struct {
	Name    string
	Lines   int
	Commits map[string]struct{}
	Files   int
}

func mergeFileStatistics(totals map[string]*authorStatistic, contributions map[string]*git.CommitContribution, useCommitter bool) {
	authors := make(map[string]struct{})
	for commit, contr := range contributions {
		name := contr.Author
		if useCommitter {
			name = contr.Committer
		}

		stat, ok := totals[name]
		if !ok {
			stat = &authorStatistic{
				Name:    name,
				Commits: make(map[string]struct{}),
			}
			totals[name] = stat
		}

		stat.Commits[commit] = struct{}{}
		stat.Lines += contr.Lines
		if _, ok := authors[name]; !ok {
			authors[name] = struct{}{}
			stat.Files++
		}
	}
}
