-- ant:defer-foreign-keys
-- Match Ant column types and keep the existing statistics defaults.
-- Foreign keys are checked once this file has run, not as each statement runs, so a table can be rebuilt.

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_accounts" (
    "id" integer NOT NULL CONSTRAINT "accounts_pkey" PRIMARY KEY AUTOINCREMENT,
    "username" text NOT NULL,
    "email" text NOT NULL DEFAULT '',
    "password_hash" text NOT NULL,
    "player_id" integer NOT NULL,
    "language" text NOT NULL DEFAULT '',
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    "admin" boolean NOT NULL DEFAULT false,
    "invisible" boolean NOT NULL DEFAULT false,
    "last_seen_at" datetime,
    "disabled" boolean NOT NULL DEFAULT false,
    CONSTRAINT "accounts_player_id_key" UNIQUE ("player_id"),
    CONSTRAINT "accounts_username_key" UNIQUE ("username")
);
INSERT INTO "ant_new_accounts" ("id", "username", "email", "password_hash", "player_id", "language", "created_at", "admin", "invisible", "last_seen_at", "disabled") SELECT "id", "username", "email", "password_hash", "player_id", "language", "created_at", "admin", "invisible", "last_seen_at", "disabled" FROM "accounts";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'accounts'), 0)) WHERE name = 'ant_new_accounts';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_accounts', seq FROM sqlite_sequence WHERE name = 'accounts' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_accounts');
DROP TABLE "accounts";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_accounts" RENAME TO "accounts";
PRAGMA legacy_alter_table = OFF;
CREATE UNIQUE INDEX "accounts_email_key" ON "accounts" ("email") WHERE email <> '';

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_board_tokens" (
    "board_id" integer NOT NULL,
    "token_hash" text NOT NULL,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    CONSTRAINT "board_tokens_pkey" PRIMARY KEY ("board_id"),
    CONSTRAINT "board_tokens_token_hash_key" UNIQUE ("token_hash")
);
INSERT INTO "ant_new_board_tokens" ("board_id", "token_hash", "created_at") SELECT "board_id", "token_hash", "created_at" FROM "board_tokens";
DROP TABLE "board_tokens";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_board_tokens" RENAME TO "board_tokens";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_boards" (
    "id" integer NOT NULL CONSTRAINT "boards_pkey" PRIMARY KEY AUTOINCREMENT,
    "account_id" integer NOT NULL,
    "name" text NOT NULL,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    "last_used_at" datetime,
    "warnings" varchar
);
INSERT INTO "ant_new_boards" ("id", "account_id", "name", "created_at", "last_used_at", "warnings") SELECT "id", "account_id", "name", "created_at", "last_used_at", "warnings" FROM "boards";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'boards'), 0)) WHERE name = 'ant_new_boards';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_boards', seq FROM sqlite_sequence WHERE name = 'boards' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_boards');
DROP TABLE "boards";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_boards" RENAME TO "boards";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_darts" (
    "id" integer NOT NULL CONSTRAINT "darts_pkey" PRIMARY KEY AUTOINCREMENT,
    "game_id" integer NOT NULL,
    "number" integer,
    "segment" integer NOT NULL,
    "takeout" boolean NOT NULL DEFAULT false,
    "player_id" integer NOT NULL DEFAULT 0,
    "leave" boolean NOT NULL DEFAULT false,
    "skip" boolean NOT NULL DEFAULT false,
    "x" real,
    "y" real,
    "created_at" datetime NOT NULL DEFAULT current_timestamp
);
INSERT INTO "ant_new_darts" ("id", "game_id", "number", "segment", "takeout", "player_id", "leave", "skip", "x", "y", "created_at") SELECT "id", "game_id", "number", "segment", "takeout", "player_id", "leave", "skip", "x", "y", "created_at" FROM "darts";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'darts'), 0)) WHERE name = 'ant_new_darts';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_darts', seq FROM sqlite_sequence WHERE name = 'darts' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_darts');
DROP TABLE "darts";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_darts" RENAME TO "darts";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "darts_game_id" ON "darts" ("game_id");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_friendships" (
    "requester_id" integer NOT NULL,
    "addressee_id" integer NOT NULL,
    "status" text NOT NULL,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    CONSTRAINT "friendships_pkey" PRIMARY KEY ("requester_id", "addressee_id")
);
INSERT INTO "ant_new_friendships" ("requester_id", "addressee_id", "status", "created_at") SELECT "requester_id", "addressee_id", "status", "created_at" FROM "friendships";
DROP TABLE "friendships";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_friendships" RENAME TO "friendships";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_game_players" (
    "game_id" integer NOT NULL,
    "player_id" integer NOT NULL,
    "place" integer NOT NULL,
    "status" text NOT NULL,
    "board_id" integer,
    "bot_spread_um" integer NOT NULL DEFAULT 0,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    CONSTRAINT "game_players_pkey" PRIMARY KEY ("game_id", "player_id")
);
INSERT INTO "ant_new_game_players" ("game_id", "player_id", "place", "status", "board_id", "bot_spread_um", "created_at") SELECT "game_id", "player_id", "place", "status", "board_id", "bot_spread_um", "created_at" FROM "game_players";
DROP TABLE "game_players";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_game_players" RENAME TO "game_players";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "game_players_board_id" ON "game_players" ("board_id");
CREATE INDEX "game_players_player_id" ON "game_players" ("player_id");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_game_stats" (
    "game_id" integer NOT NULL,
    "player_id" integer NOT NULL,
    "mode" text NOT NULL,
    "discipline" text NOT NULL DEFAULT '',
    "won" boolean NOT NULL,
    "bots" boolean NOT NULL DEFAULT false,
    "legs" integer,
    "sets" integer,
    "best_leg" integer,
    "game_time" integer,
    "leg_time" integer,
    "timed_legs" integer,
    "darts" integer,
    "points" integer,
    "highest_turn" integer,
    "checkout" integer,
    "turns60" integer,
    "turns100" integer,
    "turns140" integer,
    "turns170" integer,
    "turns180" integer,
    "hits" integer,
    "marks" integer,
    CONSTRAINT "game_stats_pkey" PRIMARY KEY ("game_id", "player_id")
);
INSERT INTO "ant_new_game_stats" ("game_id", "player_id", "mode", "discipline", "won", "bots", "legs", "sets", "best_leg", "game_time", "leg_time", "timed_legs", "darts", "points", "highest_turn", "checkout", "turns60", "turns100", "turns140", "turns170", "turns180", "hits", "marks") SELECT "game_id", "player_id", "mode", "discipline", "won", "bots", "legs", "sets", "best_leg", "game_time", "leg_time", "timed_legs", "darts", "points", "highest_turn", "checkout", "turns60", "turns100", "turns140", "turns170", "turns180", "hits", "marks" FROM "game_stats";
DROP TABLE "game_stats";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_game_stats" RENAME TO "game_stats";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "game_stats_player_id" ON "game_stats" ("player_id");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_games" (
    "id" integer NOT NULL CONSTRAINT "games_pkey" PRIMARY KEY AUTOINCREMENT,
    "mode" text NOT NULL,
    "legs" integer NOT NULL DEFAULT 1,
    "sets" integer NOT NULL DEFAULT 1,
    "bull_off" boolean NOT NULL DEFAULT false,
    "turn_seconds" integer NOT NULL DEFAULT 0,
    "round_limit" integer NOT NULL DEFAULT 100,
    "settings_id" integer NOT NULL DEFAULT 0,
    "discipline" text NOT NULL DEFAULT '',
    "seats" integer NOT NULL DEFAULT 0,
    "board_only" boolean NOT NULL DEFAULT false,
    "bull_off_closer" integer,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    "started_at" datetime,
    "completed_at" datetime,
    "aborted_at" datetime,
    "tournament_id" integer,
    "tournament_match" integer NOT NULL DEFAULT 0,
    "rematch_of" integer
);
INSERT INTO "ant_new_games" ("id", "mode", "legs", "sets", "bull_off", "turn_seconds", "round_limit", "settings_id", "discipline", "seats", "board_only", "bull_off_closer", "created_at", "started_at", "completed_at", "aborted_at", "tournament_id", "tournament_match", "rematch_of") SELECT "id", "mode", "legs", "sets", "bull_off", "turn_seconds", "round_limit", "settings_id", "discipline", "seats", "board_only", "bull_off_closer", "created_at", "started_at", "completed_at", "aborted_at", "tournament_id", "tournament_match", "rematch_of" FROM "games";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'games'), 0)) WHERE name = 'ant_new_games';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_games', seq FROM sqlite_sequence WHERE name = 'games' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_games');
DROP TABLE "games";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_games" RENAME TO "games";
PRAGMA legacy_alter_table = OFF;
CREATE UNIQUE INDEX "games_rematch_of" ON "games" ("rematch_of");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_last_settings" (
    "account_id" integer NOT NULL,
    "mode" text NOT NULL,
    "settings" text NOT NULL,
    CONSTRAINT "last_settings_pkey" PRIMARY KEY ("account_id", "mode")
);
INSERT INTO "ant_new_last_settings" ("account_id", "mode", "settings") SELECT "account_id", "mode", "settings" FROM "last_settings";
DROP TABLE "last_settings";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_last_settings" RENAME TO "last_settings";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_login_failures" (
    "key" text NOT NULL,
    "failed_at" datetime NOT NULL
);
INSERT INTO "ant_new_login_failures" ("key", "failed_at") SELECT "key", "failed_at" FROM "login_failures";
DROP TABLE "login_failures";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_login_failures" RENAME TO "login_failures";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "login_failures_key_failed_at" ON "login_failures" ("key", "failed_at");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_pages" (
    "name" text NOT NULL,
    "text" text NOT NULL,
    CONSTRAINT "pages_pkey" PRIMARY KEY ("name")
);
INSERT INTO "ant_new_pages" ("name", "text") SELECT "name", "text" FROM "pages";
DROP TABLE "pages";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_pages" RENAME TO "pages";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_players" (
    "id" integer NOT NULL CONSTRAINT "players_pkey" PRIMARY KEY AUTOINCREMENT,
    "name" text NOT NULL,
    "guest_of" integer,
    "color" text,
    "bot" boolean NOT NULL DEFAULT false,
    "deleted_at" datetime
);
INSERT INTO "ant_new_players" ("id", "name", "guest_of", "color", "bot", "deleted_at") SELECT "id", "name", "guest_of", "color", "bot", "deleted_at" FROM "players";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'players'), 0)) WHERE name = 'ant_new_players';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_players', seq FROM sqlite_sequence WHERE name = 'players' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_players');
DROP TABLE "players";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_players" RENAME TO "players";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_quits" (
    "player_id" integer NOT NULL,
    "tournament" boolean NOT NULL,
    "target_id" integer NOT NULL,
    "mode" text NOT NULL,
    "discipline" text NOT NULL DEFAULT '',
    CONSTRAINT "quits_pkey" PRIMARY KEY ("player_id", "tournament", "target_id")
);
INSERT INTO "ant_new_quits" ("player_id", "tournament", "target_id", "mode", "discipline") SELECT "player_id", "tournament", "target_id", "mode", "discipline" FROM "quits";
DROP TABLE "quits";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_quits" RENAME TO "quits";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_server_start" (
    "id" integer NOT NULL,
    "started_at" datetime NOT NULL,
    CONSTRAINT "server_start_pkey" PRIMARY KEY ("id")
);
INSERT INTO "ant_new_server_start" ("id", "started_at") SELECT "id", "started_at" FROM "server_start";
DROP TABLE "server_start";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_server_start" RENAME TO "server_start";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_sessions" (
    "token_hash" text NOT NULL,
    "account_id" integer NOT NULL,
    "expires_at" datetime NOT NULL,
    CONSTRAINT "sessions_pkey" PRIMARY KEY ("token_hash")
);
INSERT INTO "ant_new_sessions" ("token_hash", "account_id", "expires_at") SELECT "token_hash", "account_id", "expires_at" FROM "sessions";
DROP TABLE "sessions";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_sessions" RENAME TO "sessions";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "sessions_expires_at" ON "sessions" ("expires_at");

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_tournament_players" (
    "tournament_id" integer NOT NULL,
    "player_id" integer NOT NULL,
    "place" integer NOT NULL,
    "status" text NOT NULL,
    "board_id" integer,
    "left_at" datetime,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    CONSTRAINT "tournament_players_pkey" PRIMARY KEY ("tournament_id", "player_id")
);
INSERT INTO "ant_new_tournament_players" ("tournament_id", "player_id", "place", "status", "board_id", "left_at", "created_at") SELECT "tournament_id", "player_id", "place", "status", "board_id", "left_at", "created_at" FROM "tournament_players";
DROP TABLE "tournament_players";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_tournament_players" RENAME TO "tournament_players";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_tournament_stats" (
    "tournament_id" integer NOT NULL,
    "player_id" integer NOT NULL,
    "mode" text NOT NULL,
    "discipline" text NOT NULL DEFAULT '',
    "won" boolean NOT NULL,
    CONSTRAINT "tournament_stats_pkey" PRIMARY KEY ("tournament_id", "player_id")
);
INSERT INTO "ant_new_tournament_stats" ("tournament_id", "player_id", "mode", "discipline", "won") SELECT "tournament_id", "player_id", "mode", "discipline", "won" FROM "tournament_stats";
DROP TABLE "tournament_stats";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_tournament_stats" RENAME TO "tournament_stats";
PRAGMA legacy_alter_table = OFF;

-- SQLite's ALTER TABLE cannot make this change, so the table is made again and its rows copied:
-- https://www.sqlite.org/lang_altertable.html#otheralter
CREATE TABLE "ant_new_tournaments" (
    "id" integer NOT NULL CONSTRAINT "tournaments_pkey" PRIMARY KEY AUTOINCREMENT,
    "format" text NOT NULL,
    "mode" text NOT NULL,
    "legs" integer NOT NULL DEFAULT 1,
    "sets" integer NOT NULL DEFAULT 1,
    "bull_off" boolean NOT NULL DEFAULT false,
    "turn_seconds" integer NOT NULL DEFAULT 0,
    "round_limit" integer NOT NULL DEFAULT 100,
    "settings_id" integer NOT NULL DEFAULT 0,
    "discipline" text NOT NULL DEFAULT '',
    "seats" integer NOT NULL DEFAULT 0,
    "board_only" boolean NOT NULL DEFAULT false,
    "created_at" datetime NOT NULL DEFAULT current_timestamp,
    "aborted_at" datetime,
    "started_at" datetime,
    "completed_at" datetime
);
INSERT INTO "ant_new_tournaments" ("id", "format", "mode", "legs", "sets", "bull_off", "turn_seconds", "round_limit", "settings_id", "discipline", "seats", "board_only", "created_at", "aborted_at", "started_at", "completed_at") SELECT "id", "format", "mode", "legs", "sets", "bull_off", "turn_seconds", "round_limit", "settings_id", "discipline", "seats", "board_only", "created_at", "aborted_at", "started_at", "completed_at" FROM "tournaments";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'tournaments'), 0)) WHERE name = 'ant_new_tournaments';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_tournaments', seq FROM sqlite_sequence WHERE name = 'tournaments' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_tournaments');
DROP TABLE "tournaments";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_tournaments" RENAME TO "tournaments";
PRAGMA legacy_alter_table = OFF;
