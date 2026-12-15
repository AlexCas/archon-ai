package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/archon-ai/archon/internal/review"
	"github.com/spf13/cobra"
)

const reviewLong = "Deterministic ODD review controller. " + review.LimitsSentence

func usageErr(err error) error { return &exitError{Code: 2, Err: err} }

// reviewErr maps review package errors to the documented exit codes.
func reviewErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, review.ErrInvalidBase), errors.Is(err, review.ErrLowerTier), errors.Is(err, review.ErrInvalidTier):
		return usageErr(err)
	case errors.Is(err, review.ErrNoCandidate):
		return &exitError{Code: 4, Err: err}
	}
	return err
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageErr(fmt.Errorf("%s takes no arguments, got %q", cmd.Name(), args[0]))
	}
	return nil
}

func checkChange(name string) error {
	if name == "" {
		return nil
	}
	if err := review.ValidateChange(name); err != nil {
		return usageErr(err)
	}
	return nil
}

func newReviewCmd(stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{Use: "review", Short: "Deterministic ODD review: assess and diff", Long: reviewLong}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageErr(err) })

	var change, base, tier string
	var asJSON bool
	assess := &cobra.Command{
		Use:   "assess",
		Short: "Classify the frozen candidate and plan lenses (read-only)",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkChange(change); err != nil {
				return err
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			rep, err := review.Assess(dir, change, review.Options{Base: base}, tier)
			if err != nil {
				return reviewErr(err)
			}
			if asJSON {
				b, err := rep.JSON()
				if err == nil {
					fmt.Fprintln(stdout, string(b))
				}
				return err
			}
			id := "none"
			if c, ok := rep.Candidate.(*review.Candidate); ok {
				id = c.ID
			}
			fmt.Fprintf(stdout, "candidate: %s\ntier: %s\nlenses: %s\n", id, rep.Tier, strings.Join(rep.Lenses, ","))
			for _, c := range rep.Categories {
				fmt.Fprintf(stdout, "category: %s (%s)\n", c.ID, strings.Join(c.Reasons, "; "))
			}
			for _, r := range rep.FullyAssessable.Reasons {
				fmt.Fprintf(stdout, "not fully assessable: %s\n", r)
			}
			fmt.Fprintln(stdout, rep.Limits)
			return nil
		},
	}
	assess.Flags().StringVar(&change, "change", "", "change name")
	assess.Flags().StringVar(&base, "base", "", "base ref (default: default branch)")
	assess.Flags().StringVar(&tier, "tier", "", "raise the tier: passive|medium|high")
	assess.Flags().BoolVar(&asJSON, "json", false, "emit JSON")

	var diffChange string
	diff := &cobra.Command{
		Use:   "diff",
		Short: "Print the frozen candidate patch as labelled data (read-only)",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkChange(diffChange); err != nil {
				return err
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			out, err := review.Diff(dir, review.Options{})
			if err != nil {
				return reviewErr(err)
			}
			_, err = io.WriteString(stdout, out)
			return err
		},
	}
	diff.Flags().StringVar(&diffChange, "change", "", "change name")
	cmd.AddCommand(assess, diff)
	return cmd
}
