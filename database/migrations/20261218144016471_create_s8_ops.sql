-- +goose Up
CREATE TABLE admin_cron_task (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	expression VARCHAR(64) NOT NULL,
	executor VARCHAR(16) NOT NULL DEFAULT 'http',
	action VARCHAR(128) NOT NULL DEFAULT '',
	target_url VARCHAR(500) NOT NULL DEFAULT '',
	method VARCHAR(16) NOT NULL DEFAULT 'GET',
	headers TEXT,
	body TEXT,
	timeout INTEGER NOT NULL DEFAULT 30,
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	last_run_at BIGINT NOT NULL DEFAULT 0,
	last_result VARCHAR(16) NOT NULL DEFAULT '',
	last_error VARCHAR(512) NOT NULL DEFAULT '',
	next_run_at BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_admin_cron_task_name ON admin_cron_task (name);
CREATE INDEX idx_admin_cron_task_due ON admin_cron_task (status, next_run_at);
CREATE INDEX idx_admin_cron_task_deleted_at ON admin_cron_task (deleted_at);

CREATE TABLE admin_cron_log (
	id BIGINT PRIMARY KEY,
	task_id BIGINT NOT NULL DEFAULT 0,
	task_name VARCHAR(64) NOT NULL DEFAULT '',
	trace_id VARCHAR(64) NOT NULL DEFAULT '',
	trigger_type VARCHAR(16) NOT NULL DEFAULT 'schedule',
	status VARCHAR(16) NOT NULL DEFAULT '',
	http_code INTEGER NOT NULL DEFAULT 0,
	error VARCHAR(1024) NOT NULL DEFAULT '',
	cost_ms BIGINT NOT NULL DEFAULT 0,
	started_at BIGINT NOT NULL DEFAULT 0,
	finished_at BIGINT NOT NULL DEFAULT 0,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_admin_cron_log_task ON admin_cron_log (task_id);
CREATE INDEX idx_admin_cron_log_status ON admin_cron_log (status);
CREATE INDEX idx_admin_cron_log_started ON admin_cron_log (started_at);

CREATE TABLE sys_email_channel (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	provider VARCHAR(16) NOT NULL DEFAULT 'smtp',
	host VARCHAR(255) NOT NULL DEFAULT '',
	port INTEGER NOT NULL DEFAULT 465,
	username VARCHAR(255) NOT NULL DEFAULT '',
	password VARCHAR(1024) NOT NULL DEFAULT '',
	encryption VARCHAR(16) NOT NULL DEFAULT 'ssl',
	from_name VARCHAR(128) NOT NULL DEFAULT '',
	from_email VARCHAR(255) NOT NULL DEFAULT '',
	is_default VARCHAR(1) NOT NULL DEFAULT 'N',
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_email_channel_name ON sys_email_channel (name);
CREATE INDEX idx_sys_email_channel_deleted_at ON sys_email_channel (deleted_at);

CREATE TABLE sys_email_template (
	id BIGINT PRIMARY KEY,
	scene VARCHAR(64) NOT NULL,
	scene_name VARCHAR(128) NOT NULL DEFAULT '',
	subject VARCHAR(255) NOT NULL DEFAULT '',
	content LONGTEXT,
	params_json TEXT,
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_email_template_scene ON sys_email_template (scene);
CREATE INDEX idx_sys_email_template_deleted_at ON sys_email_template (deleted_at);

CREATE TABLE sys_email_log (
	id BIGINT PRIMARY KEY,
	channel_id BIGINT NOT NULL DEFAULT 0,
	channel_name VARCHAR(64) NOT NULL DEFAULT '',
	provider VARCHAR(16) NOT NULL DEFAULT '',
	scene VARCHAR(64) NOT NULL DEFAULT '',
	to_email VARCHAR(255) NOT NULL DEFAULT '',
	from_email VARCHAR(255) NOT NULL DEFAULT '',
	subject VARCHAR(255) NOT NULL DEFAULT '',
	template_id BIGINT NOT NULL DEFAULT 0,
	params_json TEXT,
	success VARCHAR(1) NOT NULL DEFAULT 'N',
	message_id VARCHAR(128) NOT NULL DEFAULT '',
	error_msg VARCHAR(1024) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_email_log_channel ON sys_email_log (channel_id);
CREATE INDEX idx_sys_email_log_created ON sys_email_log (created_at);

CREATE TABLE sys_sms_channel (
	id BIGINT PRIMARY KEY,
	name VARCHAR(64) NOT NULL,
	provider VARCHAR(16) NOT NULL DEFAULT 'aliyun',
	app_id VARCHAR(64) NOT NULL DEFAULT '',
	access_key VARCHAR(255) NOT NULL DEFAULT '',
	secret_key VARCHAR(1024) NOT NULL DEFAULT '',
	sign_name VARCHAR(64) NOT NULL DEFAULT '',
	is_default VARCHAR(1) NOT NULL DEFAULT 'N',
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_sms_channel_name ON sys_sms_channel (name);
CREATE INDEX idx_sys_sms_channel_deleted_at ON sys_sms_channel (deleted_at);

CREATE TABLE sys_sms_template (
	id BIGINT PRIMARY KEY,
	channel_id BIGINT NOT NULL DEFAULT 0,
	scene VARCHAR(64) NOT NULL,
	scene_name VARCHAR(128) NOT NULL DEFAULT '',
	template_id VARCHAR(128) NOT NULL DEFAULT '',
	content TEXT,
	params_json TEXT,
	status VARCHAR(1) NOT NULL DEFAULT 'Y',
	remark VARCHAR(255) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_sms_template_channel ON sys_sms_template (channel_id);
CREATE INDEX idx_sys_sms_template_scene ON sys_sms_template (scene);
CREATE INDEX idx_sys_sms_template_deleted_at ON sys_sms_template (deleted_at);

CREATE TABLE sys_sms_log (
	id BIGINT PRIMARY KEY,
	channel_id BIGINT NOT NULL DEFAULT 0,
	channel_name VARCHAR(64) NOT NULL DEFAULT '',
	provider VARCHAR(16) NOT NULL DEFAULT '',
	scene VARCHAR(64) NOT NULL DEFAULT '',
	phone VARCHAR(32) NOT NULL DEFAULT '',
	template_id VARCHAR(128) NOT NULL DEFAULT '',
	params_json TEXT,
	success VARCHAR(1) NOT NULL DEFAULT 'N',
	message_id VARCHAR(128) NOT NULL DEFAULT '',
	error_msg VARCHAR(1024) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_sms_log_channel ON sys_sms_log (channel_id);
CREATE INDEX idx_sys_sms_log_created ON sys_sms_log (created_at);

-- +goose Down
DROP TABLE sys_sms_log;
DROP TABLE sys_sms_template;
DROP TABLE sys_sms_channel;
DROP TABLE sys_email_log;
DROP TABLE sys_email_template;
DROP TABLE sys_email_channel;
DROP TABLE admin_cron_log;
DROP TABLE admin_cron_task;
