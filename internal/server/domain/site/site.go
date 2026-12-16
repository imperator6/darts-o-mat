// Package site has what the admin page is about for the whole server: the settings the
// admin changes and the numbers about the server.
package site

import "github.com/skudra-go/ant"

// Settings are the admin's settings of the server, one row in the database.
type Settings struct {
	// ID is always 1: there is one row.
	ID int64
	// Registration allows anyone to create an account. A new server is open, so the first
	// account, the admin, can register.
	Registration bool `ant:"default=true"`
	// Captcha makes registering check that the visitor is a person, if the server has the
	// keys of the check; without them it does nothing. On until the admin turns it off.
	Captcha bool `ant:"default=true"`
}

func (Settings) Configure(b *ant.ModelBuilder[Settings]) {
	b.Table("site_settings")
	b.Key(&ant.Fields[Settings]().ID).NotGenerated()
}
