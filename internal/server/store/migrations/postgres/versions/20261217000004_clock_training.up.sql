-- Keep one settings row per game or tournament, including all its matches.
CREATE TEMP TABLE clock_ids AS
SELECT id AS old_id, nextval(pg_get_serial_sequence('game_settings_segment_training', 'id')) AS new_id
FROM game_settings_around_the_clock;

INSERT INTO game_settings_segment_training
    (id, "order", personal, after_hits, bull, finish_sequence, multiplier_skips,
     "inner", "outer", "single", "double", triple, "any", hits)
SELECT m.new_id, 'ascending', true, 1, c.bull, true, c.multiplier_skips,
       false, false, false, false, false, true, 0
FROM game_settings_around_the_clock c JOIN clock_ids m ON m.old_id = c.id;

-- Include games already created with the training preset.
CREATE TEMP TABLE clock_settings AS
SELECT id FROM game_settings_segment_training
WHERE finish_sequence AND "first" IN (0, 1) AND "last" IN (0, 20)
  AND "any" AND NOT ("inner" OR "outer" OR "single" OR "double" OR triple);

UPDATE games AS t SET mode = 'segment_training', settings_id = m.new_id
FROM clock_ids m WHERE t.mode = 'around_the_clock' AND t.settings_id = m.old_id;
UPDATE games SET discipline = 'around_the_clock'
WHERE mode = 'segment_training' AND settings_id IN (SELECT id FROM clock_settings);

UPDATE tournaments AS t SET mode = 'segment_training', settings_id = m.new_id
FROM clock_ids m WHERE t.mode = 'around_the_clock' AND t.settings_id = m.old_id;
UPDATE tournaments SET discipline = 'around_the_clock'
WHERE mode = 'segment_training' AND settings_id IN (SELECT id FROM clock_settings);

UPDATE game_stats AS s SET mode = t.mode, discipline = t.discipline
FROM games t WHERE s.game_id = t.id AND t.discipline = 'around_the_clock';
UPDATE tournament_stats AS s SET mode = t.mode, discipline = t.discipline
FROM tournaments t WHERE s.tournament_id = t.id AND t.discipline = 'around_the_clock';
UPDATE quits AS s SET mode = t.mode, discipline = t.discipline
FROM games t WHERE NOT s.tournament AND s.target_id = t.id AND t.discipline = 'around_the_clock';
UPDATE quits AS s SET mode = t.mode, discipline = t.discipline
FROM tournaments t WHERE s.tournament AND s.target_id = t.id AND t.discipline = 'around_the_clock';

-- Keep an existing training preference when an account has both.
INSERT INTO last_settings (account_id, mode, settings)
SELECT account_id, 'segment_training',
       (settings::jsonb || jsonb_build_object('mode', 'segment_training',
          'rules', (settings::jsonb -> 'rules') ||
            '{"any":true,"personal":true,"order":"ascending","after_hits":1,"finish_sequence":true}'::jsonb))::text
FROM last_settings WHERE mode = 'around_the_clock'
ON CONFLICT (account_id, mode) DO NOTHING;
DELETE FROM last_settings WHERE mode = 'around_the_clock';

DROP TABLE clock_settings;
DROP TABLE clock_ids;
DROP TABLE game_settings_around_the_clock;
