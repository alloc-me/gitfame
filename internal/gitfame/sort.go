package gitfame

import (
	"cmp"
	"slices"
)

var comparators = map[string]func(a, b *authorStatistic) int{
	"lines":   func(a, b *authorStatistic) int { return cmp.Compare(b.Lines, a.Lines) },
	"commits": func(a, b *authorStatistic) int { return cmp.Compare(len(b.Commits), len(a.Commits)) },
	"files":   func(a, b *authorStatistic) int { return cmp.Compare(b.Files, a.Files) },
}

func sortStatistic(stats map[string]*authorStatistic, targetFold string) []*authorStatistic {
	statSlice := make([]*authorStatistic, 0, len(stats))
	for _, stat := range stats {
		statSlice = append(statSlice, stat)
	}

	mainCmp, exist := comparators[targetFold]
	if !exist {
		mainCmp = comparators["lines"]
	}

	slices.SortFunc(statSlice, func(a, b *authorStatistic) int {
		if c := mainCmp(a, b); c != 0 {
			return c
		}

		if c := cmp.Compare(b.Lines, a.Lines); c != 0 {
			return c
		}
		if c := cmp.Compare(len(b.Commits), len(a.Commits)); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Files, a.Files); c != 0 {
			return c
		}

		return cmp.Compare(a.Name, b.Name)
	})

	return statSlice
}
