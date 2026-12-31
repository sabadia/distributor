-- +goose Up

CREATE TABLE schemes (
    id           uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid          NOT NULL,
    product_id   uuid          NOT NULL,
    name         text          NOT NULL CHECK (name <> ''),
    min_quantity integer       NOT NULL CHECK (min_quantity >= 1),
    unit_price   numeric(16,6) CHECK (unit_price >= 0),
    cash_off     numeric(16,6) CHECK (cash_off >= 0),
    funded_by    text          NOT NULL CHECK (funded_by IN ('company', 'distributor')),
    starts_on    date          NOT NULL,
    ends_on      date          NOT NULL,
    created_by   uuid          NOT NULL REFERENCES users (id),
    created_at   timestamptz   NOT NULL DEFAULT now(),
    CHECK ((unit_price IS NULL) <> (cash_off IS NULL)),
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)
);
ALTER TABLE schemes ENABLE ROW LEVEL SECURITY;
CREATE POLICY schemes_tenant ON schemes TO distributor_app
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());
-- Only the end date of a saved offer can change.
GRANT SELECT, INSERT, UPDATE (ends_on) ON schemes TO distributor_app;

-- +goose Down
DROP TABLE schemes;
