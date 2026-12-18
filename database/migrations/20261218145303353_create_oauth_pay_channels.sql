-- +goose Up
CREATE TABLE sys_oauth_channel (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	driver VARCHAR(16) NOT NULL,
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	app_id VARCHAR(128) NOT NULL DEFAULT '',
	app_secret VARCHAR(1024) NOT NULL DEFAULT '',
	private_key TEXT,
	extra_json TEXT,
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_sys_oauth_channel_driver ON sys_oauth_channel (driver);
CREATE INDEX idx_sys_oauth_channel_deleted_at ON sys_oauth_channel (deleted_at);

CREATE TABLE sys_pay_channel (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	driver VARCHAR(16) NOT NULL,
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	app_id VARCHAR(128) NOT NULL DEFAULT '',
	mch_id VARCHAR(128) NOT NULL DEFAULT '',
	api_v3_key VARCHAR(1024) NOT NULL DEFAULT '',
	merchant_serial_no VARCHAR(128) NOT NULL DEFAULT '',
	merchant_private_key TEXT,
	app_private_key TEXT,
	alipay_public_key TEXT,
	gateway VARCHAR(512) NOT NULL DEFAULT '',
	notify_url VARCHAR(512) NOT NULL DEFAULT '',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_sys_pay_channel_driver ON sys_pay_channel (driver);
CREATE INDEX idx_sys_pay_channel_deleted_at ON sys_pay_channel (deleted_at);

-- +goose Down
DROP TABLE sys_pay_channel;
DROP TABLE sys_oauth_channel;
