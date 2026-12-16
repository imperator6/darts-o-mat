-- When a player left a running tournament (tournament.Participant.LeftAt): the others play
-- on without them.
ALTER TABLE "tournament_players" ADD COLUMN "left_at" TIMESTAMPTZ;
