CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
 INSERT INTO notes(title,content) SELECT CASE WHEN x%500=0 THEN 'redis' ELSE 'note' END ||' '||x,repeat('a',80) FROM generate_series(1,50000) x;
 ANALYZE notes;
