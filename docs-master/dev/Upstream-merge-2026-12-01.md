# Upstream integration on 2026-12-01

The merge brings in horizontal mouse scrolling, stacked-branch reordering,
linked-worktree path filtering, patch-builder race fixes, and double-click
staging. It also picks up the worktree star alignment, Fedora instructions,
sponsor list, and upstream contribution guidance.

## Pinned inputs

- Task start and pre-merge fork: `f3092fd2f4b4ba7b52945aa254e0a165880af693`
- Upstream: `78ea0861d982a29d5d6d4e6060720d0165d8c7fa`
- Merge base: `10f045b8f93232a03e8522f924e65681b0b210d8`

The worktree started clean. Upstream and the fork changed 62 and 333 paths
from the merge base, with nine overlapping paths. The only textual conflict
was in `AGENTS.md`. The resolution keeps the fork's local workflow and adds
the upstream rules for synchronization, worktree paths, and interface checks.
The clean merge of `commits.go` needed the `branchstack` import for the new
branch eligibility call.

## Correctness

The merge passes `just format`, `just generate`, `just build`,
`just unit-test`, `just e2e`, and `just lint`. Go 1.27.4 and Git 2.56.1
pass the race-enabled unit and full headless integration suites.

The concurrent patch probe reports a data race on the fork and passes on the
merge. The configured Delta producer-to-view probe copies, edits, and stages
a Unicode line on both snapshots.

## Performance

The uncached merge took 38.8 ms for two horizontal keyboard actions and two
headless redraws on a stable 50,000-line diff. With search active, the pair
took 40.8 ms. Each action scanned every rendered cell.

The table gives medians from three alternating pairs after warming the
cache. The after-write cases overwrite the last row before each action pair,
which invalidates the cache and includes the next scan.

| 50,000-line diff workload | Pre-merge fork | Merge |
| --- | ---: | ---: |
| Stable content | 1.24 ms | 1.23 ms |
| Stable content with search | 1.99 ms | 1.55 ms |
| After a write | 1.20 ms | 20.36 ms |
| After a write with search | 1.31 ms | 20.40 ms |

With 50,000 loaded commits, preparing update-ref rows takes 2.74 ms and
allocates 1.20 MB on the merge. Upstream takes 13.67 ms and 6.45 MB for the
same preparation. The merge still builds an index-aligned slice on each
request. On the fork comparison, the rechecked 40-row commit viewport stays
within about 5% of the paired timings at 10,000 and 100,000 loaded commits. Its
allocation counts stay the same.

The rechecked colored-diff writer and ancestry refresh each have a paired
median ratio within 1% of the fork, with the same allocation counts.
Graph viewport allocation counts also match at one and four workers. Graph
timings varied across CPU sets and did not show a consistent change.

Listing a 1,000-file patch takes 288 µs and allocates 168 KB with the
synchronized snapshot. The fork takes 217 µs and 49 KB. Rendering the patch
from those entries takes 0.27 ms instead of 1.39 ms.

The raw runs include baseline and merge logs, fixtures, commands, binary
hashes, and all samples. [Validation evidence](performance/upstream-merge-2026-12-01.json)

## Coverage

| Fork path | Integration and checks |
| --- | --- |
| Commit and subcommit markers, graph layout, and model refresh | Commit rendering and the new update-ref rows use the model's cached local-main ancestry. Unit tests cover commit, branch, and main-name changes and the treatment of branches checked out in another worktree. Headless tests move commits with keys and drag them across stack boundaries. |
| Search, diff rendering, direct writes, and copied content | The view computes its widest rendered line on the first clamp after a change. Scrolls on stable content reuse that width. Tests check the right edge, appends, overwrites, off-screen swaps, Unicode width, wrapping, gutter changes, and copied content. The search refresh and Delta metadata paths retain their existing code. |
| Working-file and commit-file trees | The existing tree builders and selection model serve the new linked-worktree path and double-click callers. Integration tests cover relative CLI paths from a subdirectory, absolute CLI paths in a linked worktree, files and directories, and the difference between pressing Enter and double-clicking. |
| In-tree terminal, editor, and task dispatch | The wheel gate adds axis selection before mouse dispatch. Tests cover wheel direction changes, branch and diff scrolling, and scrolling an unfocused diff. The editor and task dispatch implementations retain their fork versions. |
| Custom patch materialization | Readers use synchronized patch entries, and moves to earlier commits use one patch for both applications. Race and integration checks exercise rendering, staging, moving, and creating commits from a patch. |

The measurements cover keyboard scroll and redraw, update-ref row preparation,
commit viewport rendering, patch snapshots, and diff ingestion. They exclude
physical trackpad timing, large branch-list scrolls, full drag latency, peak
retained memory, Windows, and the hosted CI toolchain and Git matrix.

## Sol review

GPT-6.2 Sol reviewed the merge in four rounds at `xhigh`. The fourth round
approved the current behavior diff. The loop used its data-loss extension
because the third round found a root-range drop that could move branch refs.

| Finding | Outcome | Evidence |
| --- | --- | --- |
| S1, blocker | Fixed | Root drops cannot leave update-ref todos before Git's first pick. The headless test covers an upward drop and two markers at the root. |
| S2, should | Fixed | A refresh preserves a drag when its commit and marker rows match. It cancels the drag when either layout changes. The branch-deletion reproduction no longer panics. |
| S3, should | Fixed | The drag caches marker groups and their formatted rows. Five traced mouse motions computed the groups `1,0,1,0,0` times. The first motion of each drag populated the cache. |
| S4, nit | Follow-up | From `pkg/app`, Git finds 397 README commits with `:(top)README.md`. The startup filter path matches zero commits. |
| N1, nit | Declined | Layout validation makes the release-time identity scan redundant, but the scan is harmless. Removing it would widen the behavior change. |
| N2, blocker | Fixed | A range that includes the root cannot split the markers on its newest commit. The reproduction panicked with destination index 3 in a three-commit list before the fix. |

The focused drag tests, the focused race test, `just generate`, `just format`,
`just build`, `just unit-test`, `just lint`, and the full headless integration
suite pass after the fixes. Both crash reproductions use the headless mouse
driver.
