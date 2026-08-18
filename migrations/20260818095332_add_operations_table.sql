-- +goose Up
CREATE TYPE wallet_operation_type AS ENUM ('deposit', 'withdraw');

CREATE TABLE wallet_operations (
    id BIGSERIAL PRIMARY KEY,
    wallet_id uuid NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    operation_type wallet_operation_type NOT NULL,
    amount NUMERIC (12, 4) DEFAULT 0 CHECK ( amount >= 0 ),
    created_at timestamptz DEFAULT now()
);

CREATE INDEX idx_wallet_operations_operation_type ON wallet_operations(operation_type);
CREATE INDEX idx_wallet_operations_wallet_id ON wallet_operations(wallet_id);
CREATE INDEX idx_wallet_operations_wallet_id_operation_type ON wallet_operations(wallet_id, operation_type);

-- +goose Down
DROP TABLE wallet_operations;
