package store

import (
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/skudra-go/ant"
)

// Store rows share their fields and tags with domain values. Only the rows implement Ant configuration.

type accountRow account.Account

func (accountRow) Configure(b *ant.ModelBuilder[accountRow]) {
	b.Table("accounts")
	f := ant.Fields[accountRow]()
	b.Index(&f.Email).Name("accounts_email_key").Unique().Where("email <> ''")
}

func (r accountRow) domain() account.Account { return account.Account(r) }

type sessionRow account.Session

func (sessionRow) Configure(b *ant.ModelBuilder[sessionRow]) {
	b.Table("sessions")
	b.Key(&ant.Fields[sessionRow]().TokenHash).NotGenerated()
	f := ant.Fields[sessionRow]()
	b.Index(&f.ExpiresAt).Name("sessions_expires_at")
}

func (r sessionRow) domain() account.Session { return account.Session(r) }

type friendshipRow account.Friendship

func (friendshipRow) Configure(b *ant.ModelBuilder[friendshipRow]) {
	b.Table("friendships")
	f := ant.Fields[friendshipRow]()
	b.CompositeKey(ant.F(&f.RequesterID), ant.F(&f.AddresseeID))
}

func (r friendshipRow) domain() account.Friendship { return account.Friendship(r) }

type boardTokenRow board.Token

func (boardTokenRow) Configure(b *ant.ModelBuilder[boardTokenRow]) {
	b.Table("board_tokens")
	b.Key(&ant.Fields[boardTokenRow]().BoardID).NotGenerated()
}

type playerRow player.Player

func (playerRow) Configure(b *ant.ModelBuilder[playerRow]) {
	b.Table("players")
}

func (r playerRow) domain() player.Player { return player.Player(r) }

type ratingRow player.Rating

func (ratingRow) Configure(b *ant.ModelBuilder[ratingRow]) {
	b.Table("ratings")
	f := ant.Fields[ratingRow]()
	b.CompositeKey(ant.F(&f.GameID), ant.F(&f.RaterID), ant.F(&f.RatedID))
	b.Index(&f.RatedID).And(&f.RaterID).And(&f.GameID).Name("ratings_rated_id_rater_id_game_id")
}

func (r ratingRow) domain() player.Rating { return player.Rating(r) }

type gameRow game.Game

func (gameRow) Configure(b *ant.ModelBuilder[gameRow]) {
	b.Table("games")
	f := ant.Fields[gameRow]()
	b.Index(&f.RematchOf).Name("games_rematch_of").Unique()
}

func (r gameRow) domain() game.Game { return game.Game(r) }

type gamePlayerRow game.Participant

func (gamePlayerRow) Configure(b *ant.ModelBuilder[gamePlayerRow]) {
	b.Table("game_players")
	f := ant.Fields[gamePlayerRow]()
	b.CompositeKey(ant.F(&f.GameID), ant.F(&f.PlayerID))
	b.Index(&f.BoardID).Name("game_players_board_id")
	b.Index(&f.PlayerID).Name("game_players_player_id")
}

func (r gamePlayerRow) domain() game.Participant { return game.Participant(r) }

type tournamentRow tournament.Tournament

func (tournamentRow) Configure(b *ant.ModelBuilder[tournamentRow]) {
	b.Table("tournaments")
}

func (r tournamentRow) domain() tournament.Tournament { return tournament.Tournament(r) }

type tournamentPlayerRow tournament.Participant

func (tournamentPlayerRow) Configure(b *ant.ModelBuilder[tournamentPlayerRow]) {
	b.Table("tournament_players")
	f := ant.Fields[tournamentPlayerRow]()
	b.CompositeKey(ant.F(&f.TournamentID), ant.F(&f.PlayerID))
}

func (r tournamentPlayerRow) domain() tournament.Participant { return tournament.Participant(r) }

type dartRow throw.Dart

func (dartRow) Configure(b *ant.ModelBuilder[dartRow]) {
	b.Table("darts")
	f := ant.Fields[dartRow]()
	b.Index(&f.GameID).Name("darts_game_id")
}

func (r dartRow) domain() throw.Dart { return throw.Dart(r) }

type pageRow page.Page

func (pageRow) Configure(b *ant.ModelBuilder[pageRow]) {
	b.Table("pages")
	b.Key(&ant.Fields[pageRow]().Name).NotGenerated()
}

func (r pageRow) domain() page.Page { return page.Page(r) }

type siteSettingsRow site.Settings

func (siteSettingsRow) Configure(b *ant.ModelBuilder[siteSettingsRow]) {
	b.Table("site_settings")
	b.Key(&ant.Fields[siteSettingsRow]().ID).NotGenerated()
}

func (r siteSettingsRow) domain() site.Settings { return site.Settings(r) }

type resultRow struct {
	stats.Result
	TargetAttempts *ant.JSON[targets.KindCounts]
}

func (resultRow) Configure(b *ant.ModelBuilder[resultRow]) {
	b.Table("game_stats")
	f := ant.Fields[resultRow]()
	b.CompositeKey(ant.F(&f.GameID), ant.F(&f.PlayerID))
	b.Index(&f.PlayerID).Name("game_stats_player_id")
}

func (r resultRow) domain() stats.Result {
	if r.TargetAttempts != nil {
		r.Result.TargetAttempts = &r.TargetAttempts.V
	}
	return r.Result
}

type tournamentResultRow stats.TournamentResult

func (tournamentResultRow) Configure(b *ant.ModelBuilder[tournamentResultRow]) {
	b.Table("tournament_stats")
	f := ant.Fields[tournamentResultRow]()
	b.CompositeKey(ant.F(&f.TournamentID), ant.F(&f.PlayerID))
}

func (r tournamentResultRow) domain() stats.TournamentResult { return stats.TournamentResult(r) }

type quitRow stats.Quit

func (quitRow) Configure(b *ant.ModelBuilder[quitRow]) {
	b.Table("quits")
	f := ant.Fields[quitRow]()
	b.CompositeKey(ant.F(&f.PlayerID), ant.F(&f.Tournament), ant.F(&f.TargetID))
}

func (r quitRow) domain() stats.Quit { return stats.Quit(r) }
