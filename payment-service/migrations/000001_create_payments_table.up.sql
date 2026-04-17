CREATE TYPE payment_status AS ENUM ('pending', 'success', 'failed');

CREATE TABLE payments (
    id         UUID           PRIMARY KEY,
    order_id   UUID           NOT NULL UNIQUE,
    amount     NUMERIC(12, 2) NOT NULL CHECK (amount > 0),
    status     payment_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_order_id ON payments (order_id);
CREATE INDEX idx_payments_status   ON payments (status);
