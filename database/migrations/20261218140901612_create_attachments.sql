-- +goose Up
CREATE TABLE sys_attachment (
	id CHAR(36) PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	module VARCHAR(100) NOT NULL DEFAULT '',
	storage VARCHAR(32) NOT NULL DEFAULT 'local',
	object_key VARCHAR(512) NOT NULL,
	hash VARCHAR(64) NOT NULL DEFAULT '',
	size BIGINT NOT NULL DEFAULT 0,
	mime_type VARCHAR(32) NOT NULL DEFAULT '',
	visibility VARCHAR(16) NOT NULL DEFAULT 'public',
	source VARCHAR(32) NOT NULL DEFAULT 'admin',
	uploader_id BIGINT NOT NULL DEFAULT 0,
	width INTEGER NOT NULL DEFAULT 0,
	height INTEGER NOT NULL DEFAULT 0,
	thumb_key VARCHAR(512) NOT NULL DEFAULT '',
	preview_key VARCHAR(512) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_sys_attachment_hash_module ON sys_attachment (hash, module);
CREATE INDEX idx_sys_attachment_module ON sys_attachment (module);
CREATE INDEX idx_sys_attachment_deleted_at ON sys_attachment (deleted_at);
CREATE INDEX idx_sys_attachment_created_at ON sys_attachment (created_at);

-- +goose Down
DROP TABLE sys_attachment;
