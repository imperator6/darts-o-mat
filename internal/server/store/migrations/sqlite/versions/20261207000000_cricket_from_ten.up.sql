-- Cricket with the numbers 10 to 20 instead of 15 to 20 ("Tactics").
ALTER TABLE "game_settings_cricket" ADD COLUMN "from_ten" BOOLEAN NOT NULL DEFAULT false;
