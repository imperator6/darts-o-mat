-- Every setting of the modes is NOT NULL: Bun writes each of them, so no row has NULL.
-- from_ten is NOT NULL already, with the default that gave the games before it their value.
ALTER TABLE "game_settings_x01" ALTER COLUMN "start_score" SET NOT NULL, ALTER COLUMN "out_mode" SET NOT NULL;

--bun:split

ALTER TABLE "game_settings_around_the_clock" ALTER COLUMN "bull" SET NOT NULL, ALTER COLUMN "multiplier_skips" SET NOT NULL;

--bun:split

ALTER TABLE "game_settings_cricket" ALTER COLUMN "variant" SET NOT NULL;
