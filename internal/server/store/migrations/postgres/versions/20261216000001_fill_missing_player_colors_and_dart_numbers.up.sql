-- Use the default color and the unknown dart number for missing values.

UPDATE "players" SET "color" = '' WHERE "color" IS NULL;
ALTER TABLE "players" ALTER COLUMN "color" SET NOT NULL;

UPDATE "darts" SET "number" = 0 WHERE "number" IS NULL;
ALTER TABLE "darts" ALTER COLUMN "number" SET NOT NULL;
