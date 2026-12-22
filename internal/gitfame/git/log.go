package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func log(ctx context.Context, dirPath, filePath, revision string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", "--literal-pathspecs", "log", "-1", "--format=%H%n%an%n%cn", revision, "--", filePath)
	cmd.Dir = dirPath

	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	return data, nil
}

func lastCommitParser(data []byte) (map[string]*CommitContribution, error) {
	data = bytes.TrimSuffix(data, []byte("\n"))
	if len(data) == 0 {
		return make(map[string]*CommitContribution), nil
	}

	text := string(data)
	lines := strings.Split(text, "\n")

	if len(lines) != 3 {
		return nil, fmt.Errorf("invalid git log output: got %d files", len(lines))
	}

	contribution := &CommitContribution{}
	hash := lines[0]

	contribution.Author = lines[1]
	contribution.Committer = lines[2]

	result := map[string]*CommitContribution{hash: contribution}
	return result, nil
}
