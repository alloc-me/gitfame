package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func blame(ctx context.Context, dirPath, filePath, revision string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", "blame", "--porcelain", revision, "--", filePath)
	cmd.Dir = dirPath

	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git blame: %w", err)
	}
	return data, nil
}

func parseBlame(data []byte) map[string]*CommitContribution {
	text := strings.TrimSuffix(string(data), "\n")
	if len(text) == 0 {
		return make(map[string]*CommitContribution)
	}

	lines := strings.Split(text, "\n")

	result := make(map[string]*CommitContribution)
	expectHash := true
	var lastHash string
	for _, line := range lines {
		if expectHash {
			lastHash = strings.Fields(line)[0]
			if _, ok := result[lastHash]; !ok {
				result[lastHash] = &CommitContribution{}
			}

			result[lastHash].Lines++
			expectHash = false
			continue
		}

		if strings.HasPrefix(line, "\t") {
			expectHash = true
			continue
		}

		key, value, found := strings.Cut(line, " ")
		if found && key == "author" {
			result[lastHash].Author = value
		}

		if found && key == "committer" {
			result[lastHash].Committer = value
		}
	}

	return result
}
