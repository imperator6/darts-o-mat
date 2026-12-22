# Simplify the migrated views and reduce rendering costs

**Goal** — Render the same board with less work, especially late in a game.
Separate changes to the views, htmlements and game-log lookups so we can
attribute each improvement. The companion plan is in `htmlements/PLAN.md`
under “Spielhistorie nach der Migration”.

## Baseline

Run from the repository root with the pinned dependency. Compare the same
machine and Go version. Use separate checkouts for historical revisions.

```sh
GOWORK=off go test -run '^$' -bench 'BenchmarkTargetGames/around_the_clock/.*/render' -cpu=1 -count=3 -benchtime=500ms -benchmem ./internal/server/frontend/view
```

Median on 2026-12-21. [BenchmarkTargetGames](../../internal/server/frontend/view/targetgames_bench_test.go)
renders the full board with the keypad to `io.Discard`. Replay is separate.

| Around the Clock | templ `e530ff6` | htmlements `20b6899` | Temporary overlay |
|---|---:|---:|---:|
| 2 rounds | 210 µs | 389 µs | 375 µs |
| 100 rounds | 2.97 ms | 5.49 ms | 4.75 ms |
| 100 rounds, MB/op | 1.00 | 2.51 | 1.94 |
| 100 rounds, allocs/op | 14,783 | 20,657 | 17,246 |

At 100 rounds the history table body accounted for about 85% of CPU samples,
anchor rendering for 32% and allocation for 38%. These cumulative costs overlap.
The overlay passed frontend tests and cut time by 13% and bytes by 23% at
100 rounds. It combined several changes and was not committed.

## 1. Simplify the views first

- [x] Reproduce the overlay in [game_history.go](../../internal/server/frontend/view/game_history.go).
  Pass `Texts` to `dartLink` and the existing context to history rows rather
  than capturing a `GameView` in a `WithContext` callback per dart or row.
  Build the short list of darts directly and skip unused leg separators before
  creating components. Apply the same pattern to X01, training, cricket and
  free throw, including shared callers such as bull-off.

  The shared history now uses `turn.Visit` for the common columns. All 48
  English and German HTML fixtures matched byte for byte. Paired runs with
  `-bench 'BenchmarkTargetGames/.*/.*/render'` (medians, same settings as above):

  | Discipline | Rounds | Time before → after | B/op before → after | Allocs/op before → after |
  |---|---:|---:|---:|---:|
  | Around the Clock | 2 | 396 → 362 µs | 172,901 → 157,597 | 1,535 → 1,436 |
  | Around the Clock | 100 | 5.31 → 4.27 ms | 2,513,348 → 1,852,121 | 20,656 → 17,217 |
  | Segment training | 2 | 386 → 392 µs | 170,079 → 155,101 | 1,487 → 1,400 |
  | Segment training | 100 | 5.30 → 4.72 ms | 2,510,523 → 1,849,635 | 20,608 → 17,181 |

- [x] Review the migration patterns in both frontends. The initial inventory
  found 108 `WithContext` calls and 93 empty fragment initializers. Keep
  context at render boundaries; use `m.If` for cheap optional children and
  ordinary Go branches for expensive or unsafe expressions. Avoid building
  empty rows only to append them.

  Compared with `86ecbee`, removed 54 `WithContext` wrappers and 17 empty
  fragment initializers. Keep deferred rendering for optional subtrees such
  as the keypad. The 48 server fixtures matched byte for byte; the 24 camera
  responses matched after normalizing times and temporary paths.
  At both 2 and 100 rounds, both disciplines saved 55 allocations and about
  9.4 KB per render. The 100-round timings changed by less than 1%.
  `BenchmarkFriends/100` went from 4,171 to 3,971 allocations per render.

- [x] Both layouts, `checkboxLabel` and `freeSlot` take children directly.
  `historyPanel` takes rows and column headings. Use `Text` for plain labels
  and keep fragments where several siblings form a single conditional group.
- [x] Split [game.go](../../internal/server/frontend/view/game.go) into the
  page and `game_{board,history,input,players,stats}.go`. In
  [camui](../../internal/cam/camui), `views.go` holds the shared layout and
  navigation. `overview.go`, `calibration.go`, `settings.go`, `events.go`
  and `trace.go` contain the pages and their models. Before moving the code,
  all 48 server outputs matched byte for byte and 24 camera responses matched
  after normalizing times and temporary paths.

## 2. Measure again

- [x] Repeat the baseline, both disciplines of `BenchmarkTargetGames` and
  `BenchmarkFriends` with the pinned library.
  Profile the 100-round render with `-benchtime=3s -cpuprofile` and
  `-memprofile`, inspect CPU and `alloc_space` with `go tool pprof`.
  Record medians, bytes and allocations for short and long games.
- [x] Compare rendered HTML in English and German, including leg boundaries,
  editing permissions, HTMX attributes, inline text and escaping. Run
  `make generate`, `GOWORK=off go test ./...` and `GOWORK=off go vet ./...`.

### Results, 2026-12-22

`20b6899` → `c9114dd` measures the view cleanup only. Both revisions use
htmlements `07e0181`, Go 1.27.4, linux/amd64, `GOWORK=off`. Build each test
binary with `go test -c` and alternate which runs first in five pairs.
Use `-test.bench='BenchmarkTargetGames/.*/.*/render|BenchmarkFriends'`,
`-test.run='^$' -test.cpu=1 -test.benchtime=500ms -test.benchmem`.
Medians below. Absolute timings varied substantially (7.08–13.48 ms for
100 rounds of Around the Clock after cleanup). Compare within this series,
not against earlier timings. Small timing differences are inconclusive.

| Render | Time before → after | B/op before → after | Allocs/op before → after |
|---|---:|---:|---:|
| Around the Clock, 2 rounds | 639 → 578 µs | 172,896 → 148,228 | 1,535 → 1,376 |
| Around the Clock, 100 rounds | 8.58 → 7.25 ms | 2,513,040 → 1,842,777 | 20,657 → 17,157 |
| Segment training, 2 rounds | 618 → 567 µs | 170,079 → 145,747 | 1,487 → 1,340 |
| Segment training, 100 rounds | 8.64 → 7.17 ms | 2,510,213 → 1,840,259 | 20,609 → 17,121 |
| Friends, 0 | 133 → 134 µs | 36,763 → 36,811 | 370 → 370 |
| Friends, 10 | 267 → 273 µs | 75,500 → 75,148 | 750 → 730 |
| Friends, 100 | 1.44 → 1.43 ms | 424,095 → 420,143 | 4,171 → 3,971 |

Temporary overlays rendered 56 matching byte-for-byte responses across both
revisions. The X01 case covered three legs in two sets, escaped player
names and an incomplete visit. Only the two owned darts had HTMX edit
links; spectators and completed games had none.

The separate 4 s CPU profile for Around the Clock, 100 rounds, attributes
34% to building `gameHistory` and 56% to rendering table bodies. Previously
row construction ran inside rendering, so the latter percentage alone is
not comparable. Opening anchors accounts for 41% and `mayEditDart` for 3.8%
(cumulative, overlapping). Start step 3 with editable dart links.

### Inline history pagination

The [game controller](../../internal/server/frontend/controller/games.go)
renders the board after a throw and on SSE updates.
[gameHistory](../../internal/server/frontend/view/game_history.go) builds
only the latest 25 visits in all four modes. Short games need no navigation.
Replay, statistics, permissions and exports still use the full log.

`GET /games/{id}/history?end=N` returns just the history through visit N,
counted from the start of the game. New throws do not shift an older page.
The first visible visit of a leg gets its heading even at a page boundary.
“Newer” on the page before the latest one omits the cursor and resumes live
updates. An out-of-range cursor after undo also returns the latest page.

During board swaps `hx-preserve` keeps the older page in `#history-archive`.
The latest table is visible only when that slot is empty. The snapshot can
be stale after a correction; each navigation reloads the authorized view
and editing a dart checks permissions again and returns to live history.

`BenchmarkTargetGames` retains `render` for full histories and `paged` for
the production board. Medians of three runs (350 ms, one CPU, 100 rounds,
two players, local htmlements `428bd9a`), including navigation:

| Discipline | Full → paged, ms | Allocated bytes/render | Allocs/render |
|---|---:|---:|---:|
| Around the Clock | 3.60 → 0.74 | 1,392,714 → 271,412 | 11,691 → 2,331 |
| Segment training | 3.87 → 0.72 | 1,390,203 → 271,317 | 11,655 → 2,327 |

#### Initial estimate without navigation

An overlay on `c9114dd` with the pinned library built only the latest 25 of
200 visits. The game state, statistics and dart log stayed complete. Medians
of three alternating runs (500 ms, one CPU, 100 rounds, two players):

| Discipline | Full → first page, ms | Uncompressed board HTML, bytes | Allocated bytes/render |
|---|---:|---:|---:|
| Around the Clock | 7.15 → 1.28 | 203,920 → 42,601 | 1,843,137 → 326,063 |
| Segment training | 7.07 → 1.26 | 203,516 → 42,605 | 1,840,252 → 325,982 |

This estimate excludes controls, requests for older pages, compression and
network time. The friend list is much smaller in the measured workloads;
there is no evidence yet for paging it.

## 3. Isolate remaining library costs

- [x] In htmlements, measure attribute buffer growth, URL parsing and HTMX
  extension buffers and duplicate checks independently. Preserve validation
  and escaping. Compare library revisions against the same application commit.

The local workspace compared htmlements `9106789` with the optimized
attribute builder on `c9114dd` (five alternating pairs, one CPU, 350 ms,
full history). All 56 HTML responses matched byte for byte. The library
shares the opening tag buffer with extensions, stores common attribute
names inline and recognizes simple local paths and fragments before parsing.

| Render | Median time | B/op | Allocs/op |
|---|---:|---:|---:|
| Around the Clock, 2 rounds | 406 → 426 µs | 149,588 → 136,209 | 1,376 → 1,206 |
| Around the Clock, 100 rounds | 4.69 → 3.76 ms | 1,862,947 → 1,393,214 | 17,157 → 11,694 |
| Segment training, 2 rounds | 385 → 339 µs | 147,107 → 133,728 | 1,340 → 1,170 |
| Segment training, 100 rounds | 4.88 → 4.10 ms | 1,860,435 → 1,390,702 | 17,121 → 11,658 |
| Friends, 100 | 912 → 860 µs | 423,774 → 405,701 | 3,971 → 3,841 |

### Would a lazy `IfFn` help?

Go evaluates `build()` before `m.If(show, build())`. A callback can skip
that work when hidden, as can an ordinary `if`. `dartTiles` and `inputToggle`
already defer their main work with `m.WithContext`. `gameStats` returns
early without turns. None explains the cost of 200 visible visits.

- [ ] Prefer `if` for now. Compare `if`, `m.If` and a prototype `IfFn` for
  both outcomes, including eager lists and deferred components. Require
  clearer real call sites, identical output, zero builder calls when hidden,
  one at construction when shown and no material overhead versus `if`.

## 4. Address game-log lookup separately

- [x] Measure a per-history ID index for
  [mayEditDart](../../internal/server/frontend/view/helpers.go). Visits
  carry dart IDs, not log positions. A temporary map passed positions to
  `GameView.MayEdit`. At 100 rounds it took 5.58 ms in both disciplines,
  saving only 2–3% while adding 18.5 KB and four allocations per render.
  At two rounds timings barely changed. Keep the existing lookup and
  with at most 25 visible visits per page.
- [x] Compare full boards with templ `e530ff6` using identical
  `BenchmarkTargetGames` source, Go 1.27.4, one CPU, 300 ms, medians of
  five runs alternating order. Workspace: `c9114dd` with htmlements
  `428bd9a`, no index. `go.mod` now pins this revision for both applications;
  `flake.nix` uses the corresponding shared `vendorHash`.

| Render | Time, templ → htmlements | B/op | Allocs/op |
|---|---:|---:|---:|
| Clock, 2 rounds | 327 → 533 µs | 58,662 → 136,220 | 966 → 1,206 |
| Clock, 100 rounds | 5.06 → 5.75 ms | 1,000,463 → 1,393,214 | 14,783 → 11,694 |
| Segment, 2 rounds | 321 → 518 µs | 58,335 → 133,729 | 950 → 1,170 |
| Segment, 100 rounds | 5.04 → 5.72 ms | 1,000,144 → 1,390,703 | 14,767 → 11,658 |

Separate 3 s Clock profile at 100 rounds: `gameHistory` 50%, `Tbody.Render`
36%, `mayEditDart` 6.6% of CPU samples (cumulative, overlapping). `dartLink`
and the visit builder directly allocate 25% and 17% of bytes respectively.
