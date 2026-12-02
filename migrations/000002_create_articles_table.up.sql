CREATE TABLE articles (
    id TEXT PRIMARY KEY,
    author_id TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    -- Generated column untuk pencarian (Mixed Language: 'simple')
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple', coalesce(title, '') || ' ' || coalesce(body, ''))
    ) STORED,
    CONSTRAINT fk_authors_news FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE
);

-- Index untuk filter author_id
CREATE INDEX idx_articles_author_id ON articles(author_id);

-- Index untuk sorting by newest first
CREATE INDEX idx_articles_created_at_desc ON articles(created_at DESC);

-- Index untuk Full-Text Search
CREATE INDEX idx_articles_search_vector ON articles USING GIN(search_vector);