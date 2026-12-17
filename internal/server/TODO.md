# TODO: darts-o-mat (server)

Open tasks of the [server](../../cmd/darts-o-mat/README.md). Tasks of the whole project: [TODO.md](../../TODO.md).

## Game page

- Record the phrases the three starter voices lack (set win for all three, generic leg win for Daniel and Vicki); until then those calls are silent (decided 2026-12-16: nothing is better than a substitute "Bull").
- A custom caller-creation tool (deferred 2026-12-16 to keep the first local integration focused): export phrases for Higgsfield or other generators, import explicit recording mappings, validate and preview, and emit the same caller manifest. Direct provider APIs, browser uploads/shared media storage, non-X01 callers and languages beyond English/German are outside that first integration.
- Support more starter ZIPs than Joey, Daniel and Vicki (deferred 2026-12-16: startup preparation deliberately recognizes only the three pinned sources; broader catalogue links do not imply compatibility). Live folder discovery remains outside the restart-based setup to avoid a watcher and mutable catalogues.
- Enter a dart's position with a second click into the board, so darts entered by hand reach the heatmap (left out 2026-11-21: a click on the board enters only the field, without a position).

## Game modes

- Free throw: a choice between the heatmap and dots (each dart as a small dot) on the board, to see exactly where darts went (noted 2026-12-07; left for a PR of its own to keep the mode's PR small).

## Games

- Completing a game after a minute (see [AGENTS.md → game state](AGENTS.md#game-state)) doesn't refresh the pages of a tournament or a game that nobody has open: nothing runs then, the next look or click shows it. E.g. a short `hx-trigger` refresh of the tournament page while a result can still be corrected (to talk about with the user, 2026-10-20). Decided: no timer or background job, the minute is worked out when the game is looked at.
- The offer "Leave it and create the new one" on the other ways to a seat: joining an open game, accepting an invitation, the quick match, a rematch (left out 2026-12-12: built for the start form first, where going to the other game and back would lose the settings; elsewhere the link and one click back do it).
- The game's settings in the lobby instead of the start form (asked 2026-10-22, put off by the user to finish the lobby first). Open question: who may change them until when, e.g. only while no other account is in, so strangers aren't surprised.
- Reordering the players in the lobby (left out 2026-10-22; the order is drawn at the start).
- Allow others to watch games if they know the link.
- The bot's strength per discipline (left out 2026-12-07 with cricket's 10–20): the slider shows what a bot plays in the mode's standard discipline, as `bot.strengths` is measured per mode, so in a cricket of 10 to 20 the MPR it shows is too low (simulated: 1.96 instead of 1.74 at 20 mm, 1.01 instead of 0.78 at 40 mm). Would be a table per discipline from `bot.TestStrengths`, and `bot.Strength` taking the discipline.
- Bots in tournaments, open games or quick matches (left out 2026-11-22: whoever joins an open game expects a person; build it if players ask for it).
- Board-only open lobbies don't pass the rule on to a tournament's games, see [AGENTS.md → open games](AGENTS.md#open-games).
- Rate limits for creating open games and quick matches.
- Ready check before an open lobby starts (discussed 2026-10-30, set aside): when the last seat is taken, those who waited confirm within about 30 s ("Opponent found – ready?", with a sound and the tab's title), else they are taken out and the lobby stays open for whoever is there. Set aside because the required time per turn already ends a game with a player who went away (after `game.MaxSkips` skipped turns, without counting as left early); what is left is about 3 minutes lost in a quick match. About 200–300 lines and a migration; build it if those minutes turn out to bother players.
- Pause during a game with a time per turn (discussed 2026-10-30, set aside by the user): stops the turn timer like a restart of the server does (`GameView.TurnDeadline`), refuses darts meanwhile, with a longest pause (e.g. 5 minutes) and a number per player and game, so a pause can't hold a game up again. Recommended without a confirmation by the others (the limits already keep it from being abused, and a confirmation doesn't help when the doorbell rings): about 150–200 lines; with a confirmation by all 250–350.
- Time per turn, set aside 2026-10-24 (about 150–200 lines are too much for it for now): show skipped turns and players who left because of it in the history (today a skipped turn has no row, or a "…" after its darts); needs a `Skipped` field per turn in each mode. Maybe a warning on the player's card after the first skipped turn.

## Tournaments

- Groups + knockout: groups as round robin, the best N per group into a bracket (group winners against runners-up of other groups). Reuses table and bracket ([AGENTS.md → tournaments](AGENTS.md#tournaments)); new: group assignment, qualification, seeding from the groups, stage transition, page with several tables. Effort roughly a third of the tournaments built so far.
- Final (or last round) of a tournament with its own legs/sets.
- A player who is out of a knockout, or played all their matches of a round robin, is free for other games without leaving the tournament (noted 2026-12-12: today they leave it, which doesn't count as left early; a result that can still be corrected may bring them back into the bracket).

## Statistics

- Break target accuracy down by exact target (e.g. D20 or D16) as well as target type (left out 2026-12-17 to keep the overview compact).

- Heatmap: choose a period, and the hits per field as numbers; maybe also show which fields were corrected (position and field differ, see [statistics](AGENTS.md#statistics)).
- The statistics of a single leg after it, and a comparison of the players leg by leg (the game page shows only the whole game's).
- Trends over time from `game_stats` (average per week, last 30 days): needs a date per result (`games.completed_at` or the game's start).

## Boards and cameras

- Warn when darts-o-cam is gone altogether (set aside 2026-10-29, only reported problems are built, see [AGENTS.md → camera connection](AGENTS.md#camera-connection)): darts-o-cam would report every ~30 s, and the server would warn "camera offline" after ~90 s without one. Needs a timer per board on every replica (like `watchTurn`) and about 100–150 lines more.

## Accounts and guests

- Admin area ([AGENTS.md → admin and pages](AGENTS.md#admin-and-pages)):
  - Trends in the statistics of the server: games or darts per week and the size of the database (left out 2026-11-20, as grouping by date and the size differ between SQLite and PostgreSQL).
  - The pages and the admins in the JSON API (not needed so far).

## Technical

- Mail sending (e.g. password reset, confirm the email): the optional email of an account is stored, unique and changeable already, but not confirmed and nothing is sent ([AGENTS.md → email](AGENTS.md#deleting-guests-and-accounts)). Like the captcha it has to stay optional (SMTP settings by flag or environment, nothing without them), see the [root document](../../AGENTS.md#from-the-home-server-to-saas). Decided 2026-10-18: no single flag for a "public" setup; every feature for the big case is switched on by itself.
- Failed logins: a list of trusted proxies or the number of hops for `X-Forwarded-For` chains (today the last value of one header counts), and a captcha only after failures, see [AGENTS.md → failed logins](AGENTS.md#failed-logins).
- A captcha for logging in was left out on purpose (2026-10-18): every login would pay for it and the API couldn't use it; the limit on failed logins does that job.
- Several replicas of the server ([AGENTS.md → replicas](AGENTS.md#replicas)), only if needed:
  - **Two stages of locks**, only if the global lock turns out too slow (`slowLock` logs when it is held long): darts, undo, corrections, takeouts and `endTurn` take a lock per game (`pg_advisory_lock(game_id)`, in memory a mutex per game), so the frequent changes of different games run in parallel; the seat operations (create, join, accept, start a match, leave, delete) keep the global lock, since they check one seat per player across games, and are rare. The catch: some seat operations also change other games (`completeFinished` completes old games, leaving adds entries), which must not run at the same time as an undo in that game. They take the global lock and then the locks of the games they touch, always in the same order (global first, then by game ID). Considerably more than swapping `s.mu`.
  - **Other services** (optional, each switched on by a flag and an environment variable like the captcha; only when PostgreSQL measurably doesn't keep up; each one a new library and a service for the operator to run, so ask first). Examples: Redis, or NATS with JetStream's key-value store. Each concern has an interface of its own already (`service.Bus`, `Locker`, `LoginFailures`, `LastSeen`, `ServerStart`, set in `Options`), not one interface for a whole "backend"; a new service implements one of them. Live updates: Redis Pub/Sub and NATS subjects both fit as they are. Login failures, presence, the start: Redis keys with an expiry or a NATS KV bucket with a TTL fit (presence especially: a key per account that expires after 5 minutes). The lock is the weak point of both: a lock in Redis or NATS KV (create the key only if it doesn't exist) needs an expiry and has to be renewed while it is held, since it isn't bound to a connection the way an advisory lock is. A replica that stalls longer than the expiry (GC pause, network) can then write at the same time as another one, and the database doesn't know about the lock. So the lock stays in PostgreSQL, also when the rest moves elsewhere.
- Unsure: switch the primary IDs to UUIDs.
- Database migrations ([AGENTS.md → database](AGENTS.md#database)):
  - [Restore the statistics defaults in the Ant models](../../docs/projects/2026-12-ant-migrations.md#deferred-sqlite-fix-for-statistics-defaults) once Ant's SQLite bulk insert fix is available (deferred 2026-12-16). Keep the four SQL defaults in the drift check until then.
  - Watch [Turso](https://github.com/tursodatabase/turso) for its PostgreSQL frontend (set aside 2026-10-17). It would allow a shared dialect but would add a server process to the home installation.
  - Rejected for now: dropping SQLite (the home installation would need a Postgres server or a container) and [embedded-postgres](https://github.com/fergusstrange/embedded-postgres) for it (downloads the Postgres binaries on the first start, against "works without internet" unless bundled with tens of MB per platform; v2 is an alpha meant mainly for tests; a second process to manage). It would fit the tests, if SQLite is ever dropped.
- ELO rating (offered 2026-10-20, after the thumbs; set aside 2026-10-24: to find opponents of about the same strength, the average is to be used instead, see [play with strangers](#games)): per mode, one value per player with an account, only for games of exactly two such players of different accounts (no guests, no games with more players at first), start 1000, K=32; stored per game (before and after) as the result is stored, because the order matters. Starting or joining the next game or tournament completes the last one (2026-10-20), so the rating is final before it; only a game left alone is completed lazily by the minute. Caveats to name: no allowance for 301 against 501, legs or sets; friends can pump each other up.
