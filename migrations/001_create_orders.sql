
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    customer_id UUID NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'CREATED',

    total_amount NUMERIC(18, 2) NOT NULL,

    currency CHAR(3) NOT NULL DEFAULT 'IDR',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_orders_status
        CHECK (status IN ('CREATED', 'CANCELLED')),

    CONSTRAINT chk_orders_total_amount
        CHECK (total_amount >= 0)
);

CREATE INDEX idx_orders_customer_created
    ON orders (customer_id, created_at DESC);

CREATE INDEX idx_orders_status
    ON orders (status);
