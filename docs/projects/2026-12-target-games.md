# Simplify target games and make training rules clearer

**Goal** — Players can tell what advances the target, what wins the leg and whether the round limit can intervene. Keep the existing game modes, stored rules and replay results stable.

The [server rules](../../internal/server/AGENTS.md#game-state) describe the current behavior. Work through the first two items independently. The third depends on measurements.

## 1. Explain the goal and round limit before play

- [x] Give [segment training](../../internal/server/domain/game/segmenttraining/segmenttraining.go) one calculation for the goal used by both replay and the player cards. Reuse the selected fields during replay.
- [x] In the start form, show the number of distinct targets when every target is required. With one target per round, warn if that count exceeds the round limit. Offer a smaller pool or a change after hits. Keep the game playable because scoring at the limit is a valid way to compete.
- [x] Explain the score at the limit in both languages. In an all-target game a repeat advances a hit-based target change and counts for accuracy, but adds no new target to the player's score.

**Done when** selecting six field types across 20 numbers plus bull shows 121 targets. With a 100-round limit and one target per round, players see why the limit will decide the leg. A 20-target game over 20 rounds shows no such warning.

## 2. Keep the start form, lobby and keypad consistent

- [ ] Use the existing [CanSkip rule](../../internal/server/domain/game/segmenttraining/segmenttraining.go) to explain when multiplier skips apply. The form currently accepts a checked box that the controller silently ignores for round changes and all-target games.
- [ ] Keep the random-order and round-change choices consistent across the [start form](../../internal/server/frontend/view/home.templ), [lobby filters](../../internal/server/service/lobbyfilter.go) and game summary. Preserve the difference between an unrestricted filter and an explicit choice of random order.
- [ ] Check the same examples in English and German, including restoring the last settings and starting a rematch.

**Done when** a player can predict the next target and score from the displayed rules. For example, a triple on a shared whole-number target with skips and one hit per change advances three steps for both players and scores one hit for the thrower.

## 3. Measure replay costs before changing the data structures

- [ ] Benchmark both target games with short logs and 100-round logs. Record time and allocations for replay and rendering separately.
- [ ] Measure the cost of copying visits from [targets.Results](../../internal/server/domain/game/targets/targets.go) into each mode's API state. Compare direct reuse where the types already match, starting with segment training.
- [ ] Keep a change only if the measurements show a worthwhile gain and the code stays easy to follow. Preserve the JSON fields, deterministic draws, undo, bull-off and leg resets.

**Done when** the measurements and decision are recorded here. Keep X01 bust rules and Cricket's opponent-dependent scoring in their own packages.

The follow-up project covers [visit handling across modes and target statistics](2026-12-game-replay.md).
