-- +goose Up
CREATE TABLE admin_audit_log (
	id BIGINT PRIMARY KEY,
	module VARCHAR(64) NOT NULL DEFAULT '',
	action VARCHAR(128) NOT NULL DEFAULT '',
	method VARCHAR(16) NOT NULL DEFAULT '',
	path VARCHAR(255) NOT NULL DEFAULT '',
	user_id VARCHAR(64) NOT NULL DEFAULT '',
	username VARCHAR(64) NOT NULL DEFAULT '',
	guard VARCHAR(32) NOT NULL DEFAULT '',
	ip VARCHAR(64) NOT NULL DEFAULT '',
	ip_region VARCHAR(64) NOT NULL DEFAULT '',
	user_agent VARCHAR(512) NOT NULL DEFAULT '',
	browser VARCHAR(64) NOT NULL DEFAULT '',
	os VARCHAR(64) NOT NULL DEFAULT '',
	req_body TEXT,
	resp_body TEXT,
	resp_code INTEGER NOT NULL DEFAULT 0,
	success VARCHAR(1) NOT NULL DEFAULT 'Y',
	cost_ms BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_admin_audit_log_module ON admin_audit_log (module);
CREATE INDEX idx_admin_audit_log_created_at ON admin_audit_log (created_at);
CREATE INDEX idx_admin_audit_log_username ON admin_audit_log (username);
CREATE INDEX idx_admin_audit_log_path ON admin_audit_log (path);
CREATE INDEX idx_admin_audit_log_deleted_at ON admin_audit_log (deleted_at);

CREATE TABLE sys_notify (
	id BIGINT PRIMARY KEY,
	title VARCHAR(200) NOT NULL,
	content TEXT,
	level VARCHAR(16) NOT NULL DEFAULT 'info',
	module VARCHAR(64) NOT NULL DEFAULT '',
	link VARCHAR(255) NOT NULL DEFAULT '',
	created_by VARCHAR(64) NOT NULL DEFAULT '',
	created_by_id BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_notify_created_at ON sys_notify (created_at);
CREATE INDEX idx_sys_notify_deleted_at ON sys_notify (deleted_at);

CREATE TABLE sys_notify_read (
	user_id BIGINT NOT NULL,
	notify_id BIGINT NOT NULL,
	read_at TIMESTAMP NOT NULL,
	PRIMARY KEY (user_id, notify_id)
);
CREATE INDEX idx_sys_notify_read_notify ON sys_notify_read (notify_id);

-- +goose Down
DROP TABLE sys_notify_read;
DROP TABLE sys_notify;
DROP TABLE admin_audit_log;
