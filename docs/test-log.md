# Test log

What each release went through before and after it was tagged: fuzzing campaigns and runs over the test
corpora. Entries are appended and never edited; a repeated run gets a new line. The log starts on 2026-12-03;
earlier runs (from 2026-11-21) are in the measurement table of [testing.md](testing.md), in Polish.

Fuzzing time is given as **core-hours**: wall-clock time × fuzzing processes, one process per core. A campaign
of "24 h (6 h × 4)" ran 6 hours on 4 cores; a campaign marked **wall-clock** ran its full time on the clock.
Runs on the slower Synology NAS count wall-clock time only.

## v0.2.0 (2026-12-17; library code as in `8bf5046`)

### Fuzzing

| Fuzzer | Where | From – to | Wall-clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `markdown.FuzzRender` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `bc9ca36` (library code unchanged up to `6409c5b`) | 2026-12-02 10:50 – 2026-12-03 10:50 | **24 h, wall-clock** | 10 | 240.0 | 21 961 501 777 | 3 634 | none |
| `markdown.FuzzRender` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64), `e3e80b2`, starting corpus from the `bc9ca36` campaign | 2026-12-16 14:40 – 18:40 | 4 h | 6 | 24.0 | 2 379 854 414 | 45 | none |
| `markdown.FuzzLookaheadMemo` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64), `e3e80b2` | 2026-12-16 14:40 – 18:40 | 4 h | 6 | 24.0 | 4 423 300 131 | 64 | none |
| `markdown.FuzzRender` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `8bf5046`, starting corpus from the `e3e80b2` campaign | 2026-12-16 21:52 – 2026-12-17 01:52 | 4 h | 6 | 24.0 | 2 387 678 231 | 19 | none |
| `markdown.FuzzLookaheadMemo` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `8bf5046`, starting corpus from the `e3e80b2` campaign | 2026-12-16 21:52 – 2026-12-17 01:52 | 4 h | 6 | 24.0 | 4 424 001 032 | 3 | none |

The two runs on `8bf5046` meet criterion K5 (24 core-hours for each fuzzer on the library code of the release,
`docs/adr/0012-fuzzing-on-release-candidate.md`). Each run was paused once after 22 s and resumed; the table counts
both parts. v0.2.0 was tagged on 2026-12-17.

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|

## v0.2.2 (2026-12-25; library code as in `7762d50`)

### Fuzzing

| Fuzzer | Where | From – to | Wall-clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `markdown.FuzzRender` | P16 (linux/amd64, i9-13980HX, go1.26.6), `7762d50`, fresh corpus | 2026-12-25 00:06 – 06:06 | 6 h | 8 | 24.0 (6 h × 8 × 8/16) | 1 916 721 251 | 3 427 | none |
| `markdown.FuzzLookaheadMemo` | P16 (linux/amd64, i9-13980HX, go1.26.6), `7762d50`, fresh corpus | 2026-12-25 00:06 – 06:06 | 6 h | 8 | 24.0 (6 h × 8 × 8/16) | 3 712 811 156 | 312 | none |

The two fuzzers ran at the same time, 16 processes in all; P16 counts only its 8 fast cores, so each fuzzer
gets 6 h × 8 × 8/16 = 24 core-hours. The two runs meet criterion K5 on the library code of `7762d50`
(`docs/adr/0012-fuzzing-on-release-candidate.md`). Three earlier campaigns on the way there (`4ad75cc`,
`efd549d`, `b69f037`) were withdrawn after less than an hour each because the library code changed again; they
are not counted. Short local runs of `tools/compare.FuzzDifferential` (up to 2 minutes each, `-parallel 2`) on
2026-12-24 and 2026-12-25 found no bug in `gomdgo`; the differences are rows 22, 33, 47, 49 and 50 of
[differences.md](differences.md). v0.2.2 was tagged on 2026-12-25.

## v0.2.1 (2026-12-21; library code as in `f36424e`)

### Fuzzing

| Fuzzer | Where | From – to | Wall-clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `markdown.FuzzRender` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `f36424e`, starting corpus from the `8bf5046` campaign | 2026-12-18 00:45 – 06:45 | 6 h | 4 | 24.0 | 2 453 296 020 | 44 | none |
| `markdown.FuzzLookaheadMemo` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `f36424e`, starting corpus from the `8bf5046` campaign | 2026-12-18 00:45 – 06:45 | 6 h | 4 | 24.0 | 4 213 901 041 | 1 | none |
| `tools/compare.FuzzDifferential` | M5 Pro (Apple M5 Pro, 15 cores, darwin/arm64, go1.26.6), `f36424e` | 2026-12-18 00:45 (14 s) | 14 s | 4 | 0.0 | 208 905 | – | 1 difference from `goldmark` (`* A\n\n  *\n\n  0`): `gomdgo` follows the specification, row 34 of [differences.md](differences.md) |

The two runs of `FuzzRender` and `FuzzLookaheadMemo` meet criterion K5 on the library code of `f36424e`
(`docs/adr/0012-fuzzing-on-release-candidate.md`). `FuzzDifferential` stops at the first difference; the difference
it found and fourteen more found in short local runs afterwards (up to 2 minutes each, `-parallel 2`) are all
documented in [differences.md](differences.md) (rows 40–47 and new examples in rows 13, 19, 23, 30, 34, 39); none of
them was a bug in `gomdgo`, so the library code did not change. v0.2.1 was tagged on 2026-12-21.
