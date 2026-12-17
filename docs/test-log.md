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
