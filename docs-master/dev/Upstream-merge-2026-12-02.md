# Upstream integration on 2026-12-02

Upstream adds mouse resizing for side panels, a new tcell version, update
notices, and fixes for undo, parent-directory config, and diff navigation.
The fork shows release notices for development builds and keeps in-place
updates for release installations that support them.

## Revisions

- Task start and pre-merge fork `fa07c42c0d027903a065a627d360a29745b89142`
- Upstream `a47487d3df729620b5bb907eae350ceea6317f65`
- Merge base `78ea0861d982a29d5d6d4e6060720d0165d8c7fa`

The task started with a clean worktree. Of 341 paths changed by the fork since
the merge base, 322 match the pre-merge fork byte for byte. The other paths
carry the fork's workflow and documentation, UI wiring and tests, or its three
vendored tcell patches into the new upstream code. `AGENTS.md` was the only
text conflict. Its resolution keeps the fork's commit workflow and adds the
upstream race-check instruction.

## Correctness

The pre-merge fork passes `just unit-test` and `just e2e`. The merge passes
`just format`, `just generate`, `just build`, `just unit-test`, `just lint`,
`just e2e`, `just e2e-race`, and `go test -race ./... -short`. The Windows
amd64 cross-build succeeds.

- The tcell dependency moved to `github.com/stefanhaller/tcell/v3`. Its cell
  batching, ASCII rectangle fill, and terminal-read shutdown guard retain the
  fork's implementations. The delayed-read test disables terminal negotiation
  to isolate the shutdown guard. It fails when run with the upstream tcell
  source that omits the guard.
- Panel resizing uses upstream's mouse interceptor. An existing view capture
  keeps ownership of its gesture, including stacked-branch and diff drags.
- Development builds based on a release still receive update notices. Both
  the menu and the installer enforce the replacement policy. The tests use
  a local release server and verify that the development executable stays
  intact.

## Performance

The paired runs use Go 1.27.4, one Go worker, and the same CPU within each
pair. The 250 ms recheck uses a second CPU. The table gives median times.

| Workload | Pre-merge fork | Merge |
| --- | ---: | ---: |
| Headless redraw, 160 × 48 | 724 µs | 518 µs |
| Stable horizontal scroll and redraw pair, 50,000 rows | 3.71 ms | 1.55 ms |
| Horizontal scroll and redraw after overwriting one of 50,000 rows | 15.68 ms | 10.56 ms |
| Same overwrite with search active | 106.77 ms | 114.54 ms |
| Colored diff ingestion, 50,000 lines, isolated | 206 ms | 189 ms |
| Colored diff ingestion after the fixed-iteration scroll batch | 162 ms | 171 ms |
| Wrap 500 lines with hyperlinks | 6.98 ms | 2.62 ms |

The redraw uses about 25.5 KB and 1,953 allocations per operation, down from
185.6 KB and 6,279 allocations. Its ASCII fill still allocates zero bytes.
Viewport math adds 16 bytes per call and keeps the allocation count at 124.
Plain and colored wrapping timings stay within 4% in the recheck. The
hyperlink case produces fewer rows because escape bytes no longer consume
viewport columns. Commit viewport, graph viewport, editor input, and model
ancestry benchmarks retain their allocation counts.

The cold-scroll difference changes direction between CPU sets. The writer
takes 16–22% longer when the benchmarks choose iteration counts after running
several scroll cases in the same process. With fixed iterations, the median
paired difference is 5% slower after scrolling and 6% faster in isolation.
With garbage collection disabled, the isolated difference is within 2%.
Those measurements leave open the effect of prior allocations on live
producer-to-view latency. [Raw measurements](performance/upstream-merge-2026-12-02.json)

## Coverage

| Area | Checks |
| --- | --- |
| Terminal, diff, and search | Suspend and resume, mouse capture and interception, horizontal scrolling, resized main-view rerendering, hyperlink wrapping, streamed search, copied diff text, and configured diff actions |
| Stacked branches and graph | Root and range drops, refresh during drag, branch markers, graph rendering, and ancestry refresh |
| Layout and editor | Portrait and landscape sizing, resize persistence and reload, viewport redraw, and commit-description input |
| Config, updates, and undo | Tracked parent config at startup and reload, release notices and installation policy, and undo for cherry-picks, merges, resets, reverts, and pulls |

The performance probes exclude physical terminal and mouse latency, the full
resize gesture, update and config network or process timing, and peak retained
memory. The executed suites use Linux and Git 2.56.1. Windows validation
covers compilation.
