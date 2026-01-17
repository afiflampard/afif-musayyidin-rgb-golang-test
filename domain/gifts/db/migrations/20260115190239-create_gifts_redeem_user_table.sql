
-- +migrate Up
CREATE TABLE IF NOT EXISTS gifts_redeem_user (
	id UUID PRIMARY KEY,
	gift_id UUID NOT NULL,
    user_id UUID NOT NULL,
    gift_code VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (gift_id) REFERENCES gifts(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT gift_id_user_id_gift_code_unique UNIQUE (gift_id, user_id, gift_code)
);

CREATE INDEX idx_gifts_redeem_user_gift_id ON gifts_redeem_user(gift_id);
CREATE INDEX idx_gifts_redeem_user_user_id ON gifts_redeem_user(user_id);
CREATE INDEX idx_gifts_redeem_user_gift_code ON gifts_redeem_user(gift_code);
-- +migrate Down
DROP INDEX idx_gifts_redeem_user_gift_id;
DROP INDEX idx_gifts_redeem_user_user_id;
DROP INDEX idx_gifts_redeem_user_gift_code;
DROP TABLE IF EXISTS gifts_redeem_user;

