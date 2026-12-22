package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
)

func ListFileNames(dirPath, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-z", "-r", revision)
	cmd.Dir = dirPath

	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list git files: %w", err)
	}

	return getFileNames(data)
}

func getFileNames(row []byte) ([]string, error) {
	row = bytes.TrimSuffix(row, []byte{0x00})
	if len(row) == 0 {
		return []string{}, nil
	}

	byteParts := bytes.Split(row, []byte{0x00})

	fileNames := make([]string, 0, len(byteParts))
	for _, b := range byteParts {
		metadata, path, ok := bytes.Cut(b, []byte{'\t'})
		if !ok {
			return nil, errors.New("bad return from git ls-tree")
		}

		partsMeta := bytes.Fields(metadata)
		if len(partsMeta) != 3 {
			return nil, errors.New("bad return from git ls-tree")
		}

		if bytes.Equal(partsMeta[1], []byte("blob")) {
			fileNames = append(fileNames, string(path))
		}
	}

	return fileNames, nil
}
