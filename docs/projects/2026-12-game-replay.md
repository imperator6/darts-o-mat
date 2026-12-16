# Simplify visit handling and target statistics

**Goal** — Make it easier to maintain the common parts of scoring across game modes. Use the replay measurements from [Target games](2026-12-target-games.md) when evaluating changes to visit storage.

## 1. Start visits and finish player records consistently

[Replay and RecordDart](../../internal/server/domain/game/turn/turn.go) already validate darts, record visit details and determine when a visit ends. X01, Cricket, free throw and the shared target scorer each check for the first dart, append a visit and keep a pointer to it. Each also copies the final records back to its players.

- [ ] Compare the four replay loops. Try moving visit creation and selection into one small helper. Keep X01's starting score and the target games' initial field explicit where each visit begins.
- [ ] Check whether assigning records can share code with the existing final pass over players. Keep the direct assignments if sharing them requires another pass or extra interfaces.
- [ ] Verify the visit history after a skip, early takeout, departure, bust and leg win. Preserve free throw's JSON shape and Cricket's ability to award a leg to another player.

**Done when** each shared change reduces the code needed to follow a dart through replay. Record the decision for any repetition retained for readability.

## 2. Share the conversion from target statistics to game results

Around the Clock and segment training share hit counting, history, statistics views and bot aim. In [resultOf](../../internal/server/domain/stats/stats.go), both modes still look up a player and copy the same two counters.

- [ ] Compare a shared conversion with the two current branches. Keep each mode's identity explicit so statistics and matchmaking use the right results.
- [ ] Verify a triple that skips three numbers and a repeat hit while clearing all targets. Each successful dart adds one statistical hit regardless of the progress displayed on the player card.

**Done when** the conversion uses the simplest readable approach and both modes retain their own totals, hit rates and player card values.
