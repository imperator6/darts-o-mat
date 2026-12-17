package segmenttraining

import (
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestShanghaiWinsDespiteLowerScore(t *testing.T) {
	t.Parallel()
	s := ShanghaiSettings()
	s.First, s.Last = 7, 8
	darts := []throw.Dart{
		{Number: 7, Segment: dartboard.Triple},
		{Number: 7, Segment: dartboard.Triple},
		{Number: 7, Segment: dartboard.Triple},
		{Number: 7, Segment: dartboard.Double},
		{Number: 7, Segment: dartboard.Inner},
		{Number: 7, Segment: dartboard.Triple},
	}
	log := turn.Log{PlayerIDs: []int64{1, 2}, Entries: darts[:5], CountTargetAttempts: true}
	before := replay(t, s, log)
	if before.GameOver || before.Round != 1 || before.Players[0].Points != 63 || before.Players[1].Points != 21 {
		t.Fatalf("before the finish: %+v", before)
	}
	if aim := Aim(s, before, 2); aim.Number != 7 || aim.Segment != dartboard.Triple {
		t.Errorf("aim = %v, want T7 after D7 and inner S7", aim)
	}
	log.Entries = darts
	after := replay(t, s, log)
	if after.WinnerID == nil || *after.WinnerID != 2 || !after.Turns[1].Shanghai || after.Turns[1].Points != 42 {
		t.Fatalf("Shanghai must win before the round limit: %+v", after)
	}
	if got := after.Players[1].Stats.CountsByKind()["any"]; got.Hits != 3 || got.Attempts != 3 {
		t.Errorf("accuracy = %+v, want three attempts and three hits on the whole number", got)
	}
}

func TestShanghaiHighestPointsAtLastNumber(t *testing.T) {
	t.Parallel()
	s := ShanghaiSettings()
	s.First, s.Last = 7, 7
	log := turn.Log{PlayerIDs: []int64{1, 2}, RoundLimit: 100, Entries: []throw.Dart{
		{Number: 7, Segment: dartboard.Triple},
		{Number: 8, Segment: dartboard.Double}, // wrong number, scores nothing
		{Segment: dartboard.Miss},
		{Number: 7, Segment: dartboard.Outer},
		{Number: 7, Segment: dartboard.Single},
		{Number: 8, Segment: dartboard.Triple},
	}}
	st := replay(t, s, log)
	if st.WinnerID == nil || *st.WinnerID != 1 || st.Turns[0].Points != 21 || st.Turns[1].Points != 14 || st.Turns[1].Shanghai {
		t.Fatalf("player with the most points must win at the last target, even with fewer hits: %+v", st)
	}
}
