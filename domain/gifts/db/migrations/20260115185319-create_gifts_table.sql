
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts (
	id UUID PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
    image_url VARCHAR(255) NOT NULL,
    description TEXT,
    price INTEGER NOT NULL,
    rating DOUBLE PRECISION DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_gifts_name ON gifts(name);
CREATE INDEX idx_gifts_rating ON gifts(rating);
CREATE INDEX idx_gifts_created_at ON gifts(created_at);

-- +migrate Down
DROP INDEX idx_gifts_name;
DROP INDEX idx_gifts_rating;
DROP INDEX idx_gifts_created_at;
DROP TABLE IF EXISTS gifts;
