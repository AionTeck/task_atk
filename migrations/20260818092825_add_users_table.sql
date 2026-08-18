-- +goose Up
CREATE TABLE users (
                       id         SERIAL PRIMARY KEY,
                       email      VARCHAR(255) UNIQUE NOT NULL,
                       password   VARCHAR(255) NOT NULL,
                       deleted_at timestamptz DEFAULT NULL,
                       created_at timestamptz DEFAULT NOW()
);

-- +goose Down
DROP TABLE users;