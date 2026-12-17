# Simplify target games and make training rules clearer

**Goal** — Players can tell what advances the target, what wins the leg and whether the round limit can intervene. Keep the existing game modes, stored rules and replay results stable.

The [server rules](../../../internal/server/AGENTS.md#game-state) describe the current behavior. Work through the first two items independently. The third depends on measurements.

## 1. Explain the goal and round limit before play

- [x] Give [segment training](../../../internal/server/domain/game/segmenttraining/segmenttraining.go) one calculation for the goal used by both replay and the player cards. Reuse the selected fields during replay.
- [x] In the start form, show the number of distinct targets when every target is required. With one target per round, warn if that count exceeds the round limit. Offer a smaller pool or a change after hits. Keep the game playable because scoring at the limit is a valid way to compete.
- [x] Explain the score at the limit in both languages. In an all-target game a repeat advances a hit-based target change and counts for accuracy, but adds no new target to the player's score.

**Done when** selecting six field types across 20 numbers plus bull shows 121 targets. With a 100-round limit and one target per round, players see why the limit will decide the leg. A 20-target game over 20 rounds shows no such warning.

## 2. Keep the start form, lobby and keypad consistent

- [x] Use the existing [CanSkip rule](../../../internal/server/domain/game/segmenttraining/segmenttraining.go) to preview when multiplier skips apply. The keypad explains that a double or triple advances steps and scores one hit when skips are enabled.
- [x] Use consistent order and target-change labels across the [start form](../../../internal/server/frontend/view/home.templ), [lobby filters](../../../internal/server/service/lobbyfilter.go) and game summary. An unrestricted filter still differs from an explicit random or per-round choice.
- [x] Check the same examples in English and German, including restoring the last settings and starting a rematch.

**Done when** a player can predict the next target and score from the displayed rules. For example, a triple on a shared whole-number target with skips and one hit per change advances three steps for both players and scores one hit for the thrower.

## 3. Measure replay costs before changing the data structures

- [x] Benchmark both target games with short logs and 100-round logs. Record time and allocations for replay and rendering separately.
- [x] Measure the cost of copying visits from [targets.Results](../../../internal/server/domain/game/targets/targets.go) into each mode's API state. Compare direct reuse where the types already match, starting with segment training.
- [x] Keep a change only if the measurements show a worthwhile gain and the code stays easy to follow. Preserve the JSON fields, deterministic draws, undo, bull-off and leg resets.

### Measurements and decision

`go test ./internal/server/frontend/view -run '^$' -bench '^BenchmarkTargetGames$' -benchmem -benchtime=250ms -count=5 -cpu=1`

Median on Linux amd64, Intel Core i7-9750H, Go 1.27.4. The logs have two players and 12 or 600 darts, with one hit per player per round in the first two rounds. Replay starts with the log in memory. Rendering sends the board fragment with keypad and visit history to `io.Discard` from an already replayed state. Neither includes database or network time.

| Mode | Rounds | Replay time | Replay B/op | Replay allocs/op | Render time | Render B/op | Render allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Around the Clock | 2 | 7.83 µs | 6,256 | 45 | 193 µs | 58,170 | 938 |
| Around the Clock | 100 | 284 µs | 248,480 | 851 | 3.16 ms | 988,875 | 14,365 |
| Segment training | 2 | 9.17 µs | 6,432 | 49 | 192 µs | 58,346 | 957 |
| Segment training | 100 | 324 µs | 248,656 | 855 | 2.73 ms | 993,820 | 14,774 |

- **Segment training:** reusing the slice saved one allocation: 384 B at two rounds and 20,480 B at 100 rounds (8% of replay bytes). In a follow-up that alternated both builds on one pinned CPU, the replay medians were 8.51 → 8.28 µs and 294 → 290 µs. The timing ranges overlapped.
- **Around the Clock:** omitting the conversion in a measurement-only build saved the same allocation and bytes. Median replay was 7.40 µs and 269 µs in that build. The timing ranges overlapped the baseline. This build did not return visits: Around the Clock's API uses numeric targets, so its slice cannot be reused directly.

**Decision:** keep the existing conversions. Segment training would still need a pass to omit unchanged `from` values and would tie the shared visit type to its API JSON. The smaller allocation did not produce a clear speedup, and rendering took roughly an order of magnitude longer than replay in the 100-round cases.

The follow-up project covers [visit handling across modes and target statistics](2026-12-game-replay.md).
