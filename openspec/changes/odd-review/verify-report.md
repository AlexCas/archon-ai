# Verify Report: odd-review

**Date**: 2026-12-23. **Verdict**: PASS

| Check | Result |
|---|---|
| `go vet ./...` | clean |
| `go test ./...` | pass (two `internal/tui` tests need a non-root user; they fail only when run as root) |
| `go test -race ./internal/review` | pass |
| `gofmt -l` on changed packages | empty; 12 files that predate the change stay unformatted |
| `internal/workflow`, `internal/tui` vs `master` | unchanged |
| Smoke 12.5 on the integrated binary, scripted | steps 1, 2 and 4-10 pass |

Smoke step 3: prompt bytes are stable and hold no candidate content. The handoff to a live
`archon-verifier` on Claude and OpenCode was not run; findings were supplied by the script.

Delivery deviation: 4c-1 and 4c-2 landed as commits on one branch from the tracker, with
`master` merged in, and go to `master` in a single PR. The phases ran inline because the
session had no `archon-<phase>` agents installed.

## Judge round 1: FAIL, corrected

An independent judge found four blocking defects. Each was fixed with a failing test first,
except the prose one, which is pinned by a template test:

1. `ignore = all` in `.gitmodules` hid a submodule change and gave a false `pass`.
2. High-risk work that assess called passive could close without a review.
3. An added `"os/exec"` import was not a Security signal.
4. Change names containing `..` were accepted.

Also fixed: a tier raise on the same candidate was ignored, untyped errors exited 1 without a
message, file names ending in CR were hashed under another name, and the signals that the
design listed but the table lacked.

## Judge round 2: FAIL, corrected

The round 1 fixes held. Two older false passes in the content scan were found and fixed with a
failing test first:

1. Of two paths that differ only in case, one was never scanned.
2. An added line starting with `++` was skipped as a diff header.

Also fixed: findings JSON without a `findings` key, or with a repeated key, is rejected; a
deleted test no longer counts as a regression test. Accepted limit: an unstaged submodule move
is not seen until it is staged.

## Judge round 3: FAIL, corrected

The round 2 fixes held. One false pass was found and fixed with a failing test first: a
configured signal anchored with `^` was matched against the patch line including its `+`, so it
never fired (`$` missed CRLF files in the same way).

Also fixed: globs that can never match (`./x`, `x/`, `a//b`) are rejected, and a worktree file
that cannot be inspected is an error instead of being treated as deleted.

## Judge round 4: FAIL, retries exhausted

The round 3 fixes held. The judge found no false pass, but one crash: any error while freezing
the candidate (corrupt index, unreadable file) panicked instead of being reported. It is fixed
with a failing test first, together with a record written over the size cap that could not be
read back. **No judge has reviewed this last fix.** The three retries are used, so the change is
blocked until the user decides whether to judge it again or accept it.

## Judge round 5 (approved by the user): FAIL, corrected

The round 4 fixes held, with no false pass, crash or regression found. One spec requirement was
unmet: in a partial clone that lacks a base blob, `assess` failed instead of giving tier high.
It is fixed with a failing test first; `diff` still fails there and says to fetch the objects.
**No judge has reviewed this last fix.**
