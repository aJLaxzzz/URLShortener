CREATE TABLE IF NOT EXISTS urls (
    original_url TEXT UNIQUE NOT NULL,
    short_url VARCHAR(10) PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_short_url ON urls(short_url);
CREATE INDEX IF NOT EXISTS idx_created_at ON urls(created_at);
