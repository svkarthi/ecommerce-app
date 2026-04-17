CREATE TABLE orders (
    id               UUID           PRIMARY KEY,
    user_id          UUID           NOT NULL,
    total_amount     NUMERIC(12, 2) NOT NULL CHECK (total_amount >= 0),
    status           TEXT           NOT NULL DEFAULT 'created'
                                    CHECK (status IN ('created','confirmed','failed','shipped','completed','cancelled')),
    shipping_address JSONB          NOT NULL DEFAULT '{}',
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
    id         UUID           PRIMARY KEY,
    order_id   UUID           NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID           NOT NULL,
    name       TEXT           NOT NULL,
    price      NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    quantity   INT            NOT NULL CHECK (quantity > 0),
    subtotal   NUMERIC(12, 2) NOT NULL CHECK (subtotal >= 0)
);

CREATE INDEX idx_orders_user_id  ON orders (user_id);
CREATE INDEX idx_orders_status   ON orders (status);
CREATE INDEX idx_order_items_order_id ON order_items (order_id);
