# Simplify visit handling and target statistics

**Goal** — Make it easier to maintain the common parts of scoring across game modes. Use the replay measurements from [Target games](2026-12-target-games.md) when evaluating changes to visit storage.

## 1. Start visits and finish player records consistently

[Replay and RecordDart](../../../internal/server/domain/game/turn/turn.go) validate darts, record visit details and determine when a visit ends.

- [x] Compare the four replay loops. Try moving visit creation and selection into one small helper. Keep X01's starting score and the target games' initial field explicit where each visit begins.
- [x] Check whether assigning records can share code with the existing final pass over players. Keep the direct assignments if sharing them requires another pass or extra interfaces.
- [x] Verify the visit history after a skip, early takeout, departure, bust and leg win. Preserve free throw's JSON shape and Cricket's ability to award a leg to another player.

**Done when** each shared change reduces the code needed to follow a dart through replay. Record the decision for any repetition retained for readability.

`turn.RecordDart` appends and selects visits for X01, Cricket, free throw and the target scorer using their existing visit slices. X01 captures the starting score and the target scorer sets the initial field in their scoring loops. The existing visit tests cover skips, busts and wins, including wins on an opponent's dart in Cricket. Free throw also checks the history and its JSON fields after an early takeout and after the current player leaves.

The [target-game benchmarks](2026-12-target-games.md#measurements-and-decision) were run before and after the change, five samples at 250 ms each with `-cpu=1`, on Linux amd64 (Intel Core i7-9750H, Go 1.27.4). Bytes and allocations per replay stayed the same. Median times moved from 7.93 to 8.22 µs (2 rounds) and from 301 to 297 µs (100 rounds) for Around the Clock, and from 8.80 to 8.71 µs and from 306 to 301 µs for segment training.

## 2. Share the conversion from target statistics to game results

Around the Clock and segment training share hit counting, history, statistics views and bot aim.

- [x] Compare a shared conversion with the two current branches. Keep each mode's identity explicit so statistics and matchmaking use the right results.
- [x] Verify a triple that skips three numbers and a repeat hit while clearing all targets. Each successful dart adds one statistical hit regardless of the progress displayed on the player card.

**Done when** the conversion uses the simplest readable approach and both modes retain their own totals, hit rates and player card values.

[resultOf](../../../internal/server/domain/stats/stats.go) keeps each mode's player lookup and passes its explicit mode and shared `targets.Stats` to `setTargetStats`. A replay through to the game result and summary verifies seven hits in eight darts for Around the Clock with triples that advance three steps, and three hits in four darts for clearing two distinct training targets.

## Rejected

- **A common pass for copying player records:** the direct assignments fit in each mode's final player loop. A shared pass would add another traversal or require a callback or interface to get at the embedded record.
- **A common player lookup for target results:** the two modes return different player state types. A shared lookup would need a new interface or loop; the existing typed lookups keep each mode clear and leave only the counter conversion shared.
