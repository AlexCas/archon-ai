package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/archon-ai/archon/internal/review"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const reviewLong = "Deterministic ODD review controller. " + review.LimitsSentence

func usageErr(err error) error { return &exitError{Code: 2, Err: err} }

// reviewErr maps review package errors to the documented exit codes.
func reviewErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, review.ErrInvalidBase), errors.Is(err, review.ErrLowerTier), errors.Is(err, review.ErrInvalidTier), errors.Is(err, review.ErrConfig), errors.Is(err, review.ErrUnknownLens):
		return usageErr(err)
	case errors.Is(err, review.ErrFindingsRejected):
		return &exitError{Code: 3, Err: err}
	case errors.Is(err, review.ErrNoCandidate):
		return &exitError{Code: 4, Err: err}
	case errors.Is(err, review.ErrBurned):
		return &exitError{Code: 6, Err: err}
	case errors.Is(err, review.ErrNeedsDecision):
		return &exitError{Code: 7, Err: err}
	case errors.Is(err, review.ErrConflict):
		return &exitError{Code: 8, Err: err}
	}
	return &exitError{Code: 1, Err: err} // printed: an untyped error would exit silently
}

// requireChange rejects an empty or invalid change name. There is no fallback
// to an ambient active change: authority verbs name their change explicitly.
func requireChange(name string) error {
	if name == "" {
		return usageErr(errors.New("--change is required"))
	}
	return checkChange(name)
}

// resolveBase returns the freeze options for an active record: its stored
// base_ref, re-resolved without trust. With no record the default base applies.
func resolveBase(rec *review.Record) review.Options {
	if rec == nil {
		return review.Options{}
	}
	return review.Options{Base: rec.BaseRef, Stored: true}
}

// activeRecord loads the active record of change, or nil when there is none.
func activeRecord(dir, change string) (*review.Record, error) {
	if change == "" {
		return nil, nil
	}
	rec, err := review.ReadRecord(dir, change)
	if errors.Is(err, review.ErrNoRecord) {
		return nil, nil
	}
	return rec, err
}

// verifyExit maps a verdict to the documented exit code.
func verifyExit(v review.Verdict) int {
	switch v {
	case review.VPass:
		return 0
	case review.VBurned:
		return 6
	case review.VEscalated:
		return 7
	}
	return 5
}

// stdioIsTerminal reports whether both stdin and stdout are terminals. It is a
// variable so tests can fake it. It cannot be bypassed by a flag or env var,
// but an agent can still allocate a pseudo-terminal: it prevents accidental or
// silent resets, it is not a security boundary.
var stdioIsTerminal = func(in io.Reader, out io.Writer) bool {
	fi, ok := in.(*os.File)
	fo, ok2 := out.(*os.File)
	return ok && ok2 && term.IsTerminal(int(fi.Fd())) && term.IsTerminal(int(fo.Fd()))
}

// confirmRestart requires a terminal and the change name typed back by the user.
func confirmRestart(in io.Reader, stdout io.Writer, change string) error {
	cmdLine := "archon review start --change " + change + " --restart"
	if !stdioIsTerminal(in, stdout) {
		return &exitError{Code: 7, Err: fmt.Errorf("%w: --restart needs an interactive terminal; the user runs: %s", review.ErrNeedsDecision, cmdLine)}
	}
	fmt.Fprintf(stdout, "This archives the review of %q and starts a new one. Type the change name to confirm: ", change)
	line, _ := bufio.NewReader(io.LimitReader(in, 256)).ReadString('\n')
	if strings.TrimSpace(line) != change {
		return &exitError{Code: 7, Err: fmt.Errorf("%w: the typed name did not match; nothing was changed", review.ErrNeedsDecision)}
	}
	return nil
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		arg := args[0]
		if len(arg) > 40 {
			arg = arg[:40] + "..."
		}
		return usageErr(fmt.Errorf("%s takes no arguments, got %q", cmd.Name(), arg))
	}
	return nil
}

// printReport writes the text render produces for the working directory. On
// error nothing reaches stdout.
func printReport(stdout io.Writer, render func(dir string) (string, error)) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	out, err := render(dir)
	if err != nil {
		return reviewErr(err)
	}
	_, err = io.WriteString(stdout, out)
	return err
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
	cmd := &cobra.Command{Use: "review", Short: "Deterministic review of a frozen candidate", Long: reviewLong}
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
			rec, err := activeRecord(dir, diffChange)
			if err != nil {
				return reviewErr(err)
			}
			out, err := review.Diff(dir, resolveBase(rec))
			if err != nil {
				return reviewErr(err)
			}
			_, err = io.WriteString(stdout, out)
			return err
		},
	}
	diff.Flags().StringVar(&diffChange, "change", "", "change name")

	long := func(what string) string { return what + " " + review.LimitsSentence }
	var sChange, sBase, sTier string
	var sRestart bool
	start := &cobra.Command{
		Use:   "start",
		Short: "Freeze the candidate and bind a review record",
		Long:  long("Freezes the candidate and binds a record to the change, base, candidate, tier and lens plan."),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(sChange); err != nil {
				return err
			}
			if _, err := review.Raise(review.Passive, sTier); err != nil {
				return usageErr(err)
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			o := review.StartOptions{Base: sBase, Tier: sTier}
			var rec *review.Record
			if sRestart {
				if err := confirmRestart(cmd.InOrStdin(), stdout, sChange); err != nil {
					return err
				}
				rec, err = review.Restart(dir, sChange, o)
			} else {
				rec, err = review.Start(dir, sChange, o)
			}
			if err != nil {
				return reviewErr(err)
			}
			fmt.Fprintf(stdout, "candidate: %s\ntier: %s\nlenses: %s\n", rec.Candidate.ID, rec.Tier, strings.Join(rec.Lenses, ","))
			return nil
		},
	}
	start.Flags().StringVar(&sChange, "change", "", "change name (required)")
	start.Flags().StringVar(&sBase, "base", "", "base ref (default: default branch)")
	start.Flags().StringVar(&sTier, "tier", "", "raise the tier: passive|medium|high")

	start.Flags().BoolVar(&sRestart, "restart", false, "archive the active record and start over (needs an interactive terminal and the typed change name; "+
		"an agent can fake a terminal, so this only prevents accidental or silent resets, it is not a security boundary)")

	var rChange, rLens, rFindings string
	record := &cobra.Command{
		Use:   "record",
		Short: "Validate and store the findings of one lens",
		Long:  long("Validates findings for one lens from a file or stdin and stores them; the verdict is recomputed, never read from input."),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(rChange); err != nil {
				return err
			}
			if rLens == "" || rFindings == "" {
				return usageErr(errors.New("--lens and --findings are required"))
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			data, err := review.ReadFindingsFile(rFindings, cmd.InOrStdin())
			if err != nil {
				return reviewErr(err)
			}
			return reviewErr(review.RecordLens(dir, rChange, rLens, data))
		},
	}
	record.Flags().StringVar(&rChange, "change", "", "change name (required)")
	record.Flags().StringVar(&rLens, "lens", "", "lens id (required)")
	record.Flags().StringVar(&rFindings, "findings", "", "findings JSON path, or - for stdin (required)")

	var vChange string
	verify := &cobra.Command{
		Use:   "verify",
		Short: "Recompute the verdict; exits 0 only for an unburned pass",
		Long:  long("Recomputes the verdict from the live candidate; exits 0 only for an unburned pass."),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(vChange); err != nil {
				return err
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			out, _, err := review.Verify(dir, vChange)
			if err != nil {
				return reviewErr(err)
			}
			fmt.Fprintln(stdout, out.Verdict)
			if code := verifyExit(out.Verdict); code != 0 {
				return &exitError{Code: code, Err: fmt.Errorf("verdict: %s", out.Verdict)}
			}
			return nil
		},
	}
	verify.Flags().StringVar(&vChange, "change", "", "change name (required)")

	var tChange string
	var tJSON bool
	status := &cobra.Command{
		Use:   "status",
		Short: "Report the recomputed verdict (read-only)",
		Long:  long("Reports the recomputed verdict, cycle outcome, tier and lenses; it writes nothing and always exits 0 when a report is produced."),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(tChange); err != nil {
				return err
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			st, err := review.Status(dir, tChange)
			if err != nil {
				return reviewErr(err)
			}
			if tJSON {
				b, err := json.MarshalIndent(st, "", "  ")
				if err == nil {
					fmt.Fprintln(stdout, string(b))
				}
				return err
			}
			fmt.Fprintf(stdout, "verdict: %s\ncycle_outcome: %s\ncandidate: %s\ntier: %s\nlenses: %s\n",
				st.Verdict, st.CycleOutcome, st.Candidate, st.Tier, strings.Join(st.Lenses, ","))
			if st.Verdict == review.VEscalated {
				fmt.Fprintln(stdout, review.ErrNeedsDecision)
			}
			fmt.Fprintln(stdout, st.Limits)
			return nil
		},
	}
	status.Flags().StringVar(&tChange, "change", "", "change name (required)")
	status.Flags().BoolVar(&tJSON, "json", false, "emit JSON")
	var cChange, cTier string
	correct := &cobra.Command{
		Use:   "correct",
		Short: "Open the one bounded correction after a failing cycle",
		Long: long("Allowed once, only after a cycle that failed on its findings. Re-freezes the candidate, may raise the tier, never lowers it, " +
			"and clears the findings so every lens runs again; the old cycle moves to history. A second failure escalates."),
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(cChange); err != nil {
				return err
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			rec, err := review.Correct(dir, cChange, cTier)
			if err != nil {
				return reviewErr(err)
			}
			fmt.Fprintf(stdout, "candidate: %s\ntier: %s\nlenses: %s\n", rec.Candidate.ID, rec.Tier, strings.Join(rec.Lenses, ","))
			return nil
		},
	}
	correct.Flags().StringVar(&cChange, "change", "", "change name (required)")
	correct.Flags().StringVar(&cTier, "tier", "", "raise the tier: passive|medium|high")

	var pChange, pLens string
	prompt := &cobra.Command{
		Use:   "prompt",
		Short: "Print the handoff text of one lens (read-only)",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(pChange); err != nil {
				return err
			}
			return printReport(stdout, func(dir string) (string, error) { return review.LensPrompt(dir, pChange, pLens) })
		},
	}
	prompt.Flags().StringVar(&pChange, "change", "", "change name (required)")
	prompt.Flags().StringVar(&pLens, "lens", "", "lens id: M1, R1, R2, R3 or R4 (required)")

	var mChange string
	summary := &cobra.Command{
		Use:   "summary",
		Short: "Print the counts-only summary for the archive (read-only)",
		Long:  long("Prints tier, lenses run, finding counts and the live verdict, without finding text or locations. Run it before the archive edits any file."),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireChange(mChange); err != nil {
				return err
			}
			return printReport(stdout, func(dir string) (string, error) { return review.Summary(dir, mChange) })
		},
	}
	summary.Flags().StringVar(&mChange, "change", "", "change name (required)")

	cmd.AddCommand(assess, diff, start, record, verify, status, correct, prompt, summary)
	return cmd
}
