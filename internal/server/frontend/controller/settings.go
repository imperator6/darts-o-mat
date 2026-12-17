package controller

import (
	"errors"
	"net/http"

	"github.com/sj14/darts-o-mat/internal/server/auth"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation/callerimport"
	"github.com/sj14/darts-o-mat/internal/server/frontend/view"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func (c *Controller) showSettings(w http.ResponseWriter, r *http.Request) {
	var info string
	if r.URL.Query().Has("password-changed") {
		info = view.T(r.Context()).PasswordChanged()
	}
	c.renderSettings(w, r, http.StatusOK, "", info)
}

func (c *Controller) showPresentation(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, view.PresentationSettings(auth.Account(r.Context()).Username, c.presentationBundles(), callerimport.Starters()))
}

func (c *Controller) renderSettings(w http.ResponseWriter, r *http.Request, status int, errMsg, info string) {
	acc := auth.Account(r.Context())
	players, err := c.svc.Players(r.Context(), acc) // its own player first, then its guests
	if err == nil && len(players) == 0 {
		err = errors.New("the account has no player")
	}
	if err != nil {
		serverError(w, err)
		return
	}
	lastAdmin, err := c.svc.LastAdmin(r.Context(), acc)
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, r, status, view.Settings(acc, players[0], players[1:], lastAdmin, errMsg, info))
}

// setColor stores the accent color of the account's player and shows the settings again.
func (c *Controller) setColor(w http.ResponseWriter, r *http.Request) {
	err := c.svc.SetColor(r.Context(), auth.Account(r.Context()), r.FormValue("color"))
	if err != nil && !errors.Is(err, service.ErrInvalid) {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// setEmail changes the email of the account.
func (c *Controller) setEmail(w http.ResponseWriter, r *http.Request) {
	_, err := c.svc.SetEmail(r.Context(), auth.Account(r.Context()), r.FormValue("email"))
	c.respondSettings(w, r, err)
}

// setInvisible stores whether the account hides its presence from its friends.
func (c *Controller) setInvisible(w http.ResponseWriter, r *http.Request) {
	_, err := c.svc.SetInvisible(r.Context(), auth.Account(r.Context()), r.FormValue("invisible") == "1")
	c.respondSettings(w, r, err)
}

// changePassword sets a new password after the current one was entered; the account's
// other sessions are logged out.
func (c *Controller) changePassword(w http.ResponseWriter, r *http.Request) {
	err := auth.ChangePassword(r, c.svc, r.FormValue("current"), r.FormValue("password"))
	if err != nil {
		c.respondSettings(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?password-changed", http.StatusSeeOther)
}

// deleteAccount deletes the account after its password was entered again, and logs out.
func (c *Controller) deleteAccount(w http.ResponseWriter, r *http.Request) {
	if err := c.svc.DeleteAccount(r.Context(), auth.Account(r.Context()), r.FormValue("password")); err != nil {
		c.respondSettings(w, r, err)
		return
	}
	if err := auth.Logout(w, r, c.svc); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// respondSettings answers a change on the settings page: back to it, with the message of
// the error if it failed.
func (c *Controller) respondSettings(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	if msg, ok := errorText(view.T(r.Context()), err); ok {
		c.renderSettings(w, r, http.StatusBadRequest, msg, "")
		return
	}
	serverError(w, err)
}
