-- +goose Up
ALTER TABLE admin_user ADD COLUMN expires_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE admin_role ADD COLUMN data_scope VARCHAR(32) NOT NULL DEFAULT 'all';

CREATE TABLE admin_dept (
    id BIGINT PRIMARY KEY,
    parent_id BIGINT NOT NULL DEFAULT 0,
    name VARCHAR(64) NOT NULL,
    leader_id BIGINT NOT NULL DEFAULT 0,
    sort INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(1) NOT NULL DEFAULT 'Y',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_admin_dept_parent ON admin_dept (parent_id);
CREATE INDEX idx_admin_dept_deleted_at ON admin_dept (deleted_at);

CREATE TABLE admin_post (
    id BIGINT PRIMARY KEY,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    sort INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(1) NOT NULL DEFAULT 'Y',
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL
);
CREATE UNIQUE INDEX idx_admin_post_code ON admin_post (code);
CREATE INDEX idx_admin_post_deleted_at ON admin_post (deleted_at);

CREATE TABLE admin_role_dept (
    role_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, dept_id)
);
CREATE INDEX idx_admin_role_dept_dept ON admin_role_dept (dept_id);

CREATE TABLE admin_user_dept (
    user_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL,
    sort INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, dept_id)
);
CREATE INDEX idx_admin_user_dept_dept ON admin_user_dept (dept_id);

CREATE TABLE admin_user_post (
    user_id BIGINT NOT NULL,
    post_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, post_id)
);
CREATE INDEX idx_admin_user_post_post ON admin_user_post (post_id);

CREATE TABLE admin_user_extra_permission (
    user_id BIGINT NOT NULL,
    menu_id BIGINT NOT NULL,
    expires_at BIGINT NOT NULL DEFAULT 0,
    reason VARCHAR(255) NOT NULL DEFAULT '',
    created_by BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, menu_id)
);

-- +goose Down
DROP TABLE admin_user_extra_permission;
DROP TABLE admin_user_post;
DROP TABLE admin_user_dept;
DROP TABLE admin_role_dept;
DROP TABLE admin_post;
DROP TABLE admin_dept;
ALTER TABLE admin_role DROP COLUMN data_scope;
ALTER TABLE admin_user DROP COLUMN expires_at;
