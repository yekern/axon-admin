-- +goose Up
CREATE TABLE sys_storage_channel (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	driver VARCHAR(16) NOT NULL,
	base_url VARCHAR(512) NOT NULL DEFAULT '',
	endpoint VARCHAR(512) NOT NULL DEFAULT '',
	region VARCHAR(64) NOT NULL DEFAULT '',
	access_key VARCHAR(128) NOT NULL DEFAULT '',
	secret_key VARCHAR(1024) NOT NULL DEFAULT '',
	bucket VARCHAR(128) NOT NULL DEFAULT '',
	private_bucket BOOLEAN NOT NULL DEFAULT FALSE,
	is_default VARCHAR(1) NOT NULL DEFAULT 'N',
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_sys_storage_channel_deleted_at ON sys_storage_channel (deleted_at);

ALTER TABLE sys_attachment ADD COLUMN channel_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_sys_attachment_channel ON sys_attachment (channel_id);

-- +goose Down
DROP INDEX idx_sys_attachment_channel ON sys_attachment;
ALTER TABLE sys_attachment DROP COLUMN channel_id;
DROP TABLE sys_storage_channel;
