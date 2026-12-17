package turn

// Position is a small replay cursor, not a copy of the scores or records.
type Position struct {
	Player, Set, Leg, Round, Dart int
	BullOff, Waiting, Over        bool
}

// Step describes one accepted log entry. Outcome is empty, "leg", "set" or
// "match"; Winner is a player index, -1 without an outcome. Wins are reported
// at the rule engine's decision, including round limits and players leaving.
type Step struct {
	Index         int
	Before, After Position
	Winner        int
	Outcome       string
}

func (t *Turn) position() Position {
	return Position{
		Player: t.Player, Set: t.Set, Leg: t.Leg, Round: t.Round, Dart: t.Dart,
		BullOff: t.BullingOff(), Waiting: t.Waiting(), Over: t.Over(),
	}
}
