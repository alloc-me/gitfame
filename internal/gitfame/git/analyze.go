package git

import "context"

type CommitContribution struct {
	Author    string
	Committer string
	Lines     int
}

func AnalyzeFile(ctx context.Context, repository, revision, filePath string) (map[string]*CommitContribution, error) {
	data, err := blame(ctx, repository, filePath, revision)
	if err != nil {
		return nil, err
	}

	if len(data) > 0 {
		return parseBlame(data), nil
	}

	data, err = log(ctx, repository, filePath, revision)
	if err != nil {
		return nil, err
	}

	result, err := lastCommitParser(data)
	if err != nil {
		return nil, err
	}
	return result, nil
}
