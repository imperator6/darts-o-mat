package view

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
)

// textsEN are the English texts, the default language: complete, so every other
// language falls back to them.
type textsEN struct{}

func (textsEN) Decimal(f float64) string     { return strconv.FormatFloat(f, 'f', 1, 64) }
func (textsEN) Percent(ratio float64) string { return strconv.Itoa(int(math.Round(ratio*100))) + "%" }

func (textsEN) NavStats() string        { return "Statistics" }
func (textsEN) NavFriends() string      { return "Friends" }
func (textsEN) NavBoards() string       { return "Boards" }
func (textsEN) NavSettings() string     { return "Settings" }
func (textsEN) SettingsAccount() string { return "Account" }
func (textsEN) AccentColor() string     { return "Accent color" }
func (textsEN) AccentColorHint() string {
	return "Your color on the game page, e.g. as the frame of the card when it is your turn. Without a choice it comes from your name."
}
func (textsEN) ColorAuto() string { return "From my name" }
func (textsEN) ColorName(color string) string {
	if name, ok := map[string]string{"green": "Green", "red": "Red", "sky": "Sky blue", "violet": "Violet", "pink": "Pink", "orange": "Orange"}[color]; ok {
		return name
	}
	return color
}
func (textsEN) Logout() string       { return "Log out" }
func (textsEN) Language() string     { return "Language" }
func (textsEN) SoundOn() string      { return "🔊 Sound on" }
func (textsEN) SoundOff() string     { return "🔇 Sound off" }
func (textsEN) SoundBlocked() string { return "🔈 Click for sound" }

func (textsEN) PresentationTitle() string { return "Sounds & animations" }
func (textsEN) PresentationScope() string {
	return "These settings apply only to this browser, not your account or other devices. Changes are saved automatically. Previews never change a game."
}
func (textsEN) PresentationCaller() string     { return "Caller" }
func (textsEN) PresentationEffects() string    { return "Sound effects" }
func (textsEN) PresentationAnimations() string { return "Animations" }
func (textsEN) PresentationEnabled() string    { return "Enabled" }
func (textsEN) PresentationBundle() string     { return "Style or voice" }
func (textsEN) PresentationVolume() string     { return "Volume" }
func (textsEN) PresentationIntensity() string  { return "Intensity" }
func (textsEN) PresentationSubtle() string     { return "Subtle" }
func (textsEN) PresentationFull() string       { return "Full" }
func (textsEN) PresentationClassic() string    { return "Classic" }
func (textsEN) PresentationQuiet() string      { return "Quiet" }
func (textsEN) PresentationMinimal() string    { return "Minimal" }
func (textsEN) PresentationDarts() string      { return "Individual darts" }
func (textsEN) PresentationTotals() string     { return "Visit totals and busts" }
func (textsEN) PresentationCheckout() string   { return "Checkouts and next targets" }
func (textsEN) PresentationWins() string       { return "Leg, set and match wins" }
func (textsEN) PresentationPreview() string    { return "Preview" }
func (textsEN) PresentationNoCaller() string {
	return "No caller recordings are installed. See “Install caller voices” below, or ask whoever runs this darts-o-mat. Sound effects and animations still work."
}
func (textsEN) CallerInstallTitle() string { return "Install caller voices" }
func (textsEN) CallerInstallIntro() string {
	return "This is done by whoever can copy files onto the computer running this darts-o-mat. A web administrator account is not needed. If you play on someone else's darts-o-mat, ask them to do it."
}
func (textsEN) CallerInstallSetup() string {
	return "Once: choose a caller folder on that computer and tell darts-o-mat where it is when it starts. There are two ways that do the same; use one of them (if both are set, the flag wins):"
}
func (textsEN) CallerInstallFlag() string {
	return "The flag -caller-dir is added to the command that starts darts-o-mat:"
}
func (textsEN) CallerInstallEnv() string {
	return "The environment variable DARTS_O_MAT_CALLER_DIR is a setting of the computer, service or container that darts-o-mat is started in, which it reads at start. It suits services and containers, where you don't type the command yourself:"
}
func (textsEN) CallerInstallDocker() string {
	return "With Docker, mount the folder into the container and set the variable to its path inside the container (add this to your usual docker run command):"
}
func (textsEN) CallerInstallDownload() string {
	return "Download one of these supported ZIP files:"
}
func (textsEN) CallerInstallCopy() string {
	return "Copy the ZIP, without unpacking it, directly into that caller folder on the computer running darts-o-mat — not onto the device you play on. This page cannot upload files."
}
func (textsEN) CallerInstallRestart() string {
	return "Restart darts-o-mat to prepare the recordings. Then return here, enable Caller, choose the voice and press Preview. Existing voices and the original ZIP are kept."
}
func (textsEN) CallerInstallTerms() string {
	return "Recordings come from the Darts-Caller community and are not included with darts-o-mat. The source's terms still apply. Downloads contact the file host only when you follow a link. Missing phrases stay silent."
}
func (textsEN) CallerInstallProject() string { return "Darts-Caller on GitHub (maintained project)" }
func (textsEN) CallerInstallCatalogue() string {
	return "Legacy Darts-Caller voice catalogue"
}
func (textsEN) CallerInstallSupported() string {
	return "Only the three ZIPs linked above are supported here. Other voices or changed archives in the wider catalogue cannot be prepared automatically."
}
func (textsEN) PresentationNoJavaScript() string {
	return "JavaScript is needed to save browser settings and play previews."
}
func (textsEN) PresentationSessionOnly() string {
	return "These changes work on this page but cannot be saved in this browser."
}
func (textsEN) PresentationSource() string { return "Source and credits" }
func (textsEN) PresentationLanguage(language string) string {
	switch language {
	case "en":
		return "English"
	case "de":
		return "German"
	default:
		return "Other language"
	}
}

func (textsEN) AroundTheClock() string   { return "Around the Clock" }
func (textsEN) Cricket() string          { return "Cricket" }
func (textsEN) FreeThrow() string        { return "Free throw" }
func (textsEN) CricketStandard() string  { return "Standard" }
func (textsEN) CricketCutThroat() string { return "Cut-Throat" }
func (textsEN) WithBull() string         { return " with bull" }
func (textsEN) MultiplierSkips() string  { return ", doubles/triples skip" }
func (textsEN) FirstToSets(sets, legs int) string {
	return "First to " + strconv.Itoa(sets) + " sets of " + strconv.Itoa(legs) + " " + plural(legs, "leg", "legs")
}

func (textsEN) ToTournament() string  { return "To the tournament" }
func (textsEN) Rematch() string       { return "Rematch" }
func (textsEN) ToRematch() string     { return "To the rematch" }
func (textsEN) BullOff() string       { return "Bull-off" }
func (textsEN) SetN(n int) string     { return "Set " + strconv.Itoa(n) }
func (textsEN) LegN(n int) string     { return "Leg " + strconv.Itoa(n) }
func (textsEN) RoundN(n int) string   { return "Round " + strconv.Itoa(n) }
func (textsEN) InvitedToGame() string { return "You're invited to this game." }
func (textsEN) Accept() string        { return "Accept" }
func (textsEN) Decline() string       { return "Decline" }
func (textsEN) GuestMark() string     { return "(guest)" }
func (textsEN) Accepted() string      { return "accepted" }
func (textsEN) Invited() string       { return "invited" }
func (textsEN) Uninvite() string      { return "Withdraw" }
func (textsEN) AbortGame() string     { return "Abort game" }
func (textsEN) EndGame() string       { return "End" }
func (textsEN) EndGameConfirm() string {
	return "End free throw? Your darts stay in your heatmap."
}
func (textsEN) GameEnded() string   { return "Free throw ended" }
func (textsEN) StatusEnded() string { return "ended" }
func (textsEN) BoardInUse() string  { return "in use, the other game loses it" }
func (textsEN) LandingLead() string {
	return "A free, open-source darts scorer that you host yourself. Enter your throws or let cameras detect them – the score is counted for you."
}

func (textsEN) LandingFeatureTitle(i int) string {
	return [...]string{"Self-hosted", "Free & open source", "Auto-scoring", "Play together"}[i%4]
}

func (textsEN) LandingFeatureText(i int) string {
	return [...]string{
		"One program or one container, with SQLite for the living room or PostgreSQL for more. Your games and data stay with you.",
		"Licensed under the AGPL-3.0. No subscription, no account at somebody else’s service.",
		"darts-o-cam detects the darts with cheap cameras at the board and enters them into the running game.",
		"X01, Around the Clock, Cricket and segment training, legs and sets, knockout and round-robin tournaments, friends, guests, bots to practise against and statistics.",
	}[i%4]
}

func (textsEN) ProjectPage() string    { return "Downloads" }
func (textsEN) ProjectPageURL() string { return buildinfo.PageURL }
func (textsEN) ProjectPageHint() string {
	return "The project page has darts-o-cam for the computer with the cameras, the server and the instructions."
}
func (textsEN) About() string { return "About darts-o-mat" }

func (textsEN) Imprint() string { return "Imprint" }
func (textsEN) Privacy() string { return "Privacy policy" }
func (textsEN) PageHint() string {
	return "Plain text, line breaks stay. The footer of every page links it, also for visitors who aren't logged in; without a text the page says that there is none yet."
}
func (textsEN) NoImprint() string { return "This server has no imprint yet." }
func (textsEN) NoPrivacy() string { return "This server has no privacy policy yet." }
func (textsEN) SavePage() string  { return "Save" }
func (textsEN) ShowPage() string  { return "Show page" }
func (textsEN) Saved() string     { return "Saved." }
func (textsEN) ErrPageTooLong(max int) string {
	return "The text is too long, at most " + strconv.Itoa(max) + " characters."
}
func (textsEN) AdminTitle() string { return "Administration" }
func (textsEN) AdminHint() string {
	return "Settings of this server for everyone who uses it. The first account registered is an admin; admins can make other accounts admins."
}
func (textsEN) AdminLinkHint() string {
	return "You are an admin of this server: you open and close the registration, write the imprint and the privacy policy and choose the other admins."
}
func (textsEN) OpenAdmin() string         { return "Open administration" }
func (textsEN) RegistrationTitle() string { return "Registration" }
func (textsEN) RegistrationIsOpen() string {
	return "Registration is open: anyone who reaches this server can create an account."
}
func (textsEN) RegistrationIsClosed() string {
	return "Registration is closed: nobody can create a new account."
}
func (textsEN) SiteStatsTitle() string { return "Statistics" }
func (textsEN) SiteStatsHint(days int) string {
	return "Counted from what this server stores. Games count once they are completed. Darts count in the games started in the last " + strconv.Itoa(days) + " days, also running and aborted ones."
}
func (textsEN) ActiveAccounts(days int) string {
	return "Accounts active in the last " + strconv.Itoa(days) + " days"
}
func (textsEN) NewAccounts(days int) string {
	return "New accounts in the last " + strconv.Itoa(days) + " days"
}
func (textsEN) DisabledAccounts() string { return "Disabled accounts" }
func (textsEN) CameraBoards() string     { return "Boards with a camera" }
func (textsEN) UsedBoards(days int) string {
	return "Boards played on in the last " + strconv.Itoa(days) + " days"
}
func (textsEN) RunningGames() string { return "Running games" }
func (textsEN) CompletedGames(days int) string {
	return "Games completed in the last " + strconv.Itoa(days) + " days"
}
func (textsEN) AbortedGames() string                { return "Aborted games" }
func (textsEN) CompletedOfMode(mode string) string  { return "Completed games: " + mode }
func (textsEN) RunningCompletedTournaments() string { return "Tournaments running / completed" }
func (textsEN) CameraDarts() string                 { return "Of them detected by a camera" }
func (textsEN) RecentDarts(days int) string {
	return "Darts, " + strconv.Itoa(days) + " days"
}
func (textsEN) AccountsTitle() string { return "Accounts" }
func (textsEN) AccountsHint(limit int) string {
	return "The " + strconv.Itoa(limit) + " newest accounts; search finds the others by username or email. A disabled account can't log in, its games and boards stay. Admins can be neither disabled nor deleted here: take the role away first."
}
func (textsEN) SearchAccounts() string { return "Username or email" }
func (textsEN) Search() string         { return "Search" }
func (textsEN) MoreAccounts(limit int) string {
	return "Only the first " + strconv.Itoa(limit) + " are shown; search more precisely to find the others."
}
func (textsEN) NoAccounts() string            { return "No account found." }
func (textsEN) Registered(date string) string { return "registered " + date }
func (textsEN) LastSeen(date string) string   { return "last active " + date }
func (textsEN) NeverSeen() string             { return "never active" }
func (textsEN) AdminBadge() string            { return "Admin" }
func (textsEN) DisabledBadge() string         { return "Disabled" }
func (textsEN) DisableAccount() string        { return "Disable" }
func (textsEN) EnableAccount() string         { return "Enable" }
func (textsEN) DeleteOtherAccountConfirm(username string) string {
	return "Delete the account “" + username + "”? It leaves its running games; its player is shown as “Deleted player” in the games that stay. This can't be undone."
}
func (textsEN) ErrAdminAccount() string {
	return "Admins can be neither disabled nor deleted here. Take the admin role away first."
}
func (textsEN) ErrAccountDisabled() string {
	return "This account is disabled. Ask the admin of this server."
}
func (textsEN) Date(t time.Time) string { return t.Local().Format("Jan 2, 2006") }
func (textsEN) CaptchaOn() string {
	return "Registering needs the check that the visitor is a person (Cloudflare Turnstile)."
}
func (textsEN) CaptchaTurnedOff() string {
	return "Cloudflare Turnstile is set up but turned off: registering doesn't check that the visitor is a person."
}
func (textsEN) CaptchaOff() string {
	return "Registering doesn't check that the visitor is a person; the server's start options can turn on Cloudflare Turnstile."
}
func (textsEN) TurnCaptchaOn() string {
	return "Turn on the check"
}
func (textsEN) TurnCaptchaOff() string {
	return "Turn off the check"
}
func (textsEN) OpenRegistration() string {
	return "Open registration"
}
func (textsEN) CloseRegistration() string {
	return "Close registration"
}
func (textsEN) AdminsTitle() string { return "Admins" }
func (textsEN) AdminsHint() string {
	return "Every admin can change everything on this page, make other accounts admins and take the role away again, also from other admins. The last admin can't give it up."
}
func (textsEN) MakeAdmin() string   { return "Make admin" }
func (textsEN) RemoveAdmin() string { return "Remove admin role" }
func (textsEN) RemoveAdminConfirm(username string) string {
	return "Take the admin role from “" + username + "”?"
}

func (textsEN) OpenGames() string   { return "Open games" }
func (textsEN) NoOpenGames() string { return "No game is looking for players right now." }
func (textsEN) PlayersOfSeats(players, seats int) string {
	return strconv.Itoa(players) + " of " + strconv.Itoa(seats) + " players"
}
func (textsEN) FormAverage(average string) string { return "avg. " + average }
func (textsEN) FormHitRate(rate string) string    { return rate + " hits" }
func (textsEN) FormMPR(mpr string) string         { return mpr + " MPR" }
func (textsEN) NewPlayer() string                 { return "new" }
func (textsEN) JoinLobby() string                 { return "Join" }
func (textsEN) LobbiesHint() string {
	return "Games and tournaments that look for players. Narrow the list down to the one that fits and join: it starts as soon as every seat is taken."
}
func (textsEN) LobbiesShown(shown, total int) string {
	return strconv.Itoa(shown) + " of " + strconv.Itoa(total) + " open games"
}
func (textsEN) NoMatchingGames() string     { return "No open game fits these filters." }
func (textsEN) WaitingMinutes(n int) string { return "waiting for " + strconv.Itoa(n) + " min" }
func (textsEN) WaitingHours(n int) string   { return "waiting for " + strconv.Itoa(n) + " h" }
func (textsEN) WaitingDays(n int) string    { return "waiting for " + strconv.Itoa(n) + " days" }
func (textsEN) GameMode() string            { return "Game mode" }
func (textsEN) FilterAny() string           { return "Any" }
func (textsEN) FilterYes() string           { return "Yes" }
func (textsEN) FilterNo() string            { return "No" }
func (textsEN) FilterReset() string         { return "Reset filters" }
func (textsEN) Strangers() string           { return "Strangers" }
func (textsEN) AllowStrangers() string      { return "Let strangers join" }
func (textsEN) StrangerSeats() string       { return "Players in total" }
func (textsEN) StrangersHint() string {
	return "The game shows up in the list of open games while one of its players is online, and starts once all seats are taken. It needs a time per turn. A tournament needs at least 3 players."
}
func (textsEN) WaitingForSeats(n int) string {
	if n == 1 {
		return "Waiting for 1 more player."
	}
	return "Waiting for " + strconv.Itoa(n) + " more players."
}
func (textsEN) ErrNoSeat() string { return "There is no free seat anymore." }
func (textsEN) ErrOpenWithoutTurnLimit() string {
	return "A game for strangers needs a time per turn, so that nobody who went away holds it up."
}
func (textsEN) DeletedPlayer() string { return "Deleted player" }
func (textsEN) DeleteGuest() string   { return "Delete" }
func (textsEN) DeleteGuestConfirm(name string) string {
	return "Delete the guest " + name + "? Their games stay, with them shown as a deleted player."
}
func (textsEN) ErrGuestBusy() string {
	return "This guest takes part in a running game or tournament. Finish or abort it first."
}
func (textsEN) DeleteAccountTitle() string { return "Delete account" }
func (textsEN) DeleteAccountHint() string {
	return "Deletes your login, your friendships, your boards and your guests. Your own running games and tournaments are aborted, in those of others you leave. Finished games stay for the others, with you shown as a deleted player. This can't be undone."
}
func (textsEN) DeleteAccountButton() string { return "Delete my account" }
func (textsEN) DeleteAccountConfirm() string {
	return "Really delete your account? This can't be undone."
}
func (textsEN) ErrWrongPassword() string    { return "The password is wrong." }
func (textsEN) ChangePasswordTitle() string { return "Password" }
func (textsEN) ChangePasswordHint() string {
	return "Enter your current password and a new one with at least 8 characters. You stay logged in here; everywhere else you are logged out."
}
func (textsEN) CurrentPassword() string      { return "Current password" }
func (textsEN) NewPassword() string          { return "New password" }
func (textsEN) ChangePasswordButton() string { return "Change password" }
func (textsEN) PasswordChanged() string      { return "Your password was changed." }
func (textsEN) ErrInvalidPassword() string {
	return "The password must be 8 to 72 characters long."
}
func (textsEN) ErrTooManyGuests(max int) string {
	return "You can have at most " + strconv.Itoa(max) + " guests. Delete guests you don't need anymore under “Settings”."
}
func (textsEN) ErrTooManyFriends(max int) string {
	return "You can have at most " + strconv.Itoa(max) + " friends, counting the requests you sent. Remove a friend or withdraw a request first."
}
func (textsEN) ErrLastAdmin() string {
	return "You are the only admin of this server, so you can't delete your account or give up the admin role: the server would be left without one. First make another account an admin under “Administration”."
}
func (textsEN) LeaveGame() string { return "Leave game" }
func (textsEN) LeaveGameConfirm() string {
	return "Really leave the game? The others play on without you."
}
func (textsEN) PlayerLeft() string { return "left" }
func (textsEN) YouLeft() string    { return "You left this game. You can still look at it." }
func (textsEN) CamerasMissing(board string, watching, cameras int) string {
	if watching == 0 {
		return "The cameras at board “" + board + "” don't detect darts: enter them by hand, or look at darts-o-cam."
	}
	return "Only " + strconv.Itoa(watching) + " of " + strconv.Itoa(cameras) + " cameras at board “" + board + "” detect darts: look at darts-o-cam."
}
func (textsEN) SmallFrames(board, camera string, width, height int) string {
	return "Camera “" + camera + "” at board “" + board + "” only delivers " + strconv.Itoa(width) + "×" + strconv.Itoa(height) + " pixels, so it detects darts poorly. Often its USB connection is too slow: plug it into another USB port or use another cable, then reconnect the cameras in darts-o-cam."
}
func (textsEN) GridMismatch(board, camera string) string {
	return "The calibration of camera “" + camera + "” at board “" + board + "” doesn't fit the board anymore, maybe the camera was moved: calibrate it again in darts-o-cam."
}
func (textsEN) BoardWarning(board string) string {
	return "darts-o-cam reports a problem at board “" + board + "”: look at darts-o-cam."
}
func (textsEN) ErrCantLeave() string {
	return "You can't leave this game."
}
func (textsEN) EnterDart() string     { return "Enter a dart" }
func (textsEN) HideKeypad() string    { return "Hide keypad" }
func (textsEN) ShowKeypad() string    { return "Show keypad" }
func (textsEN) ShowDartboard() string { return "Show dartboard" }
func (textsEN) PlayOnBoard() string   { return "Play on this board" }
func (textsEN) RemoveBoard() string   { return "No board: enter the darts by hand" }
func (textsEN) RemoveBoardConfirm() string {
	return "Take your players off the board? From now on you enter their darts by hand, for example because the board is broken."
}
func (textsEN) BoardInUseConfirm() string {
	return "Another game is on this board. Move the board to this game? The other game continues without a board."
}
func (textsEN) AbortGameConfirm() string {
	return "Really abort the game? It won't count in the statistics."
}

func (textsEN) WinsGame(name string) string  { return "🏆 " + name + " wins!" }
func (textsEN) Duration(clock string) string { return "Duration " + clock }
func (textsEN) NewGame() string              { return "New game" }
func (textsEN) GameAborted() string          { return "Game aborted" }
func (textsEN) CheckoutSuggestion() string   { return "Suggested checkout" }
func (textsEN) Checkout() string             { return "Checkout" }
func (textsEN) PullDarts() string            { return "Pull out the darts" }
func (textsEN) ThenSet(n int) string         { return "Then set " + strconv.Itoa(n) + " starts." }
func (textsEN) ThenLeg(n int) string         { return "Then leg " + strconv.Itoa(n) + " starts." }
func (textsEN) ThenPlayer(name string) string {
	return "Then it's " + name + "'s turn."
}
func (textsEN) CameraSeesTakeout() string { return "The camera notices the takeout by itself." }
func (textsEN) DartsPulled() string       { return "Darts pulled out" }
func (textsEN) UndoLastDart() string      { return "↶ Undo last dart" }
func (textsEN) Starts(name string) string { return name + " starts!" }
func (textsEN) SetTo(name string) string  { return "Set to " + name + "!" }
func (textsEN) LegTo(name string) string  { return "Leg to " + name + "!" }
func (textsEN) Busted() string            { return "bust" }
func (textsEN) Win() string               { return "Win" }
func (textsEN) ToThrow() string           { return "to throw" }
func (textsEN) Next() string              { return "next" }
func (textsEN) SetsWon(n int) string {
	return strconv.Itoa(n) + " " + plural(n, "set", "sets") + " won"
}
func (textsEN) LegsWon(n int) string {
	return strconv.Itoa(n) + " " + plural(n, "leg", "legs") + " won"
}
func (textsEN) Remaining() string   { return "Left" }
func (textsEN) Average3() string    { return "3-dart avg." }
func (textsEN) AverageHint() string { return "Points per 3 darts" }
func (textsEN) Target() string      { return "Target" }
func (textsEN) HitRate() string     { return "Hit rate" }

func (textsEN) Multiplier() string  { return "Multiplier" }
func (textsEN) Single() string      { return "Single" }
func (textsEN) Double() string      { return "Double" }
func (textsEN) Triple() string      { return "Triple" }
func (textsEN) Bull() string        { return "Bull" }
func (textsEN) Bullseye() string    { return "Bullseye" }
func (textsEN) Dartboard() string   { return "Dartboard" }
func (textsEN) Miss() string        { return "Miss" }
func (textsEN) Hit() string         { return "Hit" }
func (textsEN) OtherNumber() string { return "Enter another number" }
func (textsEN) Correct() string     { return "Correct" }
func (textsEN) CorrectDart() string { return "Correct dart:" }
func (textsEN) DartBy(dart, name string) string {
	return dart + " by " + name
}
func (textsEN) CorrectHint() string {
	return "Choose what was hit instead; points, score left and statistics are recalculated."
}
func (textsEN) Cancel() string { return "Cancel" }
func (textsEN) BullOffRule(name string) string {
	return name + " throws at the bull. Closest starts; on a tie the tied players throw again."
}
func (textsEN) BullOffAgain() string { return "Throw-off" }
func (textsEN) BullOffTie() string   { return "Tie! Who was closer? Otherwise throw again." }
func (textsEN) WasCloser(name string) string {
	return name + " was closer"
}

func (textsEN) History() string    { return "History" }
func (textsEN) Statistics() string { return "Statistics" }
func (textsEN) Player() string     { return "Player" }
func (textsEN) Round() string      { return "Round" }
func (textsEN) Darts() string      { return "Darts" }
func (textsEN) Points() string     { return "Points" }
func (textsEN) Highest() string    { return "Highest" }
func (textsEN) Hits() string       { return "Hits" }
func (textsEN) Finished() string   { return "✓ done" }

func (textsEN) ErrInput() string       { return "Invalid input." }
func (textsEN) ErrTripleBull() string  { return "There is no triple bull." }
func (textsEN) ErrNoSuchField() string { return "That field doesn't exist." }
func (textsEN) ErrChangesThrowers() string {
	return "This correction would change who threw the following darts (e.g. a bust in the middle of a turn). Undo the later darts instead and enter them again."
}
func (textsEN) ErrEndsEarlier() string {
	return "With this correction the game would have been over before later darts. Undo the later darts instead."
}
func (textsEN) ErrNoBullOffTie() string { return "Nobody is tied in the bull-off right now." }
func (textsEN) ErrNoInvitation() string { return "This invitation doesn't exist anymore." }
func (textsEN) ErrCompleted() string {
	return "The result is final, the game can't be changed anymore."
}
func (textsEN) Offline() string {
	return "No connection to the server – try again in a moment."
}
func (textsEN) ErrNotOver() string               { return "The game isn't over yet." }
func (textsEN) NewVersion(version string) string { return "Version " + version + " available" }
func (textsEN) ErrGameOver() string              { return "The game is already over." }
func (textsEN) ErrPullDartsFirst() string {
	return "Pull out the darts first, then it's the next player's turn."
}
func (textsEN) ErrNotReady() string      { return "Not everyone invited has accepted yet." }
func (textsEN) ErrAborted() string       { return "The game was aborted." }
func (textsEN) ErrNothingToUndo() string { return "There is no dart to undo." }
func (textsEN) ErrForbidden() string     { return "You aren't allowed to do that in this game." }

func (textsEN) HomeTitle() string { return "Home" }
func (textsEN) FriendRequests(n int) string {
	if n == 1 {
		return "You have a new friend request."
	}
	return "You have " + strconv.Itoa(n) + " new friend requests."
}
func (textsEN) Show() string                    { return "Show" }
func (textsEN) Tournaments() string             { return "Tournaments" }
func (textsEN) Invitations() string             { return "Invitations" }
func (textsEN) TournamentInvitations() string   { return "Tournament invitations" }
func (textsEN) WithPlayers(names string) string { return "with " + names }
func (textsEN) PlayerCount(n int) string {
	return strconv.Itoa(n) + " " + plural(n, "player", "players")
}
func (textsEN) GuestsHint() string {
	return "For fellow players without an account of their own. Only you see them."
}
func (textsEN) Name() string          { return "Name" }
func (textsEN) GuestName() string     { return "Name of the guest player" }
func (textsEN) Add() string           { return "Add" }
func (textsEN) RecentGames() string   { return "Recent games" }
func (textsEN) StatusAborted() string { return "aborted" }
func (textsEN) StatusWaiting() string { return "waiting" }
func (textsEN) StatusOver() string    { return "over" }
func (textsEN) StatusRunning() string { return "running" }
func (textsEN) GameFormat() string    { return "Format" }
func (textsEN) SingleGame() string    { return "Single game" }
func (textsEN) Knockout() string      { return "Knockout tournament" }
func (textsEN) RoundRobin() string    { return "Round robin" }
func (textsEN) TournamentHint(min, max int) string {
	return "A tournament needs " + strconv.Itoa(min) + " to " + strconv.Itoa(max) + " players; the order is drawn, every game has the settings chosen here."
}
func (textsEN) Legs() string        { return "Legs" }
func (textsEN) Sets() string        { return "Sets" }
func (textsEN) LegsToWin() string   { return "Legs to win" }
func (textsEN) SetsToWin() string   { return "Sets to win" }
func (textsEN) MoreOptions() string { return "More options" }
func (textsEN) LegsHint() string {
	return "Whoever checks out wins the leg at once; each leg is started by the next player. With sets, this counts per set."
}
func (textsEN) NoSets() string { return "No sets" }
func (textsEN) SetsHint() string {
	return "Whoever wins the legs of a set first wins the set; each set is started by the next player."
}
func (textsEN) WhoStarts() string { return "Who starts" }
func (textsEN) BullOffOptionHint() string {
	return "– closest to the bull; with cameras to the millimetre"
}
func (textsEN) TurnLimit() string   { return "Time per turn" }
func (textsEN) NoTurnLimit() string { return "No limit" }
func (textsEN) QuickMatch() string  { return "Quick match" }
func (textsEN) QuickMatchHint() string {
	return "Plays against someone of about your strength: you join a game that waits, or wait for an opponent yourself. The longer the search takes, the bigger the difference may be. X01 501 with double out, Around the Clock with the bull at the end, segment training (Inner, Outer, Double, Triple, 20 hits) or standard Cricket, one leg, a minute per turn."
}
func (textsEN) FindOpponent() string { return "Find an opponent" }
func (textsEN) QuickMatchWaiting() string {
	return "Looking for an opponent of about your strength. The longer you wait, the bigger the difference may be; keep this page open, it starts by itself."
}
func (textsEN) Strength() string    { return "Strength" }
func (textsEN) AboutMine() string   { return "About mine" }
func (textsEN) FilterBull() string  { return "Bull at the end" }
func (textsEN) FilterSkips() string { return "Doubles/triples skip" }
func (textsEN) TurnTime(seconds int) string {
	switch {
	case seconds == 60:
		return "1 minute"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + " minutes"
	}
	return strconv.Itoa(seconds) + " seconds"
}
func (textsEN) TurnLimitHint(skips int) string {
	return "Whoever takes longer misses the turn, and after " + strconv.Itoa(skips) + " missed turns in a row they leave the game."
}
func (textsEN) RoundLimit() string {
	return "Rounds per leg, at most"
}
func (textsEN) RoundLimitHint() string {
	return "After the last round the player ahead wins the leg: in X01 the lowest rest, in Around the Clock the furthest target, in segment training the most hits, in Cricket the most points (in Cut-Throat the fewest), then the most marks. Of players who are level, the one who threw later in the round wins. Free throw ends there."
}
func (textsEN) MaxRounds(n int) string {
	return "At most " + strconv.Itoa(n) + " rounds"
}
func (textsEN) RoundOf(n, limit int) string {
	return "Round " + strconv.Itoa(n) + "/" + strconv.Itoa(limit)
}
func (textsEN) TurnTimeLeft() string    { return "Time left for the turn" }
func (textsEN) Players() string         { return "Players" }
func (textsEN) InviteFriends() string   { return "Invite friends" }
func (textsEN) NoFriendsBefore() string { return "Add other accounts under " }
func (textsEN) NoFriendsAfter() string  { return " to invite them." }
func (textsEN) ManageFriends() string   { return "Manage" }
func (textsEN) Board() string           { return "Board" }
func (textsEN) NoBoard() string         { return "none" }
func (textsEN) X01Description() string  { return "Play down from 301, 501 or 701 to exactly 0." }
func (textsEN) CricketDescription() string {
	return "Close 15 to 20 (or 10 to 20) and the bull with three marks each, then score on what your opponents haven't closed."
}
func (textsEN) FreeThrowDescription() string {
	return "Throw wherever you like: no score, no winner. Your darts go into your heatmap."
}
func (textsEN) CricketVariant() string { return "Variant" }
func (textsEN) CricketVariantHint() string {
	return "Standard: you score on numbers your opponents haven't closed, and you win with all numbers closed if nobody has more points. Cut-Throat: the points go to your opponents instead, and you win if nobody has fewer."
}
func (textsEN) CricketNumbers() string         { return "Numbers" }
func (textsEN) CricketFifteenToTwenty() string { return "15–20" }
func (textsEN) CricketTenToTwenty() string     { return "10–20" }
func (textsEN) CricketNumbersHint() string {
	return "10–20 adds the numbers 10 to 14, also known as Tactics."
}
func (textsEN) StartScore() string           { return "Starting score" }
func (textsEN) CheckOutWith() string         { return "Check out with" }
func (textsEN) AnyDart() string              { return "any dart" }
func (textsEN) DoubleOrTriple() string       { return "double or triple" }
func (textsEN) StartMode(mode string) string { return "Start " + mode }
func (textsEN) Rules() string                { return "Rules" }
func (textsEN) ChooseMode() string           { return "Choose a game mode first." }

func (textsEN) BoardsHint() string {
	return "Your dartboards, e.g. one in the basement and one at the club. When starting a game you choose the board it's played on; its cameras then enter the throws by themselves."
}
func (textsEN) CameraTokenFor(board string) string { return "Camera token for “" + board + "”" }
func (textsEN) TokenShownOnce() string {
	return "It's shown only now. Enter both in darts-o-cam on the computer with the cameras, under “Settings”:"
}
func (textsEN) Server() string      { return "Server" }
func (textsEN) CameraToken() string { return "Camera token" }
func (textsEN) CalibrationHint() string {
	return "The calibration stays on the computer with the cameras, not on this server: darts-o-cam does it there."
}
func (textsEN) DownloadCam() string       { return "Download darts-o-cam" }
func (textsEN) CameraTokenActive() string { return "Camera token active" }
func (textsEN) CreateCameraToken() string { return "Create camera token" }
func (textsEN) NewCameraToken() string    { return "Create a new camera token" }
func (textsEN) Delete() string            { return "Delete" }
func (textsEN) BoardNameExample() string  { return "Name, e.g. basement" }
func (textsEN) BoardName() string         { return "Name of the board" }

func (textsEN) Login() string        { return "Log in" }
func (textsEN) Register() string     { return "Register" }
func (textsEN) Username() string     { return "Username" }
func (textsEN) Password() string     { return "Password" }
func (textsEN) NoAccountYet() string { return "No account yet?" }
func (textsEN) UsernameHint() string {
	return "3 to 32 characters: letters, digits, dot, hyphen or underscore. Others invite you to games with it."
}
func (textsEN) Email() string         { return "Email" }
func (textsEN) EmailOptional() string { return "Email (optional)" }
func (textsEN) EmailHint() string {
	return "Optional. Nothing is sent to it yet; it is only stored for the account. Leave it empty to remove it."
}
func (textsEN) SaveEmail() string { return "Save" }
func (textsEN) Incognito() string { return "Incognito" }
func (textsEN) IncognitoHint() string {
	return "Your friends see you offline: neither that you are online nor that you are in a game. You still see theirs."
}
func (textsEN) AppearOffline() string { return "Appear offline" }
func (textsEN) ErrInvalidEmail() string {
	return "Please enter a valid email address, or leave it empty."
}
func (textsEN) ErrEmailTaken() string { return "Another account uses this email address already." }
func (textsEN) ErrTooManyLogins() string {
	return "Too many failed attempts. Please try again in a few minutes."
}
func (textsEN) ErrCaptcha() string {
	return "Please complete the check that you are not a robot and try again."
}
func (textsEN) DisplayName() string { return "Display name" }
func (textsEN) DisplayNameHint() string {
	return "Your name in games. Leave it empty to use the username."
}
func (textsEN) PasswordHint() string  { return "At least 8 characters." }
func (textsEN) CreateAccount() string { return "Create account" }
func (textsEN) RegistrationClosed() string {
	return "This server doesn't take new registrations at the moment."
}
func (textsEN) AlreadyRegistered() string { return "Already registered?" }

func (textsEN) FriendsHint() string {
	return "You can only invite friends to games. A friendship counts once the other side accepts your request."
}
func (textsEN) SendRequest() string     { return "Send request" }
func (textsEN) RequestsToYou() string   { return "Requests to you" }
func (textsEN) AcceptRequest() string   { return "Accept" }
func (textsEN) DeclineRequest() string  { return "Decline" }
func (textsEN) YourFriends() string     { return "Your friends" }
func (textsEN) NoFriendsYet() string    { return "No friends yet." }
func (textsEN) Remove() string          { return "Remove" }
func (textsEN) SentRequests() string    { return "Sent requests" }
func (textsEN) WithdrawRequest() string { return "Withdraw" }
func (textsEN) PresenceOnline() string  { return "Online" }
func (textsEN) PresencePlaying() string { return "In a game" }
func (textsEN) PresenceOffline() string { return "Offline" }

func (textsEN) TargetTraining() string    { return "Target training" }
func (textsEN) AllTargetGames() string    { return "All target games" }
func (textsEN) TrainingSequences() string { return "Sequences" }
func (textsEN) TargetAccuracy() string    { return "Accuracy by target type" }
func (textsEN) TargetAccuracyHint() string {
	return "Hits / attempts. Each dart counts for the target you aimed at, wherever it landed."
}
func (textsEN) NoTargetAttempts() string { return "No attempts from completed target games yet." }

func (textsEN) StatsHint() string {
	return "Over all finished games and tournaments of you and your guest players."
}
func (textsEN) NoFinishedGames() string { return "No finished games yet." }
func (textsEN) Heatmap() string         { return "Where your darts land" }
func (textsEN) AllModes() string        { return "All modes" }
func (textsEN) RatePlayers() string     { return "Rate your opponents" }
func (textsEN) RatePlayersHint() string {
	return "Others see the share of thumbs up from 3 ratings on, e.g. in the list of open games."
}
func (textsEN) ThumbUp() string         { return "Good opponent" }
func (textsEN) ThumbDown() string       { return "Bad opponent" }
func (textsEN) RatingsReceived() string { return "Thumbs you got from other players" }
func (textsEN) LeftEarly() string       { return "Left early (games / tournaments)" }
func (textsEN) BoardRequired() string   { return "Board required" }
func (textsEN) BoardOnlyOption() string { return "Only players with a board can take part" }
func (textsEN) BoardOnlyHint() string {
	return "Everyone needs a board, you and invited friends too: the cameras report the darts, nobody has to type them in, and the game flows."
}
func (textsEN) NeedsBoard() string { return "You need a board to join." }
func (textsEN) ErrBoardRequired() string {
	return "This game is only for players with a board. Choose one."
}
func (textsEN) ErrBoardBusy() string {
	return "This board is in a running game that needs it, so it cannot be taken."
}
func (textsEN) ErrStarted() string { return "It has started already." }
func (textsEN) LobbyHint() string {
	return "Add your players and invite friends, then start. Who throws first is drawn at the start."
}
func (textsEN) FirstPlayerHint() string {
	return "Who is in the lobby first; add more players and invite friends there."
}
func (textsEN) StartsWhenFull() string {
	return "Open for strangers: it starts by itself once every seat is taken."
}
func (textsEN) StartTournament() string { return "Start tournament" }
func (textsEN) NewGuest() string        { return "New guest" }
func (textsEN) Bot() string             { return "Bot" }
func (textsEN) AgainstPeople() string   { return "Against people" }
func (textsEN) AgainstBots() string     { return "Against bots" }
func (textsEN) Opponents() string       { return "Opponents" }
func (textsEN) Disciplines() string     { return "Disciplines" }
func (textsEN) BotStrength() string     { return "Strength" }

func (textsEN) DisciplineStandard() string { return "Standard" }
func (textsEN) BotMark(spread, strength string) string {
	return "(bot, " + spread + ", " + strength + ")"
}
func (t textsEN) BotAverage(average float64) string {
	return "≈ " + strconv.Itoa(int(math.Round(average))) + " average"
}
func (t textsEN) BotHitRate(rate float64) string { return "≈ " + t.Percent(rate) + " hits" }
func (t textsEN) BotMPR(mpr float64) string      { return "≈ " + t.Decimal(mpr) + " MPR" }
func (textsEN) ErrNoBots() string {
	return "Bots only play in games with a winner that you set up yourselves, not in games open for strangers or in tournaments."
}
func (textsEN) ErrNoWinner() string {
	return "Free throw has no winner: it can't be played in legs or sets, with a bull-off, open for strangers or as a tournament."
}
func (textsEN) ErrBotBoard() string { return "A bot throws on no board." }
func (textsEN) BotThrows() string   { return "The bot throws" }
func (textsEN) ErrTooManyBots(max int) string {
	return "You can have at most " + strconv.Itoa(max) + " bots, and all of them are in games."
}
func (t textsEN) ErrBotSpread(min, max float64) string {
	return "A bot's spread must be between " + t.Decimal(min) + " and " + t.Decimal(max) + " mm."
}
func (textsEN) Invite() string          { return "Invite" }
func (textsEN) RemoveFromLobby() string { return "Remove" }
func (textsEN) Save() string            { return "Save" }
func (textsEN) Guests() string          { return "Guests" }
func (textsEN) NoGuests() string {
	return "No guests yet. You add them in the lobby of a game."
}
func (textsEN) ErrPlayerBusy(name string) string {
	return name + " is in another game or tournament already."
}
func (textsEN) HeatmapDarts(n int) string {
	return strconv.Itoa(n) + " darts seen by the camera"
}
func (textsEN) HeatmapNone() string    { return "Darts the camera sees will show up here." }
func (textsEN) Count180() string       { return "180s" }
func (textsEN) GamesWinsLegs() string  { return "Games / wins / legs" }
func (textsEN) SetsWonLabel() string   { return "Sets won" }
func (textsEN) TournamentsWon() string { return "Tournaments / won" }
func (textsEN) HighestFinish() string  { return "Highest finish" }
func (textsEN) BestLeg() string        { return "Best leg" }
func (textsEN) AvgLegTime() string     { return "Average leg time" }
func (textsEN) AvgGameTime() string    { return "Average game time" }
func (textsEN) NDarts(n int) string    { return strconv.Itoa(n) + " darts" }
func (textsEN) Games() string          { return "Games" }
func (textsEN) DartsHits() string      { return "Darts / hits" }
func (textsEN) DartsMarks() string     { return "Darts / marks" }
func (textsEN) MPR() string            { return "MPR" }
func (textsEN) Marks() string          { return "Marks" }
func (textsEN) NMarks(n int) string    { return strconv.Itoa(n) + " " + plural(n, "mark", "marks") }
func (textsEN) PointsGiven() string    { return "Points given" }

func (textsEN) InvitedToTournament() string {
	return "You're invited to this tournament."
}
func (textsEN) WinsTournament(name string) string { return "🏆 " + name + " wins the tournament!" }
func (textsEN) LeaveTournament() string           { return "Leave tournament" }
func (textsEN) LeaveTournamentConfirm() string {
	return "Really leave the tournament? The others play on without you, and the matches you haven't played go to your opponents."
}
func (textsEN) YouLeftTournament() string {
	return "You left this tournament. You can still look at it."
}
func (textsEN) Walkover() string      { return "walkover" }
func (textsEN) LeaveAndRetry() string { return "Leave it and create the new one" }
func (textsEN) Bracket() string       { return "Bracket" }
func (t textsEN) RoundName(rounds, round int) string {
	switch rounds - round {
	case 0:
		return "Final"
	case 1:
		return "Semi-finals"
	case 2:
		return "Quarter-finals"
	case 3:
		return "Round of 16"
	case 4:
		return "Round of 32"
	}
	return t.RoundN(round)
}
func (textsEN) Bye() string           { return "bye" }
func (textsEN) Open() string          { return "open" }
func (textsEN) StartGame() string     { return "Start game" }
func (textsEN) RunningToGame() string { return "running – to the game" }
func (textsEN) ToGame() string        { return "to the game" }
func (textsEN) Table() string         { return "Table" }
func (textsEN) Wins() string          { return "Wins" }
func (textsEN) Difference() string    { return "Diff." }
func (textsEN) TieBreakHint(unit string) string {
	return "With equal wins, the difference of " + unit + " won and lost decides, then more won, then the draw."
}
func (textsEN) Finish() string              { return "Finish" }
func (textsEN) TournamentStatsHint() string { return "Over the finished games of this tournament." }

func (textsEN) ErrLogin() string         { return "Wrong username or password." }
func (textsEN) ErrUsernameTaken() string { return "This username is already taken." }
func (textsEN) ErrRegisterInput() string {
	return "Please check the username (3 to 32 characters: letters, digits, . - _) and the password (at least 8 characters)."
}
func (textsEN) ErrEnterName() string { return "Please enter a name." }
func (textsEN) ErrGuestNameTaken() string {
	return "You already have a player with this name."
}
func (textsEN) ErrGameNotStarted() string {
	return "The game couldn't be started. Please check the settings."
}
func (textsEN) ErrTournamentPlayers(min, max int) string {
	return "A tournament needs " + strconv.Itoa(min) + " to " + strconv.Itoa(max) + " players: you, guests and invited friends."
}
func (textsEN) ErrUnknownUser(username string) string {
	return "There is no account with the username “" + username + "”."
}
func (textsEN) ErrNotFriend(username string) string {
	return "“" + username + "” isn't your friend, so you can't invite them."
}
func (textsEN) ErrInviteSelf() string {
	return "You can't invite yourself. Tick yourself among the players instead."
}
func (textsEN) ErrAlreadyFriends() string {
	return "You're already friends, or the request is pending."
}
func (textsEN) ErrFriendSelf() string        { return "You can't add yourself as a friend." }
func (textsEN) ErrMatchNotStartable() string { return "This game can't be started right now." }

func (textsEN) SegmentTraining() string { return "Segment training" }

func (textsEN) TrainingPresets() string     { return "Training presets" }
func (textsEN) TrainingDoublesOnly() string { return "Doubles only" }
func (textsEN) TrainingTriplesOnly() string { return "Triples only" }

func (textsEN) SegmentTrainingDescription() string {
	return "By default, everyone gets the same random target each round. Single counts either single field. Any field counts singles, doubles and triples of the chosen number. Customize the targets and how to win below."
}

func (textsEN) AnyField() string { return "Any field" }

func (textsEN) Inner() string { return "Inner" }

func (textsEN) Outer() string { return "Outer" }

func (textsEN) TargetFields() string { return "Target fields · choose at least one" }

func (textsEN) HitsToWin() string { return "Hits to win a leg" }

func (textsEN) CustomTraining() string { return "Customize training" }

func (textsEN) TrainingRange() string { return "Numbers from / to" }

func (textsEN) TrainingStart() string { return "Lowest number" }

func (textsEN) TrainingEnd() string { return "Highest number" }

func (textsEN) TrainingOrder() string { return "Target order" }

func (textsEN) TrainingRandom() string { return "Random" }

func (textsEN) TrainingUp() string { return "Ascending" }

func (textsEN) TrainingDown() string { return "Descending" }

func (textsEN) TrainingPersonal() string { return "Separate targets for each player" }

func (textsEN) TrainingShared() string { return "Shared target" }

func (textsEN) TrainingChange() string {
	return "Steps per target change (0 = each round)"
}

func (textsEN) TrainingAll() string { return "Win by hitting every target at least once" }

func (textsEN) TrainingWinCondition() string   { return "How to win a leg" }
func (textsEN) TrainingFinishSequence() string { return "Reach the end of the sequence" }
func (textsEN) TrainingSequenceRequirements() string {
	return "Reaching the end of the sequence requires ascending order, separate targets for each player, and one step per target change."
}
func (textsEN) TrainingBullFinish() string { return "The bull is last and cannot be skipped." }
func (textsEN) TrainingProgress() string   { return "Progress" }

func (textsEN) TrainingSkips() string {
	return "With skips enabled, a double or triple on the target moves 2 or 3 steps and scores one hit."
}

func (textsEN) TrainingSkipsUnavailable() string {
	return "Skips only apply when you play to a hit count with at least one step per change, or play to the end of the sequence."
}

func (textsEN) TrainingAfterSteps(n int) string {
	return fmt.Sprintf("After %d %s", n, plural(n, "step", "steps"))
}

func (textsEN) TrainingHint() string {
	return "For a fixed field, choose one field type and the same number twice. For bull only, select only Bull. When targets change after hits, each hit moves one step by default. With shared targets, everyone’s steps count towards the change. Only your own hits count towards your win."
}

func (textsEN) TrainingEachRound() string { return "Each round" }

func (textsEN) TrainingCleared() string { return "Targets hit" }

func (textsEN) TrainingSwitch() string { return "Target change" }

func (textsEN) ErrTrainingRange() string {
	return "Choose numbers from 1 to 20, with the smaller number first. For a single number, enter it twice."
}

func (textsEN) ErrTrainingTarget() string { return "Choose at least one target field or Bull." }

func (textsEN) TrainingGoalCount(n int) string { return strconv.Itoa(n) + " Targets to hit" }
func (textsEN) TrainingGoalScoring() string {
	return "At the round limit, whoever hit the most distinct targets wins. Repeat hits count towards accuracy and any hit-based target change. Each target adds to your score once."
}
func (textsEN) TrainingGoalLimit(n int) string {
	return fmt.Sprintf("With one target per round, the leg will be decided at the limit of %d rounds. Choose fewer targets or change targets after hits to make it possible to hit them all.", n)
}
