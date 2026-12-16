-- The most rounds a leg lasts (game.Settings.RoundLimit). The games and tournaments before
-- it get the highest limit, the default.
ALTER TABLE "games" ADD COLUMN "round_limit" INTEGER NOT NULL DEFAULT 100;

--bun:split

ALTER TABLE "tournaments" ADD COLUMN "round_limit" INTEGER NOT NULL DEFAULT 100;
