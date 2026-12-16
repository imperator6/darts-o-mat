package store

import (
	"context"
	"errors"

	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	"github.com/skudra-go/ant"
)

// ListPages returns the pages that have a text.
func (store *Store) ListPages(ctx context.Context) ([]page.Page, error) {
	return list(ctx, databaseOf(store).Pages.Where(ant.Ne(&pageCols.Text, "")))
}

// SetPage stores the text of a page, replacing the one before.
func (store *Store) SetPage(ctx context.Context, p page.Page) error {
	f := pageCols
	_, err := databaseOf(store).Pages.Upsert(ctx, (*pageRow)(&p), ant.OnConflict(&f.Name).DoUpdate(ant.F(&f.Text)))
	return err
}

// GetPage returns the text of a page, empty while it has none.
func (store *Store) GetPage(ctx context.Context, name page.Name) (string, error) {
	p, err := databaseOf(store).Pages.Find(ctx, name)
	if errors.Is(err, ant.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return p.Text, nil
}
