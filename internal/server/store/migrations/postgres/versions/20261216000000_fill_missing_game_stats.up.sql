-- Treat missing statistics as zero, including durations that were never recorded.

UPDATE "game_stats"
SET "legs" = COALESCE("legs", 0),
    "sets" = COALESCE("sets", 0),
    "best_leg" = COALESCE("best_leg", 0),
    "game_time" = COALESCE("game_time", INTERVAL '0 seconds'),
    "leg_time" = COALESCE("leg_time", INTERVAL '0 seconds'),
    "timed_legs" = COALESCE("timed_legs", 0),
    "darts" = COALESCE("darts", 0),
    "points" = COALESCE("points", 0),
    "highest_turn" = COALESCE("highest_turn", 0),
    "checkout" = COALESCE("checkout", 0),
    "turns60" = COALESCE("turns60", 0),
    "turns100" = COALESCE("turns100", 0),
    "turns140" = COALESCE("turns140", 0),
    "turns170" = COALESCE("turns170", 0),
    "turns180" = COALESCE("turns180", 0),
    "hits" = COALESCE("hits", 0),
    "marks" = COALESCE("marks", 0)
WHERE "legs" IS NULL
    OR "sets" IS NULL
    OR "best_leg" IS NULL
    OR "game_time" IS NULL
    OR "leg_time" IS NULL
    OR "timed_legs" IS NULL
    OR "darts" IS NULL
    OR "points" IS NULL
    OR "highest_turn" IS NULL
    OR "checkout" IS NULL
    OR "turns60" IS NULL
    OR "turns100" IS NULL
    OR "turns140" IS NULL
    OR "turns170" IS NULL
    OR "turns180" IS NULL
    OR "hits" IS NULL
    OR "marks" IS NULL;

ALTER TABLE "game_stats"
    ALTER COLUMN "legs" SET NOT NULL,
    ALTER COLUMN "sets" SET NOT NULL,
    ALTER COLUMN "best_leg" SET NOT NULL,
    ALTER COLUMN "game_time" SET NOT NULL,
    ALTER COLUMN "leg_time" SET NOT NULL,
    ALTER COLUMN "timed_legs" SET NOT NULL,
    ALTER COLUMN "darts" SET NOT NULL,
    ALTER COLUMN "points" SET NOT NULL,
    ALTER COLUMN "highest_turn" SET NOT NULL,
    ALTER COLUMN "checkout" SET NOT NULL,
    ALTER COLUMN "turns60" SET NOT NULL,
    ALTER COLUMN "turns100" SET NOT NULL,
    ALTER COLUMN "turns140" SET NOT NULL,
    ALTER COLUMN "turns170" SET NOT NULL,
    ALTER COLUMN "turns180" SET NOT NULL,
    ALTER COLUMN "hits" SET NOT NULL,
    ALTER COLUMN "marks" SET NOT NULL;
