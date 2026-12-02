BEGIN;

INSERT INTO authors (id, name)
SELECT
    'benchmark-author-large',
    'Benchmark Large Author'
UNION ALL
SELECT
    'benchmark-author-tail-' || lpad(author_number::text, 4, '0'),
    CASE
        WHEN author_number <= 4 THEN 'Benchmark Shared Name'
        ELSE 'Benchmark Tail ' || lpad(author_number::text, 4, '0')
    END
FROM generate_series(1, 700) AS seeded_authors(author_number)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name;

WITH generated AS (
    SELECT
        article_number,
        CASE
            WHEN article_number <= 300000 THEN 'benchmark-author-large'
            ELSE 'benchmark-author-tail-' ||
                lpad((((article_number - 300001) % 700) + 1)::text, 4, '0')
        END AS author_id,
        CASE
            WHEN article_number % 10 = 0 THEN
                'Article ' || article_number || ': energi terbarukan'
            WHEN article_number % 2 = 0 THEN
                'Catatan daerah ' || article_number
            ELSE
                'Regional report ' || article_number
        END AS title,
        CASE
            WHEN article_number % 2 = 0 THEN
                'Pemerintah daerah membahas layanan publik dan pertumbuhan ekonomi. ' ||
                'Local communities discuss public services and economic growth. '
            ELSE
                'Warga dan peneliti membahas pendidikan serta inovasi. ' ||
                'Residents and researchers discuss education and innovation. '
        END ||
        CASE
            WHEN article_number % 10 = 0 THEN
                'Energi terbarukan mendukung ketahanan listrik. ' ||
                'Renewable energy supports a reliable power supply. '
            ELSE
                'Program ini mengukur hasil dan dampak bagi masyarakat. ' ||
                'The program measures outcomes and its impact on people. '
        END ||
        'Record ' || article_number || ' contains Indonesian and English text.' AS body,
        TIMESTAMPTZ '2024-01-01 00:00:00+00'
            + (((article_number::bigint * 7919) % 1095)) * INTERVAL '1 day'
            + (((article_number::bigint * 104729) % 86400)) * INTERVAL '1 second' AS created_at
    FROM generate_series(1, 1000000) AS generated_articles(article_number)
)
INSERT INTO articles (id, author_id, title, body, created_at)
SELECT
    'benchmark-article-' || lpad(article_number::text, 7, '0'),
    author_id,
    title,
    body,
    created_at
FROM generated
ON CONFLICT (id) DO NOTHING;

ANALYZE authors;
ANALYZE articles;

COMMIT;

SELECT
    count(*) AS seeded_articles,
    count(*) FILTER (WHERE author_id = 'benchmark-author-large') AS large_author_articles,
    count(*) FILTER (
        WHERE author_id LIKE 'benchmark-author-tail-%'
    ) AS long_tail_articles
FROM articles
WHERE id LIKE 'benchmark-article-%';

SELECT
    count(*) AS shared_name_authors
FROM authors
WHERE id LIKE 'benchmark-author-tail-%'
  AND name = 'Benchmark Shared Name';
