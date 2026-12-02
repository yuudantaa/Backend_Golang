CREATE TABLE authors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

-- filter author by name
CREATE INDEX idx_authors_name ON authors(name);