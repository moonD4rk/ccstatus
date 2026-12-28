package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/moond4rk/ccstatus/internal/sample"
)

func newPreviewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "preview",
		Short: "Render your settings against sample data",
		Long: "Render the current settings.json against a sample Claude Code payload (the official docs'\n" +
			"full example, timestamps moved to now, with a sample git branch and diff) or against --input FILE,\n" +
			"so a layout can be tried without starting Claude Code.",
		RunE: runPreview,
	}
	cmd.Flags().String("input", "", "Payload file to render instead of the built-in sample")
	cmd.Flags().Int("width", 0, "Terminal width in columns (default: detected)")
	return cmd
}

func runPreview(cmd *cobra.Command, _ []string) error {
	input, _ := cmd.Flags().GetString("input")
	width, _ := cmd.Flags().GetInt("width")

	// One instant, in the whole seconds the payload counts in, for both the
	// sample's timestamps and the render, so the countdowns read the same on
	// every run.
	opts := renderOptions{width: width, now: time.Now().Truncate(time.Second)}
	if input == "" {
		opts.git = sample.Git{} // the sample's directories do not exist
		renderStatusLine(cmd.OutOrStdout(), cmd.ErrOrStderr(), sample.StatusLine(opts.now), nil, opts)
		return nil
	}
	data, err := os.ReadFile(filepath.Clean(input))
	if err != nil {
		return err
	}
	renderStatusLine(cmd.OutOrStdout(), cmd.ErrOrStderr(), data, nil, opts)
	return nil
}
