-- The discipline of a mode (game.Discipline): settings whose figures the statistics count
-- on their own. Every game so far is of a standard one ('').
ALTER TABLE "games" ADD COLUMN "discipline" VARCHAR NOT NULL DEFAULT '';

--bun:split

ALTER TABLE "tournaments" ADD COLUMN "discipline" VARCHAR NOT NULL DEFAULT '';

--bun:split

ALTER TABLE "game_stats" ADD COLUMN "discipline" VARCHAR NOT NULL DEFAULT '';

--bun:split

ALTER TABLE "tournament_stats" ADD COLUMN "discipline" VARCHAR NOT NULL DEFAULT '';

--bun:split

ALTER TABLE "quits" ADD COLUMN "discipline" VARCHAR NOT NULL DEFAULT '';
