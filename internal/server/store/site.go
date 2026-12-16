package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/skudra-go/ant"
)

// SiteSettings returns the admin's settings of the server.
func (store *Store) SiteSettings(ctx context.Context) (site.Settings, error) {
	return oneDomain(databaseOf(store).SiteSettings.Find(ctx, int64(1)))
}

// SetSiteSettings stores the admin's settings of the server.
func (store *Store) SetSiteSettings(ctx context.Context, s site.Settings) error {
	f := siteSettingsCols
	_, err := databaseOf(store).SiteSettings.
		Where(ant.Eq(&f.ID, 1)).
		Update(ctx, ant.Set(&f.Registration, s.Registration), ant.Set(&f.Captcha, s.Captcha))
	return err
}
