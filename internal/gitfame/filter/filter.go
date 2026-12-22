package filter

import (
	"path/filepath"

	"github.com/alloc-me/gitfame/internal/gitfame/extensions"
)

type Options struct {
	Extensions []string
	Languages  []string
	Include    []string
	Exclude    []string
}

func Apply(paths []string, opts Options) ([]string, error) {
	extFilter, err := extensions.BuildFilterSet(opts.Extensions, opts.Languages)
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(paths))
	for _, p := range paths {
		matched, err := match(p, extFilter, opts)
		if err != nil {
			return nil, err
		}

		if matched {
			result = append(result, p)
		}
	}

	return result, nil
}

func match(path string, extFilter map[string]struct{}, opts Options) (bool, error) {
	if len(extFilter) > 0 {
		fileExt := filepath.Ext(path)
		if _, ok := extFilter[fileExt]; !ok {
			return false, nil
		}
	}

	excluded, err := matchedAnyPattern(opts.Exclude, path)
	if err != nil || excluded {
		return false, err
	}

	if len(opts.Include) == 0 {
		return true, nil
	}

	return matchedAnyPattern(opts.Include, path)
}
