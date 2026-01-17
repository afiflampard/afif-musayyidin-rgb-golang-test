
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts_rating (
	id UUID PRIMARY KEY,
	gift_id UUID NOT NULL,
    user_id UUID NOT NULL,
    rating DOUBLE PRECISION DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (gift_id) REFERENCES gifts(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_gifts_rating_gift_id ON gifts_rating(gift_id);

CREATE INDEX idx_gifts_rating_user_id ON gifts_rating(user_id);

CREATE INDEX idx_gifts_rating_rating ON gifts_rating(rating);

CREATE INDEX idx_gifts_rating_created_at ON gifts_rating(created_at);

CREATE INDEX idx_gifts_rating_gift_rating ON gifts_rating(gift_id, rating);


-- +migrate Down
DROP INDEX idx_gifts_rating_gift_id;
DROP INDEX idx_gifts_rating_user_id;
DROP INDEX idx_gifts_rating_rating;
DROP INDEX idx_gifts_rating_created_at;
DROP INDEX idx_gifts_rating_gift_rating;
DROP TABLE IF EXISTS gifts_rating;
