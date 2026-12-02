# Fork performance audit on 2026-12-02

This audit compares the fork at `7b3a6446c845a12e9adf590ddac934db3047f0fe`
with upstream `a47487d3df729620b5bb907eae350ceea6317f65`. The fork worktree
was clean at the start. The two revisions differ in 44 production Go files.
That count includes behavior fixes and the fork's update policy.

## Current upstream comparison

The survey uses the repository's matched benchmark fixtures. Tests run on
Linux with Go 1.27.4 and vendored dependencies. Alternating runs use the same
CPU affinity, color settings, GC, and memory limit within each pair. A gain
means the median paired time is more than 5% lower. Cost shifted to another
operation and allocation changes are recorded separately.

180 of 185 cases with fork code clear the cutoff. The five remaining cases
are graph viewports. Two additional filename-escaping cases run identical
code on both revisions.

| Fork code | Evidence and outcome |
| --- | --- |
| Filtered navigation and selection | Count and range operations avoid building the unselected part of the list. All three navigation sizes clear the cutoff. Keep. |
| File trees and selection recovery | Flat builders, indexed tree construction, cached visible rows, range selection, and path-based recovery clear the cutoff in all 45 cases. The matrix includes both file panels, smaller lists, large directories, and cold selection. Keep. |
| Terminal redraw | Skip covered cells, write through the locked cell buffer, and fill blank rows in bulk. All ten view and GUI redraw cases clear the cutoff. Keep the rendering changes and the shared tcell cell lock. |
| Diff writer | In-place and off-screen writes, reserved cells, ASCII processing, and fast SGR handling pass the caller benchmarks. Isolated tests confirm gains from the ASCII paths and from the SGR path on ordinary colored input. Keep. |
| Text editor | Reuse layout through edits, use existing row coordinates for navigation, and render once per handled key. All 30 cases clear the cutoff. Keep. |
| Search | Prepare each query, reuse prefix and result storage, locate the current match without scanning earlier results, and reuse searchable rows during streamed writes. All 34 cases clear the cutoff. Keep. |
| Commit and branch markers | Render with ancestry cached by commit, subcommit, branch, and main-branch configuration. All 18 commit viewport cases clear the cutoff. Keep. |
| Commit graph | Dense column state, contiguous row cells, and worker limits each have cases above the cutoff in isolated comparisons. The full graph comparison covers the shared output slice as well. Keep. |
| Horizontal scroll | Reuse the widest rendered line until content changes. Real keyboard actions on large diffs clear the cutoff. Keep. |
| Stacked-branch drag | Keep cached drag rows while the commit and marker layout matches. Refresh, root-drop, and range-drop tests cover invalidation and correctness. The earlier drag trace shows the first motion populates the cache. [Previous merge review](Upstream-merge-2026-12-01.md) |
| Filename escaping | `EscapeSpecialChars` and its string replacer already match upstream. The path has no production customization to remove. |

The 50,000-line Git-colored writer is 46.5% faster in isolation. It allocates
198.8 MB and about 400,000 objects per operation, up from 190.0 MB and about
350,000 objects. The measured allocation total includes transient buffers.

## Follow-up comparisons

- **Graph worker count.** The first four-worker run measured losses of 22%
  for 120 narrow rows and 13% for eight branching rows. With Go pinned to
  four fixed cores, those results move to 1% slower and 2% faster. Six of
  eight cases clear the cutoff on those cores. The fork uses fewer allocations
  in every viewport case. Worker limits also improve small viewport timings
  at 16 workers when tested independently of the row and column changes.
- **Branch-marker refresh.** Repeated update-ref preparation over 50,000
  commits takes 2.71 ms on the fork and 13.58 ms upstream. Refreshing the
  commit model before each request puts both around 13.7 ms with the same
  allocations. The gain comes from reusing ancestry across requests.
- **Vendored ASCII fill.** The patch removes one allocation and saves about
  9 ns for a one-cell ASCII fill. It removes six allocations and 24 bytes
  from a redraw of six short or empty views. All four median paired times
  for those screens stay within 2% of the fork with upstream's fill restored.
  The fork now uses upstream's fill. The view-draw test allows one allocation
  for clearing blank rows. The fill test still checks rune encoding and the
  benchmark still measures fill allocations. Five paired runs with the
  final change confirm that all six redraw cases stay within 2% of the
  task-start code. The four short or empty cases each add six allocations
  and 24 bytes per redraw.
- **Horizontal scroll.** The controller's left and right key handlers with
  redraws take 0.77 ms on a stable 50,000-line diff, down from 50.32 ms with
  the upstream width scan. The same action pair after an overwrite takes
  25.17 ms, down from 49.89 ms. The fork still scans once after a write.
  The 100-line cases are within 5%. An earlier probe called `View.ScrollRight`
  directly and bypassed the controller's width clamp. The evidence retains
  that run and the controller results carry the comparison.

## Correctness dependencies

- The terminal-reader shutdown guard still prevents a suspended terminal from
  restarting with an outstanding read. Removing the guard fails the suspend
  test on the current tcell dependency. [Previous merge review](Upstream-merge-2026-12-02.md)
- The diff writer preserves copied text, terminal cursor accounting, colors,
  and line identities. Search follows a diff while a renderer is still writing
  and preserves navigation when content changes. Those behaviors use parts of
  the performance paths.
- The branch model publishes derived ancestry on the UI thread. Worktree
  eligibility and the commit-layout revision also protect drag destinations.
- The development-build update policy is outside the performance audit.

## Measurements and limits

The survey covers exercised package callers and headless redraws. It excludes
physical terminal latency, end-to-end cold startup, peak retained memory, and
the elapsed time of a full mouse drag. The recorded evidence includes all
paired samples, commands, overlays, fixture hashes, and binary hashes.
[Raw measurements](performance/fork-audit-2026-12-02.json)

The final fill restoration passes `just format`, `just build`,
`just unit-test`, `just lint`, `just e2e`, and `go test -race ./pkg/gocui`.
