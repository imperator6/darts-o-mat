CREATE TEMP TABLE training_disciplines AS
SELECT id AS settings_id, CASE WHEN "double" THEN 'doubles' ELSE 'triples' END AS discipline
FROM game_settings_segment_training
WHERE NOT ("inner" OR "outer" OR "single" OR "any" OR bull) AND "double" <> triple;

UPDATE games AS g SET discipline = d.discipline
FROM training_disciplines AS d
WHERE g.mode = 'segment_training' AND g.settings_id = d.settings_id;

UPDATE tournaments AS t SET discipline = d.discipline
FROM training_disciplines AS d
WHERE t.mode = 'segment_training' AND t.settings_id = d.settings_id;

UPDATE game_stats AS s SET discipline = g.discipline
FROM games AS g
WHERE g.mode = 'segment_training' AND g.discipline <> '' AND s.game_id = g.id;

UPDATE tournament_stats AS s SET discipline = t.discipline
FROM tournaments AS t
WHERE t.mode = 'segment_training' AND t.discipline <> '' AND s.tournament_id = t.id;

UPDATE quits AS q SET discipline = g.discipline
FROM games AS g
WHERE g.mode = 'segment_training' AND g.discipline <> '' AND NOT q.tournament AND q.target_id = g.id;

UPDATE quits AS q SET discipline = t.discipline
FROM tournaments AS t
WHERE t.mode = 'segment_training' AND t.discipline <> '' AND q.tournament AND q.target_id = t.id;

DROP TABLE training_disciplines;
