-- Every setting of the modes is NOT NULL: Bun writes each of them, so no row has NULL.
-- from_ten keeps its default, which gave the games before it their value. SQLite can't
-- change a column, so each table is made anew with the same rows and ids (games point to
-- them by settings_id, without a foreign key), and its AUTOINCREMENT counter, so no id of
-- a deleted row comes back.
CREATE TABLE "game_settings_x01_new" ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "start_score" INTEGER NOT NULL, "out_mode" INTEGER NOT NULL);

--bun:split

INSERT INTO "game_settings_x01_new" ("id", "start_score", "out_mode") SELECT "id", "start_score", "out_mode" FROM "game_settings_x01";

--bun:split

UPDATE "sqlite_sequence" SET "seq" = (SELECT "seq" FROM "sqlite_sequence" WHERE "name" = 'game_settings_x01') WHERE "name" = 'game_settings_x01_new';

--bun:split

DROP TABLE "game_settings_x01";

--bun:split

ALTER TABLE "game_settings_x01_new" RENAME TO "game_settings_x01";

--bun:split

CREATE TABLE "game_settings_around_the_clock_new" ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "bull" BOOLEAN NOT NULL, "multiplier_skips" BOOLEAN NOT NULL);

--bun:split

INSERT INTO "game_settings_around_the_clock_new" ("id", "bull", "multiplier_skips") SELECT "id", "bull", "multiplier_skips" FROM "game_settings_around_the_clock";

--bun:split

UPDATE "sqlite_sequence" SET "seq" = (SELECT "seq" FROM "sqlite_sequence" WHERE "name" = 'game_settings_around_the_clock') WHERE "name" = 'game_settings_around_the_clock_new';

--bun:split

DROP TABLE "game_settings_around_the_clock";

--bun:split

ALTER TABLE "game_settings_around_the_clock_new" RENAME TO "game_settings_around_the_clock";

--bun:split

CREATE TABLE "game_settings_cricket_new" ("id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, "variant" INTEGER NOT NULL, "from_ten" BOOLEAN NOT NULL DEFAULT false);

--bun:split

INSERT INTO "game_settings_cricket_new" ("id", "variant", "from_ten") SELECT "id", "variant", "from_ten" FROM "game_settings_cricket";

--bun:split

UPDATE "sqlite_sequence" SET "seq" = (SELECT "seq" FROM "sqlite_sequence" WHERE "name" = 'game_settings_cricket') WHERE "name" = 'game_settings_cricket_new';

--bun:split

DROP TABLE "game_settings_cricket";

--bun:split

ALTER TABLE "game_settings_cricket_new" RENAME TO "game_settings_cricket";
