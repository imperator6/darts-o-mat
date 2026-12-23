package view

import (
	"context"
	"strconv"
	"strings"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/caller"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/service"
	h "github.com/sj14/htmlements/html"
)

func boardSounds(ctx context.Context, v service.GameView) h.Data {
	data := h.Data{"sound": soundKind(v), "sound-id": soundID(v)}
	if len(caller.Voices(ctx)) == 0 {
		return data
	}
	data["game-id"] = strconv.FormatInt(v.Game.ID, 10)
	if !v.Started || v.Game.Aborted() {
		return data
	}
	if len(v.Darts) > 0 {
		last := v.Darts[len(v.Darts)-1]
		if last.IsDart() {
			field := strings.ToLower(last.String())
			if last.Segment == dartboard.Miss {
				field = "outside"
			}
			data["dart"] = "dart." + field
		}
	}
	switch st := v.State.(type) {
	case x01.State:
		if st.DartsInTurn == 0 && len(checkoutSuggestion(v, progressOf(v))) > 0 {
			player, _ := st.Player(*st.CurrentPlayerID)
			data["checkout"] = "checkout." + strconv.FormatUint(player.Remaining, 10)
		}
		if len(st.Turns) > 0 {
			tr := st.Turns[len(st.Turns)-1]
			if closesVisit(v, tr.Visit, tr.Bust || tr.Checkout) {
				if tr.Bust {
					data["caller"] = "bust"
				} else {
					data["caller"] = "total." + strconv.FormatUint(tr.Points, 10)
				}
			}
		}
	case cricket.State:
		if len(st.Turns) > 0 {
			tr := st.Turns[len(st.Turns)-1]
			if tr.Points > 0 && closesVisit(v, tr.Visit, st.LegWinner != nil) {
				data["caller"] = "total." + strconv.Itoa(tr.Points)
			}
		}
	}
	return data
}

// A skip or takeout can close a short visit, but must immediately follow its
// last dart and must not repeat a result already decided by that dart.
func closesVisit(v service.GameView, visit turn.Visit, decided bool) bool {
	if !visit.Complete || len(visit.Darts) == 0 || len(v.Darts) == 0 {
		return false
	}
	dart := visit.Darts[len(visit.Darts)-1]
	last := v.Darts[len(v.Darts)-1]
	if last.IsDart() {
		return isLatest(v, dart)
	}
	return (last.Skip || last.Takeout) && !decided && len(visit.Darts) < turn.DartsPerTurn &&
		len(v.Darts) >= 2 && v.Darts[len(v.Darts)-2].ID == dart.ID
}
