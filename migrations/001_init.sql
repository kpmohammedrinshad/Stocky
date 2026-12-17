
CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone_number VARCHAR(20) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE reward_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    stock_symbol VARCHAR(20) NOT NULL,
    quantity NUMERIC(18,6) NOT NULL CHECK (quantity > 0),
    reward_reason VARCHAR(50) NOT NULL,
    idempotency_key UUID NOT NULL UNIQUE,
    rewarded_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    stock_price_inr NUMERIC(18,4) NOT NULL CHECK (stock_price_inr > 0)
);

CREATE TABLE ledger_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_name VARCHAR(100) NOT NULL,
    account_type VARCHAR(20) NOT NULL,
    asset_type VARCHAR(10) NOT NULL,
    stock_symbol VARCHAR(20),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_id BIGINT REFERENCES users(id),
    CHECK (account_type IN ('ASSET', 'EXPENSE', 'LIABILITY')),
    CHECK (asset_type IN ('INR', 'STOCK'))
);

CREATE UNIQUE INDEX unique_user_stock_holdings
ON ledger_accounts (user_id, stock_symbol)
WHERE user_id IS NOT NULL
  AND stock_symbol IS NOT NULL
  AND account_type = 'LIABILITY'
  AND asset_type = 'STOCK';

CREATE TABLE ledger_transactions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_type VARCHAR(50) NOT NULL,
    reward_event_id BIGINT REFERENCES reward_events(id),
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (
        transaction_type IN (
            'STOCK_PURCHASE',
            'FEE_PAYMENT',
            'REWARD_ALLOCATION'
        )
    )
);

CREATE TABLE ledger_entries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_id BIGINT NOT NULL REFERENCES ledger_transactions(id),
    account_id BIGINT NOT NULL REFERENCES ledger_accounts(id),
    entry_type VARCHAR(10) NOT NULL,
    amount_inr NUMERIC(18,4),
    stock_quantity NUMERIC(18,6),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    CHECK (
        (
            amount_inr IS NOT NULL
            AND amount_inr > 0
            AND stock_quantity IS NULL
        )
        OR
        (
            stock_quantity IS NOT NULL
            AND stock_quantity > 0
            AND amount_inr IS NULL
        )
    )
);

CREATE INDEX idx_reward_events_user_rewarded_at
ON reward_events (user_id, rewarded_at DESC);

CREATE INDEX idx_ledger_entries_account_id
ON ledger_entries (account_id);

CREATE INDEX idx_ledger_entries_transaction_id
ON ledger_entries (transaction_id);

CREATE TABLE stock_prices (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    stock_symbol VARCHAR(20) NOT NULL,
    price_inr NUMERIC(18,4) NOT NULL CHECK (price_inr > 0),
    fetched_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_stock_prices_symbol_latest
ON stock_prices (stock_symbol, fetched_at DESC, id DESC);
