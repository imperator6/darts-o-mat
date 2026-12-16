package store

import (
	"context"
	"database/sql/driver"
	"fmt"

	"github.com/sj14/darts-o-mat/internal/common/warning"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/skudra-go/ant"
)

// boardRow reuses the board fields and maps only the warnings column separately.
type boardRow struct {
	board.Board
	Warnings boardWarnings
}

func (boardRow) Configure(b *ant.ModelBuilder[boardRow]) {
	b.Table("boards")
	b.Column(&boardCols.Warnings).Type("VARCHAR").Nullable()
}

func (row boardRow) domain() board.Board {
	b := row.Board
	b.Warnings = warning.List(row.Warnings)
	return b
}

// Warnings stores the camera's JSON in a nullable text column.
type boardWarnings warning.List

func (w boardWarnings) Value() (driver.Value, error) {
	if len(w) == 0 {
		return nil, nil
	}
	data, err := warning.List(w).MarshalJSON()
	return string(data), err
}

func (w *boardWarnings) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*w = nil
		return nil
	case string:
		return (*warning.List)(w).UnmarshalJSON([]byte(v))
	case []byte:
		return (*warning.List)(w).UnmarshalJSON(v)
	default:
		return fmt.Errorf("unexpected board warnings type %T", src)
	}
}

func (store *Store) CreateBoard(ctx context.Context, b *board.Board) error {
	row := boardRow{Board: *b, Warnings: boardWarnings(b.Warnings)}
	if err := databaseOf(store).Boards.Insert(ctx, &row); err != nil {
		return err
	}
	*b = row.domain()
	return nil
}

func (store *Store) ListBoards(ctx context.Context, accountID int64) ([]board.Board, error) {
	return list(ctx, databaseOf(store).Boards.Where(ant.Eq(&boardCols.AccountID, accountID)).OrderBy(&boardCols.ID))
}

func (store *Store) GetBoard(ctx context.Context, id int64) (board.Board, error) {
	return oneDomain(databaseOf(store).Boards.Find(ctx, id))
}

// DeleteBoard deletes a board of the account, ErrNotFound if the account has no such board.
func (store *Store) DeleteBoard(ctx context.Context, accountID, id int64) error {
	db := databaseOf(store)
	n, err := db.Boards.Where(ant.Eq(&boardCols.ID, id),
		ant.Eq(&boardCols.AccountID, accountID)).Delete(ctx)
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}
	_, err = db.BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, id)).Delete(ctx)
	return err
}

// SetBoardWarnings stores the warnings of the board.
func (store *Store) SetBoardWarnings(ctx context.Context, b board.Board) error {
	_, err := databaseOf(store).Boards.Where(ant.Eq(&boardCols.ID, b.ID)).Update(ctx, ant.Set(&boardCols.Warnings, boardWarnings(b.Warnings)))
	return err
}

// SetBoardToken stores the hash of a board's token, replacing an older one.
func (store *Store) SetBoardToken(ctx context.Context, boardID int64, tokenHash string) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, boardID)).Delete(ctx); err != nil {
			return err
		}
		return tx.BoardTokens.Insert(ctx, &boardTokenRow{BoardID: boardID, TokenHash: tokenHash})
	})
}

// HasBoardToken reports whether a token was created for the board.
func (store *Store) HasBoardToken(ctx context.Context, boardID int64) (bool, error) {
	return databaseOf(store).BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, boardID)).Exists(ctx)
}

// GetBoardByToken returns the board a token hash belongs to.
func (store *Store) GetBoardByToken(ctx context.Context, tokenHash string) (board.Board, error) {
	t, err := databaseOf(store).BoardTokens.Where(ant.Eq(&boardTokenCols.TokenHash, tokenHash)).First(ctx)
	if err != nil {
		return board.Board{}, notFound(err)
	}
	return store.GetBoard(ctx, t.BoardID)
}
