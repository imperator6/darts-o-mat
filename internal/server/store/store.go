package store

import (
	"context"
	"database/sql"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/postgres"
	"github.com/skudra-go/ant/dialect/sqlite"
	_ "modernc.org/sqlite"
)

// postgresMaxConns is the size of a replica's connection pool to PostgreSQL.
const postgresMaxConns = 25

type Store struct {
	db          *database
	postgresDSN string
}

type database struct {
	ant.Context
	Accounts          ant.Table[account.Account]
	Sessions          ant.Table[account.Session]
	Friendships       ant.Table[account.Friendship]
	Boards            ant.Table[boardRow]
	BoardTokens       ant.Table[board.Token]
	Players           ant.Table[player.Player]
	Ratings           ant.Table[player.Rating]
	Games             ant.Table[game.Game]
	GamePlayers       ant.Table[game.Participant]
	Tournaments       ant.Table[tournament.Tournament]
	TournamentPlayers ant.Table[tournament.Participant]
	Darts             ant.Table[throw.Dart]
	Pages             ant.Table[page.Page]
	SiteSettings      ant.Table[site.Settings]
	Results           ant.Table[stats.Result]
	TournamentResults ant.Table[stats.TournamentResult]
	Quits             ant.Table[stats.Quit]
	ServerStarts      ant.Table[serverStart]
	LoginFailures     ant.Table[loginFailure]
	LastSettings      ant.Table[lastSettings]
	X01               ant.Table[x01Row]
	AroundTheClock    ant.Table[aroundTheClockRow]
	Cricket           ant.Table[cricketRow]
	FreeThrow         ant.Table[freeThrowRow]
}

// These field pointers identify columns in typed queries. They never hold row data.
var (
	accountCols          = ant.Fields[account.Account]()
	sessionCols          = ant.Fields[account.Session]()
	friendshipCols       = ant.Fields[account.Friendship]()
	boardCols            = ant.Fields[boardRow]()
	boardTokenCols       = ant.Fields[board.Token]()
	playerCols           = ant.Fields[player.Player]()
	ratingCols           = ant.Fields[player.Rating]()
	gameCols             = ant.Fields[game.Game]()
	gamePlayerCols       = ant.Fields[game.Participant]()
	tournamentCols       = ant.Fields[tournament.Tournament]()
	tournamentPlayerCols = ant.Fields[tournament.Participant]()
	dartCols             = ant.Fields[throw.Dart]()
	pageCols             = ant.Fields[page.Page]()
	siteSettingsCols     = ant.Fields[site.Settings]()
	resultCols           = ant.Fields[stats.Result]()
	tournamentResultCols = ant.Fields[stats.TournamentResult]()
	quitCols             = ant.Fields[stats.Quit]()
	serverStartCols      = ant.Fields[serverStart]()
	loginFailureCols     = ant.Fields[loginFailure]()
	lastSettingsCols     = ant.Fields[lastSettings]()
	x01Cols              = ant.Fields[x01Row]()
	aroundTheClockCols   = ant.Fields[aroundTheClockRow]()
	cricketCols          = ant.Fields[cricketRow]()
	freeThrowCols        = ant.Fields[freeThrowRow]()
)

// The service works with values. Each reads untracked rows without allocating a pointer per row.
func list[T any](ctx context.Context, q *ant.Query[T]) ([]T, error) {
	rows := []T{}
	for row, err := range q.Each(ctx) {
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func one[T any](row *T, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, notFound(err)
	}
	return *row, nil
}

// Close closes the connections to the database. An in-memory SQLite database is gone
// with its last connection.
func (store *Store) Close() error {
	return store.db.Close()
}

// NewPostgres connects to PostgreSQL, e.g. with
// dsn "postgres://postgres:mysecretpassword@localhost:5432/darts-o-mat?sslmode=disable".
//
// docker run --name some-postgres -e POSTGRES_PASSWORD=mysecretpassword -e POSTGRES_DB=darts-o-mat -p 5432:5432 postgres
func NewPostgres(ctx context.Context, dsn string) (*Store, error) {
	db, err := ant.Open[database](ctx, postgres.Dialect, dsn)
	if err != nil {
		return nil, err
	}
	sqldb := db.DB()
	// Without a limit, several replicas under load use up PostgreSQL's
	// max_connections (100 by default); requests beyond the limit wait for a
	// free connection instead. Keeping as many idle as open avoids connecting
	// anew after every burst (database/sql keeps only 2 by default).
	sqldb.SetMaxOpenConns(postgresMaxConns)
	sqldb.SetMaxIdleConns(postgresMaxConns)
	return newStore(ctx, db, dsn)
}

// NewSQLite opens the SQLite database at dsn, e.g. "file:darts-o-mat.db".
//
// It turns on the write-ahead log with synchronous=NORMAL: with the rollback journal
// every commit waits for several fsyncs (about 90 ms per dart on a disk, held under the
// lock of every change), with these about 0.2 ms. A crash of the computer (not of the
// program) may lose the last commits then, but the database stays intact. Pragmas given
// in dsn come after these, so they win.
func NewSQLite(ctx context.Context, dsn string) (*Store, error) {
	path, query, _ := strings.Cut(dsn, "?")
	pragmas := "_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	if query != "" {
		pragmas += "&" + query
	}
	sqldb, err := sql.Open("sqlite", path+"?"+pragmas)
	if err != nil {
		return nil, err
	}
	// SQLite allows only one writer at a time.
	sqldb.SetMaxOpenConns(1)
	db, err := ant.Wrap[database](sqlite.Dialect, sqldb)
	if err != nil {
		sqldb.Close()
		return nil, err
	}
	return newStore(ctx, db, "")
}

func newStore(ctx context.Context, db *database, dsn string) (*Store, error) {
	if err := migrateSchema(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, postgresDSN: dsn}, nil
}
