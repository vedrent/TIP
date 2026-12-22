CREATE INDEX IF NOT EXISTS by_time ON notes(created_at,id);
 CREATE INDEX IF NOT EXISTS by_word ON notes USING gin(to_tsvector('simple',title));
 ANALYZE notes;
