
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts_history_buy (
	id UUID PRIMARY KEY,
	user_id UUID NOT NULL,
    gift_id UUID NOT NULL,
    total_buy INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (gift_id) REFERENCES gifts(id)
);

-- +migrate Down
DROP TABLE IF EXISTS gifts_history_buy;
