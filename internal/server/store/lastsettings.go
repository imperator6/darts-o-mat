package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/skudra-go/ant"
)

// lastSettings are the settings of an account's last new game or tournament of a mode,
// which the start form shows again. They are JSON (game.Settings with its rules), not
// columns like the settings of games: nothing filters by them, and a new mode needs no
// table for them.
type lastSettings struct {
	AccountID int64
	Mode      game.Mode
	Settings  string
}

func (lastSettings) Configure(b *ant.ModelBuilder[lastSettings]) {
	b.Table("last_settings")
	f := ant.Fields[lastSettings]()
	b.CompositeKey(ant.F(&f.AccountID), ant.F(&f.Mode))
}

// LastSettings returns the settings of the account's last new game or tournament of the
// mode; ok is false if it created none yet.
func (store *Store) LastSettings(ctx context.Context, accountID int64, mode game.Mode) (s game.Settings, ok bool, err error) {
	row, err := databaseOf(store).LastSettings.FindKey(ctx, accountID, mode)
	if errors.Is(err, ant.ErrNotFound) {
		return game.Settings{}, false, nil
	}
	if err != nil {
		return game.Settings{}, false, err
	}
	s.Rules = game.NewRules(mode)
	if err := json.Unmarshal([]byte(row.Settings), &s); err != nil {
		return game.Settings{}, false, err
	}
	return s, true, nil
}

// SetLastSettings stores s as the settings of the account's last new game or tournament
// of its mode.
func (store *Store) SetLastSettings(ctx context.Context, accountID int64, s game.Settings) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	row := lastSettings{AccountID: accountID, Mode: s.Mode, Settings: string(data)}
	f := lastSettingsCols
	_, err = databaseOf(store).LastSettings.Upsert(ctx, &row, ant.OnConflict(&f.AccountID).And(ant.F(&f.Mode)).DoUpdate(ant.F(&f.Settings)))
	return err
}
