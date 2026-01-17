
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts_stock (
	id UUID PRIMARY KEY,
	gift_id UUID NOT NULL,
    stock INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (gift_id) REFERENCES gifts(id),
    CONSTRAINT gift_id_unique UNIQUE (gift_id)
);

CREATE INDEX idx_gifts_stock_gift_id ON gifts_stock(gift_id);
-- +migrate Down
DROP TABLE IF EXISTS gifts_stock;
