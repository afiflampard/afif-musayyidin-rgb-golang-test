
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts_code (
	id UUID PRIMARY KEY,
	gift_id UUID NOT NULL,
    code VARCHAR(255) NOT NULL,
    expired_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (gift_id) REFERENCES gifts(id)
);
CREATE INDEX idx_gifts_code_gift_id ON gifts_code(gift_id);
CREATE INDEX idx_gifts_code_code ON gifts_code(code);
-- +migrate Down
DROP TABLE IF EXISTS gifts_code;

