-- +goose Up
CREATE TABLE sys_dict_type (
    id BIGINT PRIMARY KEY,
    type_key VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    name_i18n TEXT,
    remark VARCHAR(255) NOT NULL DEFAULT '',
    status VARCHAR(1) NOT NULL DEFAULT 'Y',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_dict_type_type_key ON sys_dict_type (type_key);
CREATE INDEX idx_sys_dict_type_deleted_at ON sys_dict_type (deleted_at);

CREATE TABLE sys_dict_item (
    id BIGINT PRIMARY KEY,
    dict_type VARCHAR(64) NOT NULL,
    label VARCHAR(64) NOT NULL,
    label_i18n TEXT,
    item_value VARCHAR(64) NOT NULL,
    sort INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(1) NOT NULL DEFAULT 'Y',
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_dict_item_dict_type ON sys_dict_item (dict_type);
CREATE INDEX idx_sys_dict_item_deleted_at ON sys_dict_item (deleted_at);

CREATE TABLE sys_config (
    id BIGINT PRIMARY KEY,
    config_key VARCHAR(128) NOT NULL,
    config_value TEXT NOT NULL,
    value_type VARCHAR(16) NOT NULL DEFAULT 'string',
    client_visible VARCHAR(1) NOT NULL DEFAULT 'N',
    name VARCHAR(128) NOT NULL DEFAULT '',
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL
);
CREATE INDEX idx_sys_config_config_key ON sys_config (config_key);
CREATE INDEX idx_sys_config_deleted_at ON sys_config (deleted_at);

-- +goose Down
DROP TABLE sys_config;
DROP TABLE sys_dict_item;
DROP TABLE sys_dict_type;
