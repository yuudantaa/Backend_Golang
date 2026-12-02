\echo 'PostgreSQL version'
SELECT version();

\echo 'Database row counts (the benchmark-prefixed rows are the seeded dataset)'
SELECT
    (SELECT count(*) FROM articles) AS total_articles,
    (SELECT count(*) FROM authors) AS total_authors,
    (SELECT count(*) FROM articles WHERE id LIKE 'benchmark-article-%') AS seeded_articles,
    (
        SELECT count(*)
        FROM articles
        WHERE id LIKE 'benchmark-article-%'
          AND author_id = 'benchmark-author-large'
    ) AS seeded_large_author_articles,
    (
        SELECT count(*)
        FROM articles
        WHERE id LIKE 'benchmark-article-%'
          AND author_id = 'benchmark-author-tail-0700'
    ) AS seeded_long_tail_author_articles,
    (
        SELECT count(*)
        FROM articles
        WHERE id LIKE 'benchmark-article-%'
          AND search_vector @@ websearch_to_tsquery('simple', 'energi terbarukan')
    ) AS seeded_keyword_matches;

\echo 'Unfiltered list: total-count query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT COUNT(*)
FROM articles a
JOIN authors au ON a.author_id = au.id;

\echo 'Unfiltered list: first page query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT a.id, a.title, a.body, a.author_id, a.created_at
FROM articles a
JOIN authors au ON a.author_id = au.id
ORDER BY a.created_at DESC
LIMIT 10 OFFSET 0;

\echo 'Large-author filter: total-count query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT COUNT(*)
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE au.name ILIKE 'Benchmark Large Author';

\echo 'Large-author filter: first page query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT a.id, a.title, a.body, a.author_id, a.created_at
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE au.name ILIKE 'Benchmark Large Author'
ORDER BY a.created_at DESC
LIMIT 10 OFFSET 0;

\echo 'Long-tail-author filter: total-count query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT COUNT(*)
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE au.name ILIKE 'Benchmark Tail 0700';

\echo 'Long-tail-author filter: first page query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT a.id, a.title, a.body, a.author_id, a.created_at
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE au.name ILIKE 'Benchmark Tail 0700'
ORDER BY a.created_at DESC
LIMIT 10 OFFSET 0;

\echo 'Keyword query: total-count query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT COUNT(*)
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE a.search_vector @@ websearch_to_tsquery('simple', 'energi terbarukan');

\echo 'Keyword query: first page query'
EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)
SELECT a.id, a.title, a.body, a.author_id, a.created_at
FROM articles a
JOIN authors au ON a.author_id = au.id
WHERE a.search_vector @@ websearch_to_tsquery('simple', 'energi terbarukan')
ORDER BY a.created_at DESC
LIMIT 10 OFFSET 0;
