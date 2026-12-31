-- +goose Up

-- Dated company rates for products. Rows are only ever added.
CREATE TABLE product_rates (
    id             uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid          NOT NULL,
    product_id     uuid          NOT NULL,
    effective_from date          NOT NULL,
    amount         numeric(16,6) NOT NULL CHECK (amount > 0),
    per            text          NOT NULL CHECK (per IN ('piece', 'pack')),
    cash_off       numeric(16,6) NOT NULL DEFAULT 0 CHECK (cash_off >= 0),
    buy_qty        integer       NOT NULL DEFAULT 0 CHECK (buy_qty >= 0),
    free_qty       integer       NOT NULL DEFAULT 0 CHECK (free_qty >= 0),
    shop_price     numeric(16,6) CHECK (shop_price >= 0),
    created_by     uuid          NOT NULL REFERENCES users (id),
    created_at     timestamptz   NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)
);
CREATE INDEX product_rates_tenant ON product_rates (tenant_id, id);
ALTER TABLE product_rates ENABLE ROW LEVEL SECURITY;
CREATE POLICY product_rates_tenant ON product_rates TO distributor_app
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT ON product_rates TO distributor_app;

-- +goose Down
DROP TABLE product_rates;
