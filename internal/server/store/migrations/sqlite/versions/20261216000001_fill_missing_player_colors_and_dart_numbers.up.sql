-- ant:defer-foreign-keys
-- Rebuild the tables with required values for player colors and dart numbers.

CREATE TABLE "ant_new_players" (
    "id" integer NOT NULL CONSTRAINT "players_pkey" PRIMARY KEY AUTOINCREMENT,
    "name" text NOT NULL,
    "guest_of" integer,
    "color" text NOT NULL,
    "bot" boolean NOT NULL DEFAULT false,
    "deleted_at" datetime
);
INSERT INTO "ant_new_players" ("id", "name", "guest_of", "color", "bot", "deleted_at") SELECT "id", "name", "guest_of", COALESCE("color", ''), "bot", "deleted_at" FROM "players";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'players'), 0)) WHERE name = 'ant_new_players';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_players', seq FROM sqlite_sequence WHERE name = 'players' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_players');
DROP TABLE "players";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_players" RENAME TO "players";
PRAGMA legacy_alter_table = OFF;

CREATE TABLE "ant_new_darts" (
    "id" integer NOT NULL CONSTRAINT "darts_pkey" PRIMARY KEY AUTOINCREMENT,
    "game_id" integer NOT NULL,
    "number" integer NOT NULL,
    "segment" integer NOT NULL,
    "takeout" boolean NOT NULL DEFAULT false,
    "player_id" integer NOT NULL DEFAULT 0,
    "leave" boolean NOT NULL DEFAULT false,
    "skip" boolean NOT NULL DEFAULT false,
    "x" real,
    "y" real,
    "created_at" datetime NOT NULL DEFAULT current_timestamp
);
INSERT INTO "ant_new_darts" ("id", "game_id", "number", "segment", "takeout", "player_id", "leave", "skip", "x", "y", "created_at") SELECT "id", "game_id", COALESCE("number", 0), "segment", "takeout", "player_id", "leave", "skip", "x", "y", "created_at" FROM "darts";
UPDATE sqlite_sequence SET seq = max(seq, coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'darts'), 0)) WHERE name = 'ant_new_darts';
INSERT INTO sqlite_sequence (name, seq) SELECT 'ant_new_darts', seq FROM sqlite_sequence WHERE name = 'darts' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ant_new_darts');
DROP TABLE "darts";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_darts" RENAME TO "darts";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "darts_game_id" ON "darts" ("game_id");
