package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/archon-ai/archon/internal/closing"
	"github.com/spf13/cobra"
)

// closeErr maps closing errors to exit codes; review errors keep theirs.
func closeErr(err error) error {
	switch {
	case errors.Is(err, closing.ErrUsage):
		return usageErr(err)
	case errors.Is(err, closing.ErrNotReady):
		return &exitError{Code: 5, Err: err}
	}
	return reviewErr(err)
}

func newCloseCmd(stdout, stderr io.Writer) *cobra.Command {
	var change, decision string
	var check bool
	cmd := &cobra.Command{
		Use:   "close",
		Short: "Check a finished feature-route change, write its report and archive it",
		Long: "Checks that every task in feature.md is done, covers the requirements and records a commit of this branch, " +
			"that the Result is written and that the review the change needs has passed. Then it writes report.md and " +
			"review-summary.md, moves the folder to the archive, regenerates openspec/map.md and stages the closing commit. " +
			"It never commits. Exit codes: 5 not ready, 7 needs the user's decision.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(change); err != nil {
				return err
			}
			if cmd.Flags().Changed("decision") && decision == "" {
				return usageErr(errors.New("--decision is empty"))
			}
			dir, err := os.Getwd()
			if err != nil {
				return closeErr(err)
			}
			res, err := closing.Close(dir, closing.Options{Change: change, Decision: decision, Check: check, Now: time.Now()})
			if res != nil {
				for _, w := range res.Warnings {
					fmt.Fprintf(stderr, "Warning: %s\n", w)
				}
			}
			if err != nil {
				return closeErr(err)
			}
			if check {
				fmt.Fprintf(stdout, "Ready to close %s; nothing was written.\n", change)
				return nil
			}
			fmt.Fprintf(stdout, "Archived and staged: %s\nCommit: git commit -m \"chore(openspec): archive %s\"\nPull request body: %s/report.md\n",
				res.Archive, change, res.Archive)
			return nil
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageErr(err) })
	cmd.Flags().StringVar(&change, "change", "", "change name (required)")
	cmd.Flags().StringVar(&decision, "decision", "", "the user's words, verbatim, when the review is escalated or has no candidate; "+
		"it is recorded in the archive, and only the user can give it")
	cmd.Flags().BoolVar(&check, "check", false, "report everything that is missing without writing")
	return cmd
}
