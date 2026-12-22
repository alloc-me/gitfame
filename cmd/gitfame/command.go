package main

import (
	"github.com/spf13/cobra"
	"github.com/alloc-me/gitfame/internal/gitfame"
)

var cfg = gitfame.Config{}

var rootCmd = &cobra.Command{
	Use: "gitfame",
	RunE: func(cmd *cobra.Command, args []string) error {
		return gitfame.Run(cfg)
	},
}

func init() {
	rootCmd.Flags().StringVar(&cfg.Repository, "repository", ".", "path to git repository")
	rootCmd.Flags().StringVar(&cfg.Revision, "revision", "HEAD", "pointer to commit")
	rootCmd.Flags().StringVar(&cfg.OrderBy, "order-by", "lines", "order results by: lines, commits, files")
	rootCmd.Flags().BoolVar(&cfg.UseCommitter, "use-committer", false, "use committer instead of author")
	rootCmd.Flags().StringVar(&cfg.Format, "format", "tabular", "output format: tabular, csv, json, json-lines")
	rootCmd.Flags().StringSliceVar(&cfg.Extensions, "extensions", []string{}, "comma-separated file extensions to include")
	rootCmd.Flags().StringSliceVar(&cfg.Languages, "languages", []string{}, "comma-separated languages to include")
	rootCmd.Flags().StringSliceVar(&cfg.Exclude, "exclude", []string{}, "glob patterns to exclude files")
	rootCmd.Flags().StringSliceVar(&cfg.RestrictTo, "restrict-to", []string{}, "glob patterns to restrict files to")
}
