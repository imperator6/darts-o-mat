package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
)

// textsDE are the German texts. Whatever isn't defined here comes from textsEN.
type textsDE struct{ textsEN }

func (textsDE) Decimal(f float64) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1)
}
func (textsDE) Percent(ratio float64) string { return strconv.Itoa(int(math.Round(ratio*100))) + " %" }

func (textsDE) NavStats() string        { return "Statistik" }
func (textsDE) NavSettings() string     { return "Einstellungen" }
func (textsDE) SettingsAccount() string { return "Konto" }
func (textsDE) AccentColor() string     { return "Akzentfarbe" }
func (textsDE) AccentColorHint() string {
	return "Deine Farbe auf der Spielseite, z. B. als Rahmen der Karte, wenn du dran bist. Ohne Auswahl richtet sie sich nach deinem Namen."
}
func (textsDE) ColorAuto() string { return "Nach meinem Namen" }
func (textsDE) ColorName(color string) string {
	if name, ok := map[string]string{"green": "Grün", "red": "Rot", "sky": "Himmelblau", "violet": "Violett", "pink": "Pink", "orange": "Orange"}[color]; ok {
		return name
	}
	return color
}
func (textsDE) NavFriends() string   { return "Freunde" }
func (textsDE) Logout() string       { return "Abmelden" }
func (textsDE) Language() string     { return "Sprache" }
func (textsDE) SoundOn() string      { return "🔊 Ton an" }
func (textsDE) SoundOff() string     { return "🔇 Ton aus" }
func (textsDE) SoundBlocked() string { return "🔈 Für Ton klicken" }

func (textsDE) PresentationTitle() string { return "Töne & Animationen" }
func (textsDE) PresentationScope() string {
	return "Diese Einstellungen gelten nur in diesem Browser, nicht für dein Konto oder andere Geräte. Änderungen werden automatisch gespeichert. Vorschauen ändern kein Spiel."
}
func (textsDE) PresentationCaller() string     { return "Ansager" }
func (textsDE) PresentationEffects() string    { return "Toneffekte" }
func (textsDE) PresentationAnimations() string { return "Animationen" }
func (textsDE) PresentationEnabled() string    { return "Aktiviert" }
func (textsDE) PresentationBundle() string     { return "Stil oder Stimme" }
func (textsDE) PresentationVolume() string     { return "Lautstärke" }
func (textsDE) PresentationIntensity() string  { return "Stärke" }
func (textsDE) PresentationSubtle() string     { return "Dezent" }
func (textsDE) PresentationFull() string       { return "Voll" }
func (textsDE) PresentationClassic() string    { return "Klassisch" }
func (textsDE) PresentationQuiet() string      { return "Leise" }
func (textsDE) PresentationMinimal() string    { return "Schlicht" }
func (textsDE) PresentationDarts() string      { return "Einzelne Würfe" }
func (textsDE) PresentationTotals() string     { return "Aufnahmesummen und Überwerfen" }
func (textsDE) PresentationCheckout() string   { return "Restpunkte und nächstes Ziel" }
func (textsDE) PresentationWins() string       { return "Leg-, Set- und Matchsiege" }
func (textsDE) PresentationPreview() string    { return "Vorschau" }
func (textsDE) PresentationNoCaller() string {
	return "Es sind keine Ansageraufnahmen installiert. Siehe „Ansagerstimmen installieren“ unten oder frage die Person, die diesen darts-o-mat betreibt. Toneffekte und Animationen funktionieren trotzdem."
}
func (textsDE) CallerInstallTitle() string { return "Ansagerstimmen installieren" }
func (textsDE) CallerInstallIntro() string {
	return "Das übernimmt die Person, die Dateien auf den Computer kopieren kann, auf dem dieser darts-o-mat läuft. Ein Administratorkonto auf der Webseite ist nicht nötig. Spielst du auf dem darts-o-mat von jemand anderem, bitte diese Person darum."
}
func (textsDE) CallerInstallSetup() string {
	return "Einmalig: Auf diesem Computer einen Ordner für Ansager wählen und darts-o-mat beim Start mitteilen, wo er liegt. Dafür gibt es zwei Wege, die dasselbe bewirken; einen davon nutzen (sind beide gesetzt, gilt die Option):"
}
func (textsDE) CallerInstallFlag() string {
	return "Die Option -caller-dir wird an den Befehl angehängt, der darts-o-mat startet:"
}
func (textsDE) CallerInstallEnv() string {
	return "Die Umgebungsvariable DARTS_O_MAT_CALLER_DIR ist eine Einstellung des Computers, Dienstes oder Containers, in dem darts-o-mat gestartet wird; darts-o-mat liest sie beim Start. Das passt zu Diensten und Containern, bei denen man den Befehl nicht selbst eintippt:"
}
func (textsDE) CallerInstallDocker() string {
	return "Mit Docker den Ordner in den Container einbinden und die Variable auf seinen Pfad im Container setzen (zum üblichen docker-run-Befehl hinzufügen):"
}
func (textsDE) CallerInstallDownload() string {
	return "Eine dieser unterstützten ZIP-Dateien herunterladen:"
}
func (textsDE) CallerInstallCopy() string {
	return "Die ZIP-Datei ohne Entpacken direkt in diesen Ansagerordner auf dem Computer kopieren, auf dem darts-o-mat läuft — nicht auf das Gerät, auf dem du spielst. Diese Seite kann keine Dateien hochladen."
}
func (textsDE) CallerInstallRestart() string {
	return "darts-o-mat neu starten, damit die Aufnahmen vorbereitet werden. Dann hierher zurückkehren, Ansager aktivieren, die Stimme wählen und Vorschau drücken. Vorhandene Stimmen und die ursprüngliche ZIP-Datei bleiben erhalten."
}
func (textsDE) CallerInstallTerms() string {
	return "Die Aufnahmen stammen aus der Darts-Caller-Community und werden nicht mit darts-o-mat mitgeliefert. Die Bedingungen der Quelle gelten weiterhin. Erst beim Öffnen eines Downloadlinks wird der Dateianbieter kontaktiert. Fehlende Ansagen bleiben stumm."
}
func (textsDE) CallerInstallProject() string { return "Darts-Caller auf GitHub (gepflegtes Projekt)" }
func (textsDE) CallerInstallCatalogue() string {
	return "Älterer Darts-Caller-Stimmenkatalog"
}
func (textsDE) CallerInstallSupported() string {
	return "Hier werden nur die drei oben verlinkten ZIP-Dateien unterstützt. Andere Stimmen oder geänderte Archive aus dem größeren Katalog können nicht automatisch vorbereitet werden."
}
func (textsDE) PresentationNoJavaScript() string {
	return "JavaScript wird benötigt, um Browsereinstellungen zu speichern und Vorschauen abzuspielen."
}
func (textsDE) PresentationSessionOnly() string {
	return "Diese Änderungen gelten auf dieser Seite, können in diesem Browser aber nicht gespeichert werden."
}
func (textsDE) PresentationSource() string { return "Quelle und Mitwirkende" }
func (textsDE) PresentationLanguage(language string) string {
	switch language {
	case "en":
		return "Englisch"
	case "de":
		return "Deutsch"
	default:
		return "Andere Sprache"
	}
}

func (textsDE) WithBull() string        { return " mit Bull" }
func (textsDE) MultiplierSkips() string { return ", Doppel/Triple springen" }
func (textsDE) FirstToSets(sets, legs int) string {
	return "First to " + strconv.Itoa(sets) + " Sets à " + strconv.Itoa(legs) + " " + plural(legs, "Leg", "Legs")
}

func (textsDE) ToTournament() string  { return "Zum Turnier" }
func (textsDE) Rematch() string       { return "Revanche" }
func (textsDE) ToRematch() string     { return "Zur Revanche" }
func (textsDE) BullOff() string       { return "Ausbullen" }
func (textsDE) RoundN(n int) string   { return "Runde " + strconv.Itoa(n) }
func (textsDE) InvitedToGame() string { return "Du bist zu diesem Spiel eingeladen." }
func (textsDE) Accept() string        { return "Zusagen" }
func (textsDE) Decline() string       { return "Absagen" }
func (textsDE) GuestMark() string     { return "(Gast)" }
func (textsDE) Accepted() string      { return "zugesagt" }
func (textsDE) Invited() string       { return "eingeladen" }
func (textsDE) Uninvite() string      { return "Ausladen" }
func (textsDE) AbortGame() string     { return "Spiel abbrechen" }
func (textsDE) EndGame() string       { return "Beenden" }
func (textsDE) EndGameConfirm() string {
	return "Freies Werfen beenden? Deine Darts bleiben in deiner Heatmap."
}
func (textsDE) GameEnded() string   { return "Freies Werfen beendet" }
func (textsDE) StatusEnded() string { return "beendet" }
func (textsDE) BoardInUse() string  { return "belegt, das andere Spiel verliert es" }
func (textsDE) LandingLead() string {
	return "Ein freier Open-Source-Darts-Zähler, den du selbst betreibst. Gib deine Würfe ein oder lass Kameras sie erkennen – die Punkte zählt das Programm."
}

func (textsDE) LandingFeatureTitle(i int) string {
	return [...]string{"Selbst gehostet", "Frei & Open Source", "Automatisch zählen", "Zusammen spielen"}[i%4]
}

func (textsDE) LandingFeatureText(i int) string {
	return [...]string{
		"Ein Programm oder ein Container, mit SQLite fürs Wohnzimmer oder PostgreSQL für mehr. Deine Spiele und Daten bleiben bei dir.",
		"Unter der AGPL-3.0 lizenziert. Kein Abo, kein Konto bei einem fremden Dienst.",
		"darts-o-cam erkennt die Darts mit günstigen Kameras am Board und trägt sie ins laufende Spiel ein.",
		"X01, Around the Clock, Cricket und Segmenttraining, Legs und Sets, K.-o.- und Jeder-gegen-jeden-Turniere, Freunde, Gäste, Bots zum Üben und Statistiken.",
	}[i%4]
}

func (textsDE) ProjectPageURL() string { return buildinfo.PageURL + "de/" }
func (textsDE) ProjectPageHint() string {
	return "Auf der Projektseite gibt es darts-o-cam für den Rechner mit den Kameras, den Server und die Anleitungen."
}
func (textsDE) About() string { return "Über darts-o-mat" }

func (textsDE) Imprint() string { return "Impressum" }
func (textsDE) Privacy() string { return "Datenschutz" }
func (textsDE) PageHint() string {
	return "Klartext, Zeilenumbrüche bleiben erhalten. Die Fußzeile jeder Seite verlinkt sie, auch für Besucher ohne Anmeldung; ohne Text sagt die Seite, dass es noch keinen gibt."
}
func (textsDE) NoImprint() string { return "Dieser Server hat noch kein Impressum." }
func (textsDE) NoPrivacy() string { return "Dieser Server hat noch keine Datenschutzerklärung." }
func (textsDE) SavePage() string  { return "Speichern" }
func (textsDE) ShowPage() string  { return "Seite ansehen" }
func (textsDE) Saved() string     { return "Gespeichert." }
func (textsDE) ErrPageTooLong(max int) string {
	return "Der Text ist zu lang, höchstens " + strconv.Itoa(max) + " Zeichen."
}
func (textsDE) AdminTitle() string { return "Administration" }
func (textsDE) AdminHint() string {
	return "Einstellungen dieses Servers für alle, die ihn nutzen. Der zuerst registrierte Account ist Admin; Admins können andere Accounts zu Admins machen."
}
func (textsDE) AdminLinkHint() string {
	return "Du bist Admin dieses Servers: Du öffnest und schließt die Registrierung, schreibst Impressum und Datenschutzerklärung und bestimmst die anderen Admins."
}
func (textsDE) OpenAdmin() string         { return "Administration öffnen" }
func (textsDE) RegistrationTitle() string { return "Registrierung" }
func (textsDE) RegistrationIsOpen() string {
	return "Die Registrierung ist offen: Jeder, der diesen Server erreicht, kann einen Account anlegen."
}
func (textsDE) RegistrationIsClosed() string {
	return "Die Registrierung ist geschlossen: Niemand kann einen neuen Account anlegen."
}
func (textsDE) SiteStatsTitle() string { return "Statistik" }
func (textsDE) SiteStatsHint(days int) string {
	return "Gezählt aus dem, was dieser Server speichert. Spiele zählen, sobald sie beendet sind. Darts zählen in den Spielen, die in den letzten " + strconv.Itoa(days) + " Tagen begonnen haben, auch in laufenden und abgebrochenen."
}
func (textsDE) ActiveAccounts(days int) string {
	return "Aktive Accounts in den letzten " + strconv.Itoa(days) + " Tagen"
}
func (textsDE) NewAccounts(days int) string {
	return "Neue Accounts in den letzten " + strconv.Itoa(days) + " Tagen"
}
func (textsDE) DisabledAccounts() string { return "Deaktivierte Accounts" }
func (textsDE) CameraBoards() string     { return "Boards mit Kamera" }
func (textsDE) UsedBoards(days int) string {
	return "Boards mit Spielen in den letzten " + strconv.Itoa(days) + " Tagen"
}
func (textsDE) RunningGames() string { return "Laufende Spiele" }
func (textsDE) CompletedGames(days int) string {
	return "Beendete Spiele in den letzten " + strconv.Itoa(days) + " Tagen"
}
func (textsDE) AbortedGames() string                { return "Abgebrochene Spiele" }
func (textsDE) CompletedOfMode(mode string) string  { return "Beendete Spiele: " + mode }
func (textsDE) RunningCompletedTournaments() string { return "Turniere laufend / beendet" }
func (textsDE) CameraDarts() string                 { return "Davon von der Kamera erkannt" }
func (textsDE) RecentDarts(days int) string {
	return "Darts, " + strconv.Itoa(days) + " Tage"
}
func (textsDE) AccountsTitle() string { return "Accounts" }
func (textsDE) AccountsHint(limit int) string {
	return "Die " + strconv.Itoa(limit) + " neuesten Accounts; die Suche findet die anderen nach Benutzername oder E-Mail. Ein deaktivierter Account kann sich nicht mehr einloggen, seine Spiele und Boards bleiben. Admins lassen sich hier weder deaktivieren noch löschen: Entzieh ihnen zuerst die Rolle."
}
func (textsDE) SearchAccounts() string { return "Benutzername oder E-Mail" }
func (textsDE) Search() string         { return "Suchen" }
func (textsDE) MoreAccounts(limit int) string {
	return "Nur die ersten " + strconv.Itoa(limit) + " werden gezeigt; such genauer, um die anderen zu finden."
}
func (textsDE) NoAccounts() string            { return "Kein Account gefunden." }
func (textsDE) Registered(date string) string { return "registriert am " + date }
func (textsDE) LastSeen(date string) string   { return "zuletzt aktiv am " + date }
func (textsDE) NeverSeen() string             { return "noch nie aktiv" }
func (textsDE) DisabledBadge() string         { return "Deaktiviert" }
func (textsDE) DisableAccount() string        { return "Deaktivieren" }
func (textsDE) EnableAccount() string         { return "Aktivieren" }
func (textsDE) DeleteOtherAccountConfirm(username string) string {
	return "Den Account „" + username + "“ löschen? Er verlässt seine laufenden Spiele; in den Spielen, die bleiben, steht sein Spieler als „Gelöschter Spieler“. Das lässt sich nicht rückgängig machen."
}
func (textsDE) ErrAdminAccount() string {
	return "Admins lassen sich hier weder deaktivieren noch löschen. Entzieh zuerst die Admin-Rolle."
}
func (textsDE) ErrAccountDisabled() string {
	return "Dieser Account ist deaktiviert. Wende dich an den Admin dieses Servers."
}
func (textsDE) Date(t time.Time) string { return t.Local().Format("02.01.2006") }
func (textsDE) CaptchaOn() string {
	return "Beim Registrieren wird geprüft, dass ein Mensch es tut (Cloudflare Turnstile)."
}
func (textsDE) CaptchaTurnedOff() string {
	return "Cloudflare Turnstile ist eingerichtet, aber ausgeschaltet: beim Registrieren wird nicht geprüft, dass ein Mensch es tut."
}
func (textsDE) CaptchaOff() string {
	return "Beim Registrieren wird nicht geprüft, dass ein Mensch es tut; die Startoptionen des Servers können Cloudflare Turnstile einschalten."
}
func (textsDE) TurnCaptchaOn() string {
	return "Prüfung einschalten"
}
func (textsDE) TurnCaptchaOff() string {
	return "Prüfung ausschalten"
}
func (textsDE) OpenRegistration() string {
	return "Registrierung öffnen"
}
func (textsDE) CloseRegistration() string {
	return "Registrierung schließen"
}
func (textsDE) AdminsTitle() string { return "Admins" }
func (textsDE) AdminsHint() string {
	return "Jeder Admin kann alles auf dieser Seite ändern, andere Accounts zu Admins machen und ihnen die Rolle wieder entziehen, auch anderen Admins. Der letzte Admin kann sie nicht abgeben."
}
func (textsDE) MakeAdmin() string   { return "Zum Admin machen" }
func (textsDE) RemoveAdmin() string { return "Admin-Rolle entziehen" }
func (textsDE) RemoveAdminConfirm(username string) string {
	return "„" + username + "“ die Admin-Rolle entziehen?"
}

func (textsDE) OpenGames() string   { return "Offene Spiele" }
func (textsDE) NoOpenGames() string { return "Zurzeit sucht kein Spiel Mitspieler." }
func (textsDE) PlayersOfSeats(players, seats int) string {
	return strconv.Itoa(players) + " von " + strconv.Itoa(seats) + " Spielern"
}
func (textsDE) FormAverage(average string) string { return "Ø " + average }
func (textsDE) FormHitRate(rate string) string    { return rate + " Treffer" }
func (textsDE) NewPlayer() string                 { return "neu" }
func (textsDE) JoinLobby() string                 { return "Beitreten" }
func (textsDE) LobbiesHint() string {
	return "Spiele und Turniere, die Mitspieler suchen. Grenze die Liste auf das passende ein und tritt bei: Es startet, sobald alle Plätze besetzt sind."
}
func (textsDE) LobbiesShown(shown, total int) string {
	return strconv.Itoa(shown) + " von " + strconv.Itoa(total) + " offenen Spielen"
}
func (textsDE) NoMatchingGames() string     { return "Kein offenes Spiel passt zu diesen Filtern." }
func (textsDE) WaitingMinutes(n int) string { return "wartet seit " + strconv.Itoa(n) + " Min." }
func (textsDE) WaitingHours(n int) string   { return "wartet seit " + strconv.Itoa(n) + " Std." }
func (textsDE) WaitingDays(n int) string    { return "wartet seit " + strconv.Itoa(n) + " Tagen" }
func (textsDE) GameMode() string            { return "Spielmodus" }
func (textsDE) FilterAny() string           { return "Egal" }
func (textsDE) FilterYes() string           { return "Ja" }
func (textsDE) FilterNo() string            { return "Nein" }
func (textsDE) FilterReset() string         { return "Filter zurücksetzen" }
func (textsDE) Strangers() string           { return "Fremde" }
func (textsDE) AllowStrangers() string      { return "Fremde mitspielen lassen" }
func (textsDE) StrangerSeats() string       { return "Spieler insgesamt" }
func (textsDE) StrangersHint() string {
	return "Das Spiel steht in der Liste der offenen Spiele, solange einer seiner Spieler online ist, und startet, sobald alle Plätze besetzt sind. Es braucht eine Zeit pro Zug. Ein Turnier braucht mindestens 3 Spieler."
}
func (textsDE) WaitingForSeats(n int) string {
	if n == 1 {
		return "Es fehlt noch 1 Spieler."
	}
	return "Es fehlen noch " + strconv.Itoa(n) + " Spieler."
}
func (textsDE) ErrNoSeat() string { return "Es ist kein Platz mehr frei." }
func (textsDE) ErrOpenWithoutTurnLimit() string {
	return "Ein Spiel für Fremde braucht eine Zeit pro Zug, damit niemand, der weggegangen ist, es aufhält."
}
func (textsDE) DeletedPlayer() string { return "Gelöschter Spieler" }
func (textsDE) DeleteGuest() string   { return "Löschen" }
func (textsDE) DeleteGuestConfirm(name string) string {
	return "Den Gast " + name + " löschen? Seine Spiele bleiben erhalten, er wird dort als gelöschter Spieler angezeigt."
}
func (textsDE) ErrGuestBusy() string {
	return "Dieser Gast nimmt an einem laufenden Spiel oder Turnier teil. Beende oder brich es zuerst ab."
}
func (textsDE) DeleteAccountTitle() string { return "Account löschen" }
func (textsDE) DeleteAccountHint() string {
	return "Löscht deinen Login, deine Freundschaften, deine Boards und deine Gäste. Deine eigenen laufenden Spiele und Turniere werden abgebrochen, bei denen anderer trittst du aus. Beendete Spiele bleiben für die anderen erhalten, du erscheinst dort als gelöschter Spieler. Das lässt sich nicht rückgängig machen."
}
func (textsDE) DeleteAccountButton() string { return "Meinen Account löschen" }
func (textsDE) DeleteAccountConfirm() string {
	return "Deinen Account wirklich löschen? Das lässt sich nicht rückgängig machen."
}
func (textsDE) ErrWrongPassword() string    { return "Das Passwort ist falsch." }
func (textsDE) ChangePasswordTitle() string { return "Passwort" }
func (textsDE) ChangePasswordHint() string {
	return "Gib dein aktuelles Passwort und ein neues mit mindestens 8 Zeichen ein. Hier bleibst du angemeldet, überall sonst wirst du abgemeldet."
}
func (textsDE) CurrentPassword() string      { return "Aktuelles Passwort" }
func (textsDE) NewPassword() string          { return "Neues Passwort" }
func (textsDE) ChangePasswordButton() string { return "Passwort ändern" }
func (textsDE) PasswordChanged() string      { return "Dein Passwort wurde geändert." }
func (textsDE) ErrInvalidPassword() string {
	return "Das Passwort muss 8 bis 72 Zeichen lang sein."
}
func (textsDE) ErrTooManyGuests(max int) string {
	return "Du kannst höchstens " + strconv.Itoa(max) + " Gäste haben. Lösche Gäste, die du nicht mehr brauchst, unter „Einstellungen“."
}
func (textsDE) ErrTooManyFriends(max int) string {
	return "Du kannst höchstens " + strconv.Itoa(max) + " Freunde haben, gesendete Anfragen mitgezählt. Entferne erst einen Freund oder ziehe eine Anfrage zurück."
}
func (textsDE) ErrLastAdmin() string {
	return "Du bist der einzige Admin dieses Servers und kannst deinen Account oder die Admin-Rolle deshalb nicht abgeben: Der Server stünde sonst ohne Admin da. Mach zuerst unter „Administration“ einen anderen Account zum Admin."
}
func (textsDE) LeaveGame() string { return "Spiel verlassen" }
func (textsDE) LeaveGameConfirm() string {
	return "Das Spiel wirklich verlassen? Die anderen spielen ohne dich weiter."
}
func (textsDE) PlayerLeft() string { return "ausgetreten" }
func (textsDE) YouLeft() string {
	return "Du hast dieses Spiel verlassen. Du kannst es dir weiter ansehen."
}
func (textsDE) CamerasMissing(board string, watching, cameras int) string {
	if watching == 0 {
		return "Die Kameras am Board „" + board + "“ erkennen keine Darts: Trag sie von Hand ein oder sieh in darts-o-cam nach."
	}
	return "Nur " + strconv.Itoa(watching) + " von " + strconv.Itoa(cameras) + " Kameras am Board „" + board + "“ erkennen Darts: Sieh in darts-o-cam nach."
}
func (textsDE) SmallFrames(board, camera string, width, height int) string {
	return "Die Kamera „" + camera + "“ am Board „" + board + "“ liefert nur " + strconv.Itoa(width) + "×" + strconv.Itoa(height) + " Pixel und erkennt Darts deshalb schlecht. Oft ist ihre USB-Verbindung zu langsam: Steck sie an einen anderen USB-Anschluss oder nimm ein anderes Kabel und verbinde dann die Kameras in darts-o-cam neu."
}
func (textsDE) GridMismatch(board, camera string) string {
	return "Die Kalibrierung der Kamera „" + camera + "“ am Board „" + board + "“ passt nicht mehr zum Board, vielleicht wurde die Kamera verschoben: Kalibriere sie in darts-o-cam neu."
}
func (textsDE) BoardWarning(board string) string {
	return "darts-o-cam meldet ein Problem am Board „" + board + "“: Sieh in darts-o-cam nach."
}
func (textsDE) ErrCantLeave() string {
	return "Du kannst dieses Spiel nicht verlassen."
}
func (textsDE) EnterDart() string     { return "Dart eintragen" }
func (textsDE) HideKeypad() string    { return "Keypad ausblenden" }
func (textsDE) ShowKeypad() string    { return "Keypad zeigen" }
func (textsDE) ShowDartboard() string { return "Dartscheibe zeigen" }
func (textsDE) PlayOnBoard() string   { return "Auf diesem Board spielen" }
func (textsDE) RemoveBoard() string   { return "Kein Board: Darts von Hand eingeben" }
func (textsDE) RemoveBoardConfirm() string {
	return "Deine Spieler vom Board nehmen? Ab jetzt gibst du ihre Darts von Hand ein, zum Beispiel weil das Board kaputt ist."
}
func (textsDE) BoardInUseConfirm() string {
	return "Auf diesem Board läuft ein anderes Spiel. Das Board in dieses Spiel holen? Das andere Spiel läuft dann ohne Board weiter."
}
func (textsDE) AbortGameConfirm() string {
	return "Spiel wirklich abbrechen? Es zählt dann nicht in die Statistik."
}

func (textsDE) WinsGame(name string) string  { return "🏆 " + name + " gewinnt!" }
func (textsDE) Duration(clock string) string { return "Dauer " + clock }
func (textsDE) NewGame() string              { return "Neues Spiel" }
func (textsDE) GameAborted() string          { return "Spiel abgebrochen" }
func (textsDE) CheckoutSuggestion() string   { return "Vorschlag zum Auschecken" }
func (textsDE) PullDarts() string            { return "Pfeile ziehen" }
func (textsDE) ThenSet(n int) string         { return "Danach beginnt Set " + strconv.Itoa(n) + "." }
func (textsDE) ThenLeg(n int) string         { return "Danach beginnt Leg " + strconv.Itoa(n) + "." }
func (textsDE) ThenPlayer(name string) string {
	return "Danach ist " + name + " dran."
}
func (textsDE) CameraSeesTakeout() string { return "Die Kamera erkennt das Herausziehen von selbst." }
func (textsDE) DartsPulled() string       { return "Pfeile gezogen" }
func (textsDE) UndoLastDart() string      { return "↶ Letzten Dart zurücknehmen" }
func (textsDE) Starts(name string) string { return name + " beginnt!" }
func (textsDE) SetTo(name string) string  { return "Set an " + name + "!" }
func (textsDE) LegTo(name string) string  { return "Leg an " + name + "!" }
func (textsDE) Busted() string            { return "überworfen" }
func (textsDE) Win() string               { return "Sieg" }
func (textsDE) ToThrow() string           { return "am Zug" }
func (textsDE) Next() string              { return "als Nächstes" }
func (textsDE) SetsWon(n int) string {
	return strconv.Itoa(n) + " " + plural(n, "Set", "Sets") + " gewonnen"
}
func (textsDE) LegsWon(n int) string {
	return strconv.Itoa(n) + " " + plural(n, "Leg", "Legs") + " gewonnen"
}
func (textsDE) Remaining() string   { return "Rest" }
func (textsDE) Average3() string    { return "Ø 3 Darts" }
func (textsDE) AverageHint() string { return "Punkte pro 3 Darts" }
func (textsDE) Target() string      { return "Ziel" }
func (textsDE) HitRate() string     { return "Trefferquote" }

func (textsDE) Multiplier() string  { return "Multiplikator" }
func (textsDE) Double() string      { return "Doppel" }
func (textsDE) Dartboard() string   { return "Dartscheibe" }
func (textsDE) Miss() string        { return "Daneben" }
func (textsDE) Hit() string         { return "Treffer" }
func (textsDE) OtherNumber() string { return "Andere Zahl eintragen" }
func (textsDE) Correct() string     { return "Korrigieren" }
func (textsDE) CorrectDart() string { return "Dart korrigieren:" }
func (textsDE) DartBy(dart, name string) string {
	return dart + " von " + name
}
func (textsDE) CorrectHint() string {
	return "Wähle, was stattdessen getroffen wurde; Punkte, Rest und Statistik rechnen sich neu."
}
func (textsDE) Cancel() string { return "Abbrechen" }
func (textsDE) BullOffRule(name string) string {
	return name + " wirft auf das Bull. Wer am nächsten dran ist, beginnt; bei Gleichstand werfen die Gleichen nochmal."
}
func (textsDE) BullOffAgain() string { return "Stechen" }
func (textsDE) BullOffTie() string   { return "Gleichstand! Wer war näher dran? Sonst werft nochmal." }
func (textsDE) WasCloser(name string) string {
	return name + " war näher"
}

func (textsDE) History() string    { return "Verlauf" }
func (textsDE) Statistics() string { return "Statistik" }
func (textsDE) Player() string     { return "Spieler" }
func (textsDE) Round() string      { return "Runde" }
func (textsDE) Points() string     { return "Punkte" }
func (textsDE) Highest() string    { return "Höchste" }
func (textsDE) Hits() string       { return "Treffer" }
func (textsDE) Finished() string   { return "✓ fertig" }

func (textsDE) ErrInput() string       { return "Ungültige Eingabe." }
func (textsDE) ErrTripleBull() string  { return "Es gibt kein Triple-Bull." }
func (textsDE) ErrNoSuchField() string { return "Diesen Treffer gibt es nicht." }
func (textsDE) ErrChangesThrowers() string {
	return "Diese Korrektur würde ändern, wer die folgenden Darts geworfen hat (z. B. Überworfen mitten in der Aufnahme). Nimm stattdessen die späteren Darts zurück und trage sie neu ein."
}
func (textsDE) ErrEndsEarlier() string {
	return "Mit dieser Korrektur wäre das Spiel schon vor späteren Darts vorbei. Nimm stattdessen die späteren Darts zurück."
}
func (textsDE) ErrNoBullOffTie() string { return "Gerade ist beim Ausbullen niemand gleichauf." }
func (textsDE) ErrNoInvitation() string { return "Diese Einladung gibt es nicht mehr." }
func (textsDE) ErrCompleted() string {
	return "Das Ergebnis steht fest, das Spiel kann nicht mehr geändert werden."
}
func (textsDE) Offline() string {
	return "Keine Verbindung zum Server – gleich noch einmal versuchen."
}
func (textsDE) ErrNotOver() string               { return "Das Spiel ist noch nicht vorbei." }
func (textsDE) NewVersion(version string) string { return "Version " + version + " verfügbar" }
func (textsDE) ErrGameOver() string              { return "Das Spiel ist schon vorbei." }
func (textsDE) ErrPullDartsFirst() string {
	return "Erst die Pfeile ziehen, dann ist der Nächste dran."
}
func (textsDE) ErrNotReady() string      { return "Es haben noch nicht alle Eingeladenen zugesagt." }
func (textsDE) ErrAborted() string       { return "Das Spiel wurde abgebrochen." }
func (textsDE) ErrNothingToUndo() string { return "Es gibt keinen Dart zum Zurücknehmen." }
func (textsDE) ErrForbidden() string     { return "Das darfst du in diesem Spiel nicht." }

func (textsDE) HomeTitle() string { return "Start" }
func (textsDE) FriendRequests(n int) string {
	if n == 1 {
		return "Du hast eine neue Freundschaftsanfrage."
	}
	return "Du hast " + strconv.Itoa(n) + " neue Freundschaftsanfragen."
}
func (textsDE) Show() string                    { return "Ansehen" }
func (textsDE) Tournaments() string             { return "Turniere" }
func (textsDE) Invitations() string             { return "Einladungen" }
func (textsDE) TournamentInvitations() string   { return "Turnier-Einladungen" }
func (textsDE) WithPlayers(names string) string { return "mit " + names }
func (textsDE) PlayerCount(n int) string        { return strconv.Itoa(n) + " Spieler" }
func (textsDE) GuestsHint() string              { return "Für Mitspieler ohne eigenen Account. Nur du siehst sie." }
func (textsDE) GuestName() string               { return "Name des Gastspielers" }
func (textsDE) Add() string                     { return "Hinzufügen" }
func (textsDE) RecentGames() string             { return "Letzte Spiele" }
func (textsDE) StatusAborted() string           { return "abgebrochen" }
func (textsDE) StatusWaiting() string           { return "wartet" }
func (textsDE) StatusOver() string              { return "beendet" }
func (textsDE) StatusRunning() string           { return "läuft" }
func (textsDE) GameFormat() string              { return "Spielform" }
func (textsDE) SingleGame() string              { return "Einzelspiel" }
func (textsDE) Knockout() string                { return "K.-o.-Turnier" }
func (textsDE) RoundRobin() string              { return "Jeder gegen jeden" }
func (textsDE) TournamentHint(min, max int) string {
	return "Ein Turnier braucht " + strconv.Itoa(min) + " bis " + strconv.Itoa(max) + " Spieler; die Reihenfolge wird ausgelost, jedes Spiel hat die Einstellungen hier."
}
func (textsDE) LegsToWin() string   { return "Legs zum Sieg" }
func (textsDE) SetsToWin() string   { return "Sets zum Sieg" }
func (textsDE) MoreOptions() string { return "Weitere Optionen" }
func (textsDE) LegsHint() string {
	return "Wer auscheckt, gewinnt das Leg sofort; jedes Leg beginnt der Nächste. Mit Sets gilt das pro Set."
}
func (textsDE) NoSets() string { return "Ohne Sets" }
func (textsDE) SetsHint() string {
	return "Wer die Legs eines Sets zuerst gewinnt, gewinnt das Set; jedes Set beginnt der Nächste."
}
func (textsDE) WhoStarts() string { return "Wer beginnt" }
func (textsDE) BullOffOptionHint() string {
	return "– wer am nächsten am Bull ist; mit Kamera auf den Millimeter"
}
func (textsDE) TurnLimit() string   { return "Zeit pro Zug" }
func (textsDE) NoTurnLimit() string { return "Unbegrenzt" }
func (textsDE) QuickMatch() string  { return "Schnelles Spiel" }
func (textsDE) QuickMatchHint() string {
	return "Spielt gegen jemanden, der ungefähr so stark ist wie du: Du trittst einem wartenden Spiel bei oder wartest selbst auf einen Gegner. Je länger die Suche dauert, desto größer darf der Unterschied sein. X01 501 mit Double-Out, Around the Clock mit Bull zum Schluss, Segmenttraining (Innen, Außen, Double, Triple, 20 Treffer) oder Standard-Cricket, ein Leg, eine Minute pro Zug."
}
func (textsDE) FindOpponent() string { return "Gegner suchen" }
func (textsDE) QuickMatchWaiting() string {
	return "Suche einen Gegner, der ungefähr so stark ist wie du. Je länger du wartest, desto größer darf der Unterschied sein; lass die Seite offen, das Spiel startet von selbst."
}
func (textsDE) Strength() string    { return "Spielstärke" }
func (textsDE) AboutMine() string   { return "Ungefähr wie meine" }
func (textsDE) FilterBull() string  { return "Bull am Ende" }
func (textsDE) FilterSkips() string { return "Doppel/Triple springen" }
func (textsDE) TurnTime(seconds int) string {
	switch {
	case seconds == 60:
		return "1 Minute"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + " Minuten"
	}
	return strconv.Itoa(seconds) + " Sekunden"
}
func (textsDE) TurnLimitHint(skips int) string {
	return "Wer länger braucht, setzt aus; nach " + strconv.Itoa(skips) + " ausgesetzten Zügen in Folge ist man raus."
}
func (textsDE) RoundLimit() string {
	return "Höchstens Runden pro Leg"
}
func (textsDE) RoundLimitHint() string {
	return "Nach der letzten Runde gewinnt, wer vorne liegt: bei X01 der niedrigste Rest, bei Around the Clock das weiteste Ziel, beim Segmenttraining die meisten Treffer, bei Cricket die meisten Punkte (bei Cut-Throat die wenigsten), dann die meisten Treffer. Liegen die Besten gleichauf, gewinnt, wer in der Runde später geworfen hat. Freies Werfen endet dort."
}
func (textsDE) MaxRounds(n int) string {
	return "Höchstens " + strconv.Itoa(n) + " Runden"
}
func (textsDE) RoundOf(n, limit int) string {
	return "Runde " + strconv.Itoa(n) + "/" + strconv.Itoa(limit)
}
func (textsDE) TurnTimeLeft() string    { return "Verbleibende Zeit für den Zug" }
func (textsDE) Players() string         { return "Mitspieler" }
func (textsDE) InviteFriends() string   { return "Freunde einladen" }
func (textsDE) NoFriendsBefore() string { return "Füge unter " }
func (textsDE) NoFriendsAfter() string  { return " andere Accounts hinzu, um sie einzuladen." }
func (textsDE) ManageFriends() string   { return "Verwalten" }
func (textsDE) NoBoard() string         { return "ohne" }
func (textsDE) X01Description() string  { return "Von 301, 501 oder 701 auf genau 0 runterspielen." }
func (textsDE) CricketDescription() string {
	return "Schließe die 15 bis 20 (oder 10 bis 20) und das Bull mit je drei Marks und punkte dann auf alles, was deine Gegner noch nicht geschlossen haben."
}
func (textsDE) FreeThrow() string { return "Freies Werfen" }
func (textsDE) FreeThrowDescription() string {
	return "Wirf, wohin du willst: keine Punkte, kein Sieger. Deine Darts landen in deiner Heatmap."
}
func (textsDE) CricketVariant() string { return "Variante" }
func (textsDE) CricketVariantHint() string {
	return "Standard: Du punktest auf Zahlen, die deine Gegner noch nicht geschlossen haben, und gewinnst mit allen geschlossenen Zahlen, wenn niemand mehr Punkte hat. Cut-Throat: Die Punkte gehen stattdessen an deine Gegner, und du gewinnst, wenn niemand weniger hat."
}
func (textsDE) CricketNumbers() string { return "Zahlen" }
func (textsDE) CricketNumbersHint() string {
	return "10–20 nimmt die Zahlen 10 bis 14 dazu, auch bekannt als Tactics."
}
func (textsDE) StartScore() string           { return "Startpunkte" }
func (textsDE) CheckOutWith() string         { return "Auschecken mit" }
func (textsDE) AnyDart() string              { return "beliebigem Dart" }
func (textsDE) DoubleOrTriple() string       { return "Doppel oder Triple" }
func (textsDE) StartMode(mode string) string { return mode + " starten" }
func (textsDE) Rules() string                { return "Regeln" }
func (textsDE) ChooseMode() string           { return "Wähle zuerst einen Spielmodus." }

func (textsDE) BoardsHint() string {
	return "Deine Dartboards, z. B. eins im Keller und eins im Vereinsheim. Beim Spielstart wählst du, auf welchem Board gespielt wird; dessen Kameras tragen die Würfe dann automatisch ein."
}
func (textsDE) CameraTokenFor(board string) string { return "Kamera-Token für „" + board + "“" }
func (textsDE) TokenShownOnce() string {
	return "Er wird nur jetzt angezeigt. Trage beides in darts-o-cam am Rechner mit den Kameras unter „Einstellungen“ ein:"
}
func (textsDE) CameraToken() string { return "Kamera-Token" }
func (textsDE) CalibrationHint() string {
	return "Die Kalibrierung liegt auf dem Rechner mit den Kameras, nicht auf diesem Server: Das erledigt dort darts-o-cam."
}
func (textsDE) DownloadCam() string       { return "darts-o-cam herunterladen" }
func (textsDE) CameraTokenActive() string { return "Kamera-Token aktiv" }
func (textsDE) CreateCameraToken() string { return "Kamera-Token erzeugen" }
func (textsDE) NewCameraToken() string    { return "Neuen Kamera-Token erzeugen" }
func (textsDE) Delete() string            { return "Löschen" }
func (textsDE) BoardNameExample() string  { return "Name, z. B. Keller" }
func (textsDE) BoardName() string         { return "Name des Boards" }

func (textsDE) Login() string        { return "Anmelden" }
func (textsDE) Register() string     { return "Registrieren" }
func (textsDE) Username() string     { return "Benutzername" }
func (textsDE) Password() string     { return "Passwort" }
func (textsDE) NoAccountYet() string { return "Noch kein Account?" }
func (textsDE) UsernameHint() string {
	return "3 bis 32 Zeichen: Buchstaben, Ziffern, Punkt, Bindestrich oder Unterstrich. Damit laden dich andere zu Spielen ein."
}
func (textsDE) Email() string         { return "E-Mail" }
func (textsDE) EmailOptional() string { return "E-Mail (optional)" }
func (textsDE) EmailHint() string {
	return "Freiwillig. Es wird noch nichts daran verschickt; sie wird nur beim Account gespeichert. Leer lassen, um sie zu entfernen."
}
func (textsDE) SaveEmail() string { return "Speichern" }
func (textsDE) Incognito() string { return "Inkognito" }
func (textsDE) IncognitoHint() string {
	return "Deine Freunde sehen dich offline: weder, dass du online bist, noch dass du spielst. Ihren Status siehst du weiterhin."
}
func (textsDE) AppearOffline() string { return "Als offline anzeigen" }
func (textsDE) ErrInvalidEmail() string {
	return "Bitte eine gültige E-Mail-Adresse eingeben oder das Feld leer lassen."
}
func (textsDE) ErrEmailTaken() string {
	return "Diese E-Mail-Adresse wird schon von einem anderen Account verwendet."
}
func (textsDE) ErrTooManyLogins() string {
	return "Zu viele Fehlversuche. Bitte versuche es in ein paar Minuten nochmal."
}
func (textsDE) ErrCaptcha() string {
	return "Bitte die Prüfung bestehen, dass du kein Roboter bist, und es nochmal versuchen."
}
func (textsDE) DisplayName() string { return "Anzeigename" }
func (textsDE) DisplayNameHint() string {
	return "So heißt du im Spiel. Leer lassen, um den Benutzernamen zu verwenden."
}
func (textsDE) PasswordHint() string  { return "Mindestens 8 Zeichen." }
func (textsDE) CreateAccount() string { return "Account anlegen" }
func (textsDE) RegistrationClosed() string {
	return "Dieser Server nimmt gerade keine neuen Registrierungen an."
}
func (textsDE) AlreadyRegistered() string { return "Schon registriert?" }

func (textsDE) FriendsHint() string {
	return "Nur Freunde kannst du zu Spielen einladen. Eine Freundschaft gilt, sobald die andere Seite deine Anfrage annimmt."
}
func (textsDE) SendRequest() string     { return "Anfrage senden" }
func (textsDE) RequestsToYou() string   { return "Anfragen an dich" }
func (textsDE) AcceptRequest() string   { return "Annehmen" }
func (textsDE) DeclineRequest() string  { return "Ablehnen" }
func (textsDE) YourFriends() string     { return "Deine Freunde" }
func (textsDE) NoFriendsYet() string    { return "Noch keine Freunde." }
func (textsDE) Remove() string          { return "Entfernen" }
func (textsDE) SentRequests() string    { return "Gesendete Anfragen" }
func (textsDE) WithdrawRequest() string { return "Zurückziehen" }
func (textsDE) PresenceOnline() string  { return "Online" }
func (textsDE) PresencePlaying() string { return "Im Spiel" }
func (textsDE) PresenceOffline() string { return "Offline" }

func (textsDE) TargetTraining() string    { return "Zieltraining" }
func (textsDE) AllTargetGames() string    { return "Alle Zielspiele" }
func (textsDE) TrainingSequences() string { return "Reihenfolgen" }
func (textsDE) TargetAccuracy() string    { return "Trefferquote nach Zielart" }
func (textsDE) TargetAccuracyHint() string {
	return "Treffer / Versuche. Jeder Dart zählt für das anvisierte Ziel, egal wo er landet."
}
func (textsDE) NoTargetAttempts() string {
	return "Noch keine Versuche aus abgeschlossenen Zielspielen."
}

func (textsDE) StatsHint() string {
	return "Über alle beendeten Spiele und Turniere von dir und deinen Gastspielern."
}
func (textsDE) NoFinishedGames() string { return "Noch keine beendeten Spiele." }
func (textsDE) Heatmap() string         { return "Wo deine Darts landen" }
func (textsDE) AllModes() string        { return "Alle Modi" }
func (textsDE) RatePlayers() string     { return "Mitspieler bewerten" }
func (textsDE) RatePlayersHint() string {
	return "Andere sehen den Anteil der Daumen hoch ab 3 Bewertungen, zum Beispiel in der Liste der offenen Spiele."
}
func (textsDE) ThumbUp() string         { return "Guter Mitspieler" }
func (textsDE) ThumbDown() string       { return "Schlechter Mitspieler" }
func (textsDE) RatingsReceived() string { return "Daumen, die du von anderen Spielern bekommen hast" }
func (textsDE) LeftEarly() string       { return "Vorzeitig verlassen (Spiele / Turniere)" }
func (textsDE) BoardRequired() string   { return "Board nötig" }
func (textsDE) BoardOnlyOption() string { return "Nur Spieler mit Board dürfen mitspielen" }
func (textsDE) BoardOnlyHint() string {
	return "Alle brauchen ein Board, auch du und eingeladene Freunde: Die Kameras melden die Darts, niemand muss sie eintippen, und das Spiel läuft durch."
}
func (textsDE) NeedsBoard() string { return "Du brauchst ein Board, um beizutreten." }
func (textsDE) ErrBoardRequired() string {
	return "Dieses Spiel ist nur für Spieler mit Board. Wähle eins."
}
func (textsDE) ErrBoardBusy() string {
	return "Dieses Board ist in einem laufenden Spiel, das es braucht, und kann nicht weggenommen werden."
}
func (textsDE) ErrStarted() string { return "Es hat schon angefangen." }
func (textsDE) LobbyHint() string {
	return "Füge deine Spieler hinzu und lade Freunde ein, dann starte. Wer anfängt, wird beim Start ausgelost."
}
func (textsDE) FirstPlayerHint() string {
	return "Wer zuerst in der Lobby sitzt; weitere Spieler und Freunde kommen dort dazu."
}
func (textsDE) StartsWhenFull() string {
	return "Offen für Fremde: Es startet von selbst, sobald alle Plätze besetzt sind."
}
func (textsDE) StartTournament() string { return "Turnier starten" }
func (textsDE) NewGuest() string        { return "Neuer Gast" }
func (textsDE) Bot() string             { return "Bot" }
func (textsDE) AgainstPeople() string   { return "Gegen Menschen" }
func (textsDE) AgainstBots() string     { return "Gegen Bots" }
func (textsDE) Opponents() string       { return "Gegner" }
func (textsDE) Disciplines() string     { return "Disziplinen" }
func (textsDE) BotStrength() string     { return "Stärke" }
func (textsDE) BotMark(spread, strength string) string {
	return "(Bot, " + spread + ", " + strength + ")"
}
func (t textsDE) BotAverage(average float64) string {
	return "≈ Ø " + strconv.Itoa(int(math.Round(average)))
}
func (t textsDE) BotHitRate(rate float64) string { return "≈ " + t.Percent(rate) + " Treffer" }
func (t textsDE) BotMPR(mpr float64) string      { return "≈ " + t.Decimal(mpr) + " MPR" }
func (textsDE) ErrNoBots() string {
	return "Bots spielen nur in Spielen mit einem Sieger, die ihr selbst anlegt, nicht in Spielen für Fremde und nicht in Turnieren."
}
func (textsDE) ErrNoWinner() string {
	return "Freies Werfen hat keinen Sieger: Es lässt sich nicht in Legs oder Sets, mit Ausbullen, für Fremde oder als Turnier spielen."
}
func (textsDE) ErrBotBoard() string { return "Ein Bot wirft auf kein Board." }
func (textsDE) BotThrows() string   { return "Der Bot wirft" }
func (textsDE) ErrTooManyBots(max int) string {
	return "Du kannst höchstens " + strconv.Itoa(max) + " Bots haben, und alle sitzen in Spielen."
}
func (t textsDE) ErrBotSpread(min, max float64) string {
	return "Die Streuung eines Bots muss zwischen " + t.Decimal(min) + " und " + t.Decimal(max) + " mm liegen."
}
func (textsDE) Invite() string          { return "Einladen" }
func (textsDE) RemoveFromLobby() string { return "Entfernen" }
func (textsDE) Save() string            { return "Speichern" }
func (textsDE) Guests() string          { return "Gäste" }
func (textsDE) NoGuests() string {
	return "Noch keine Gäste. Du legst sie in der Lobby eines Spiels an."
}
func (textsDE) ErrPlayerBusy(name string) string {
	return name + " ist schon in einem anderen Spiel oder Turnier."
}
func (textsDE) HeatmapDarts(n int) string {
	return strconv.Itoa(n) + " von der Kamera erkannte Darts"
}
func (textsDE) HeatmapNone() string    { return "Darts, die die Kamera erkennt, erscheinen hier." }
func (textsDE) Count180() string       { return "180er" }
func (textsDE) GamesWinsLegs() string  { return "Spiele / Siege / Legs" }
func (textsDE) SetsWonLabel() string   { return "Sets gewonnen" }
func (textsDE) TournamentsWon() string { return "Turniere / gewonnen" }
func (textsDE) HighestFinish() string  { return "Höchstes Finish" }
func (textsDE) BestLeg() string        { return "Bestes Leg" }
func (textsDE) AvgLegTime() string     { return "Ø Leg-Dauer" }
func (textsDE) AvgGameTime() string    { return "Ø Spieldauer" }
func (textsDE) NDarts(n int) string    { return strconv.Itoa(n) + " Darts" }
func (textsDE) Games() string          { return "Spiele" }
func (textsDE) DartsHits() string      { return "Darts / Treffer" }
func (textsDE) DartsMarks() string     { return "Darts / Marks" }
func (textsDE) NMarks(n int) string    { return strconv.Itoa(n) + " " + plural(n, "Mark", "Marks") }
func (textsDE) PointsGiven() string    { return "Verteilte Punkte" }

func (textsDE) InvitedToTournament() string {
	return "Du bist zu diesem Turnier eingeladen."
}
func (textsDE) WinsTournament(name string) string { return "🏆 " + name + " gewinnt das Turnier!" }
func (textsDE) LeaveTournament() string           { return "Turnier verlassen" }
func (textsDE) LeaveTournamentConfirm() string {
	return "Das Turnier wirklich verlassen? Die anderen spielen ohne dich weiter, und deine noch nicht gespielten Spiele gehen kampflos an deine Gegner."
}
func (textsDE) YouLeftTournament() string {
	return "Du hast dieses Turnier verlassen. Du kannst es dir weiter ansehen."
}
func (textsDE) Walkover() string      { return "kampflos" }
func (textsDE) LeaveAndRetry() string { return "Verlassen und das neue erstellen" }
func (textsDE) Bracket() string       { return "Turnierbaum" }
func (t textsDE) RoundName(rounds, round int) string {
	switch rounds - round {
	case 0:
		return "Finale"
	case 1:
		return "Halbfinale"
	case 2:
		return "Viertelfinale"
	case 3:
		return "Achtelfinale"
	case 4:
		return "Sechzehntelfinale"
	}
	return t.RoundN(round)
}
func (textsDE) Bye() string           { return "Freilos" }
func (textsDE) Open() string          { return "offen" }
func (textsDE) StartGame() string     { return "Spiel starten" }
func (textsDE) RunningToGame() string { return "läuft – zum Spiel" }
func (textsDE) ToGame() string        { return "zum Spiel" }
func (textsDE) Table() string         { return "Tabelle" }
func (textsDE) Wins() string          { return "Siege" }
func (textsDE) TieBreakHint(unit string) string {
	return "Bei gleich vielen Siegen entscheidet die Differenz der gewonnenen und verlorenen " + unit + ", dann mehr gewonnene, dann die Auslosung."
}
func (textsDE) TournamentStatsHint() string { return "Über die beendeten Spiele dieses Turniers." }

func (textsDE) ErrLogin() string         { return "Benutzername oder Passwort ist falsch." }
func (textsDE) ErrUsernameTaken() string { return "Dieser Benutzername ist schon vergeben." }
func (textsDE) ErrRegisterInput() string {
	return "Bitte Benutzername (3 bis 32 Zeichen: Buchstaben, Ziffern, . - _) und Passwort (mindestens 8 Zeichen) prüfen."
}
func (textsDE) ErrEnterName() string { return "Bitte einen Namen eingeben." }
func (textsDE) ErrGuestNameTaken() string {
	return "Du hast schon einen Spieler mit diesem Namen."
}
func (textsDE) ErrGameNotStarted() string {
	return "Das Spiel konnte nicht gestartet werden. Bitte die Einstellungen prüfen."
}
func (textsDE) ErrTournamentPlayers(min, max int) string {
	return "Ein Turnier braucht " + strconv.Itoa(min) + " bis " + strconv.Itoa(max) + " Spieler: dich, Gäste und eingeladene Freunde."
}
func (textsDE) ErrUnknownUser(username string) string {
	return "Einen Account mit dem Benutzernamen „" + username + "“ gibt es nicht."
}
func (textsDE) ErrNotFriend(username string) string {
	return "„" + username + "“ ist nicht mit dir befreundet und kann deshalb nicht eingeladen werden."
}
func (textsDE) ErrInviteSelf() string {
	return "Du kannst dich nicht selbst einladen. Kreuze dich stattdessen bei den Mitspielern an."
}
func (textsDE) ErrAlreadyFriends() string {
	return "Ihr seid schon befreundet oder die Anfrage läuft bereits."
}
func (textsDE) ErrFriendSelf() string { return "Du kannst dich nicht selbst als Freund hinzufügen." }
func (textsDE) ErrMatchNotStartable() string {
	return "Dieses Spiel kann gerade nicht gestartet werden."
}

func (textsDE) SegmentTraining() string { return "Segmenttraining" }

func (textsDE) TrainingPresets() string     { return "Trainingsvorlagen" }
func (textsDE) TrainingDoublesOnly() string { return "Nur Doppel" }
func (textsDE) TrainingTriplesOnly() string { return "Nur Triple" }

func (textsDE) SegmentTrainingDescription() string {
	return "Standardmäßig wird pro Runde ein gemeinsames Ziel ausgelost. Bei „Single“ zählen beide Einzelfelder, bei „Beliebig“ auch Double und Triple der ausgelosten Zahl. Ziele und Spielende kannst du unten anpassen."
}

func (textsDE) AnyField() string { return "Beliebig" }

func (textsDE) Inner() string { return "Innen" }

func (textsDE) Outer() string { return "Außen" }

func (textsDE) TargetFields() string { return "Zielfelder · mindestens eins auswählen" }

func (textsDE) HitsToWin() string { return "Treffer zum Leggewinn" }

func (textsDE) CustomTraining() string { return "Training anpassen" }

func (textsDE) TrainingRange() string { return "Zahlen von / bis" }

func (textsDE) TrainingStart() string { return "Kleinste Zahl" }

func (textsDE) TrainingEnd() string { return "Größte Zahl" }

func (textsDE) TrainingOrder() string { return "Reihenfolge der Ziele" }

func (textsDE) TrainingRandom() string { return "Zufällig" }

func (textsDE) TrainingUp() string { return "Aufsteigend" }

func (textsDE) TrainingDown() string { return "Absteigend" }

func (textsDE) TrainingPersonal() string { return "Eigene Ziele für jeden Spieler" }

func (textsDE) TrainingShared() string { return "Gemeinsames Ziel" }

func (textsDE) TrainingChange() string {
	return "Schritte pro Zielwechsel (0 = jede Runde)"
}

func (textsDE) TrainingAll() string { return "Zum Sieg jedes Ziel mindestens einmal treffen" }

func (textsDE) TrainingWinCondition() string   { return "So gewinnst du das Leg" }
func (textsDE) TrainingFinishSequence() string { return "Ende der Reihenfolge erreichen" }
func (textsDE) TrainingSequenceRequirements() string {
	return "Für das Ende der Reihenfolge brauchst du aufsteigende, eigene Ziele für jeden Spieler und einen Schritt pro Zielwechsel."
}
func (textsDE) TrainingBullFinish() string {
	return "Das Bull kommt zuletzt und kann nicht übersprungen werden."
}
func (textsDE) TrainingProgress() string { return "Fortschritt" }

func (textsDE) TrainingSkips() string {
	return "Mit der Sprungregel zählt ein Double oder Triple auf dem Ziel 2 oder 3 Schritte und einen Treffer."
}

func (textsDE) TrainingSkipsUnavailable() string {
	return "Die Sprungregel gilt nur beim Spiel auf eine Trefferzahl mit mindestens einem Schritt pro Zielwechsel oder beim Spiel bis zum Ende der Reihenfolge."
}

func (textsDE) TrainingAfterSteps(n int) string {
	return fmt.Sprintf("Nach %d %s", n, plural(n, "Schritt", "Schritten"))
}

func (textsDE) TrainingHint() string {
	return "Für ein festes Feld wähle eine Feldart und zweimal dieselbe Zahl. Für Bulltraining wähle nur Bull. Beim Zielwechsel nach Treffern zählt jeder Treffer normalerweise einen Schritt. Bei gemeinsamen Zielen zählen die Schritte aller Spieler für den Wechsel. Für deinen Sieg zählen nur deine eigenen Treffer."
}

func (textsDE) TrainingEachRound() string { return "Jede Runde" }

func (textsDE) TrainingCleared() string { return "Getroffene Ziele" }

func (textsDE) TrainingSwitch() string { return "Zielwechsel" }

func (textsDE) ErrTrainingRange() string {
	return "Wähle Zahlen von 1 bis 20 und gib die kleinere zuerst ein. Für eine einzelne Zahl gib sie zweimal ein."
}

func (textsDE) ErrTrainingTarget() string { return "Wähle mindestens eine Feldart oder Bull." }

func (textsDE) TrainingGoalCount(n int) string { return strconv.Itoa(n) + " Ziele zum Abräumen" }
func (textsDE) TrainingGoalScoring() string {
	return "Am Rundenlimit gewinnt, wer die meisten verschiedenen Ziele getroffen hat. Wiederholte Treffer zählen für die Trefferquote und für den Zielwechsel nach Treffern. Jedes Ziel zählt einmal für den Spielstand."
}
func (textsDE) TrainingGoalLimit(n int) string {
	return fmt.Sprintf("Bei einem Ziel pro Runde entscheidet das Limit von %d Runden über das Leg. Wähle weniger Ziele oder wechsle nach Treffern, damit alle Ziele erreichbar sind.", n)
}
