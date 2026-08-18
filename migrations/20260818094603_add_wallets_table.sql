-- +goose Up
CREATE TABLE wallets (
    id uuid PRIMARY KEY,
    user_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    balance NUMERIC (12, 4) DEFAULT 0 CHECK ( balance >= 0 ),
    updated_at timestamptz DEFAULT NOW(),
    created_at timestamptz DEFAULT NOW()
);

CREATE INDEX idx_wallets_user_id ON wallets(user_id);

-- +goose Down
DROP TABLE wallets;
