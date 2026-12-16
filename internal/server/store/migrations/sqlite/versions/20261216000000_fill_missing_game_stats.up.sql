-- ant:defer-foreign-keys
-- Rebuild the table to require a value for every counter and duration.

CREATE TABLE "ant_new_game_stats" (
    "game_id" integer NOT NULL,
    "player_id" integer NOT NULL,
    "mode" text NOT NULL,
    "discipline" text NOT NULL DEFAULT '',
    "won" boolean NOT NULL,
    "bots" boolean NOT NULL DEFAULT false,
    "legs" integer NOT NULL,
    "sets" integer NOT NULL,
    "best_leg" integer NOT NULL,
    "game_time" integer NOT NULL,
    "leg_time" integer NOT NULL,
    "timed_legs" integer NOT NULL,
    "darts" integer NOT NULL,
    "points" integer NOT NULL,
    "highest_turn" integer NOT NULL,
    "checkout" integer NOT NULL,
    "turns60" integer NOT NULL,
    "turns100" integer NOT NULL,
    "turns140" integer NOT NULL,
    "turns170" integer NOT NULL,
    "turns180" integer NOT NULL,
    "hits" integer NOT NULL,
    "marks" integer NOT NULL,
    CONSTRAINT "game_stats_pkey" PRIMARY KEY ("game_id", "player_id")
);
INSERT INTO "ant_new_game_stats" (
    "game_id", "player_id", "mode", "discipline",
    "won", "bots", "legs", "sets",
    "best_leg", "game_time", "leg_time", "timed_legs",
    "darts", "points", "highest_turn", "checkout",
    "turns60", "turns100", "turns140", "turns170",
    "turns180", "hits", "marks"
)
SELECT
    "game_id", "player_id", "mode", "discipline",
    "won", "bots", COALESCE("legs", 0), COALESCE("sets", 0),
    COALESCE("best_leg", 0), COALESCE("game_time", 0), COALESCE("leg_time", 0), COALESCE("timed_legs", 0),
    COALESCE("darts", 0), COALESCE("points", 0), COALESCE("highest_turn", 0), COALESCE("checkout", 0),
    COALESCE("turns60", 0), COALESCE("turns100", 0), COALESCE("turns140", 0), COALESCE("turns170", 0),
    COALESCE("turns180", 0), COALESCE("hits", 0), COALESCE("marks", 0)
FROM "game_stats";
DROP TABLE "game_stats";
PRAGMA legacy_alter_table = ON;
ALTER TABLE "ant_new_game_stats" RENAME TO "game_stats";
PRAGMA legacy_alter_table = OFF;
CREATE INDEX "game_stats_player_id" ON "game_stats" ("player_id");
