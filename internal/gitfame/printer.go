package gitfame

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
)

type statisticOutput struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func toOutputDTO(stats []*authorStatistic) []statisticOutput {
	result := make([]statisticOutput, 0, len(stats))
	for _, stat := range stats {
		output := statisticOutput{
			Name:    stat.Name,
			Lines:   stat.Lines,
			Commits: len(stat.Commits),
			Files:   stat.Files,
		}
		result = append(result, output)
	}

	return result
}

var printers = map[string]func([]statisticOutput) error{
	"tabular":    printTabular,
	"csv":        printCSV,
	"json":       printJSON,
	"json-lines": printJSONLines,
}

func printResults(stats []*authorStatistic, format string) error {
	printer, ok := printers[format]
	if !ok {
		return fmt.Errorf("unknown format: %q", format)
	}

	if err := printer(toOutputDTO(stats)); err != nil {
		return fmt.Errorf("print results: %w", err)
	}
	return nil
}

func printTabular(data []statisticOutput) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	if _, err := fmt.Fprintln(w, "Name\tLines\tCommits\tFiles"); err != nil {
		return err
	}
	for _, line := range data {
		if _, err := fmt.Fprintf(w, "%v\t%v\t%v\t%v\n", line.Name, line.Lines, line.Commits, line.Files); err != nil {
			return err
		}
	}

	return w.Flush()
}

func printCSV(data []statisticOutput) error {
	w := csv.NewWriter(os.Stdout)

	if err := w.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		return err
	}
	for _, line := range data {
		err := w.Write([]string{line.Name, strconv.Itoa(line.Lines), strconv.Itoa(line.Commits), strconv.Itoa(line.Files)})
		if err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

func printJSON(data []statisticOutput) error {

	encoder := json.NewEncoder(os.Stdout)
	return encoder.Encode(data)
}

func printJSONLines(data []statisticOutput) error {
	buf := bufio.NewWriter(os.Stdout)
	encoder := json.NewEncoder(buf)

	for _, line := range data {
		err := encoder.Encode(line)
		if err != nil {
			return err
		}
	}

	return buf.Flush()
}
