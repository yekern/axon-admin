-- +goose Up
CREATE TABLE admin_user_totp (
	user_id BIGINT PRIMARY KEY,
	secret_enc VARCHAR(1024) NOT NULL,
	activated_at BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL
);

CREATE TABLE admin_user_totp_recovery (
	id BIGINT PRIMARY KEY,
	user_id BIGINT NOT NULL,
	code_hash VARCHAR(64) NOT NULL,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_admin_totp_recovery_user ON admin_user_totp_recovery (user_id);
CREATE INDEX idx_admin_totp_recovery_deleted_at ON admin_user_totp_recovery (deleted_at);

CREATE TABLE admin_user_trusted_device (
	id BIGINT PRIMARY KEY,
	user_id BIGINT NOT NULL,
	token_hash VARCHAR(64) NOT NULL,
	label VARCHAR(128) NOT NULL DEFAULT '',
	last_ip VARCHAR(64) NOT NULL DEFAULT '',
	last_seen_at BIGINT NOT NULL DEFAULT 0,
	expires_at BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE UNIQUE INDEX idx_admin_trusted_device_token ON admin_user_trusted_device (token_hash);
CREATE INDEX idx_admin_trusted_device_user ON admin_user_trusted_device (user_id);
CREATE INDEX idx_admin_trusted_device_deleted_at ON admin_user_trusted_device (deleted_at);

-- +goose Down
DROP TABLE admin_user_trusted_device;
DROP TABLE admin_user_totp_recovery;
DROP TABLE admin_user_totp;
