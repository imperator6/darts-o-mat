-- Match the Ant models. Stop older replicas before changing the result types.
-- Keep the statistics defaults while SQLite bulk inserts still supply these values.

ALTER TABLE "accounts" ALTER COLUMN "username" TYPE text;

ALTER TABLE "accounts" ALTER COLUMN "email" DROP DEFAULT;
ALTER TABLE "accounts" ALTER COLUMN "email" TYPE text;
ALTER TABLE "accounts" ALTER COLUMN "email" SET DEFAULT ''::text;

ALTER TABLE "accounts" ALTER COLUMN "password_hash" TYPE text;

ALTER TABLE "accounts" ALTER COLUMN "language" DROP DEFAULT;
ALTER TABLE "accounts" ALTER COLUMN "language" TYPE text;
ALTER TABLE "accounts" ALTER COLUMN "language" SET DEFAULT ''::text;

ALTER TABLE "board_tokens" ALTER COLUMN "token_hash" TYPE text;

ALTER TABLE "boards" ALTER COLUMN "name" TYPE text;

ALTER TABLE "friendships" ALTER COLUMN "status" TYPE text;

ALTER TABLE "game_players" ALTER COLUMN "status" TYPE text;

ALTER TABLE "game_settings_x01" ALTER COLUMN "start_score" TYPE numeric(20,0) USING "start_score"::numeric(20,0);

ALTER TABLE "game_stats" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "game_stats" ALTER COLUMN "discipline" DROP DEFAULT;
ALTER TABLE "game_stats" ALTER COLUMN "discipline" TYPE text;
ALTER TABLE "game_stats" ALTER COLUMN "discipline" SET DEFAULT '';


-- Convert stored nanoseconds to whole microseconds, preserving NULL.
ALTER TABLE "game_stats" ALTER COLUMN "game_time" TYPE interval USING ("game_time" / 1000) * interval '1 microsecond';

ALTER TABLE "game_stats" ALTER COLUMN "leg_time" TYPE interval USING ("leg_time" / 1000) * interval '1 microsecond';

ALTER TABLE "game_stats" ALTER COLUMN "points" TYPE numeric(20,0) USING "points"::numeric(20,0);

ALTER TABLE "game_stats" ALTER COLUMN "highest_turn" TYPE numeric(20,0) USING "highest_turn"::numeric(20,0);

ALTER TABLE "game_stats" ALTER COLUMN "checkout" TYPE numeric(20,0) USING "checkout"::numeric(20,0);

ALTER TABLE "games" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "games" ALTER COLUMN "discipline" DROP DEFAULT;
ALTER TABLE "games" ALTER COLUMN "discipline" TYPE text;
ALTER TABLE "games" ALTER COLUMN "discipline" SET DEFAULT ''::text;

ALTER TABLE "last_settings" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "last_settings" ALTER COLUMN "settings" TYPE text;

ALTER TABLE "login_failures" ALTER COLUMN "key" TYPE text;

ALTER TABLE "pages" ALTER COLUMN "name" TYPE text;

ALTER TABLE "pages" ALTER COLUMN "text" TYPE text;

ALTER TABLE "players" ALTER COLUMN "name" TYPE text;

ALTER TABLE "players" ALTER COLUMN "color" TYPE text;

ALTER TABLE "quits" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "quits" ALTER COLUMN "discipline" DROP DEFAULT;
ALTER TABLE "quits" ALTER COLUMN "discipline" TYPE text;
ALTER TABLE "quits" ALTER COLUMN "discipline" SET DEFAULT '';

ALTER TABLE "sessions" ALTER COLUMN "token_hash" TYPE text;

ALTER TABLE "tournament_players" ALTER COLUMN "status" TYPE text;

ALTER TABLE "tournament_stats" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "tournament_stats" ALTER COLUMN "discipline" DROP DEFAULT;
ALTER TABLE "tournament_stats" ALTER COLUMN "discipline" TYPE text;
ALTER TABLE "tournament_stats" ALTER COLUMN "discipline" SET DEFAULT '';

ALTER TABLE "tournaments" ALTER COLUMN "format" TYPE text;

ALTER TABLE "tournaments" ALTER COLUMN "mode" TYPE text;

ALTER TABLE "tournaments" ALTER COLUMN "discipline" DROP DEFAULT;
ALTER TABLE "tournaments" ALTER COLUMN "discipline" TYPE text;
ALTER TABLE "tournaments" ALTER COLUMN "discipline" SET DEFAULT ''::text;
