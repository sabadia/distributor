-- +goose Up

-- Every foreign key includes tenant_id: constraint checks bypass row security,
-- so a key on id alone would let one tenant point at another's row.
CREATE TABLE companies (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL REFERENCES tenants (id),
    name      text    NOT NULL CHECK (name <> ''),
    active    boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX companies_name ON companies (tenant_id, lower(name));

CREATE TABLE brands (
    id         uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid    NOT NULL,
    company_id uuid    NOT NULL,
    name       text    NOT NULL CHECK (name <> ''),
    active     boolean NOT NULL DEFAULT true,
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies (tenant_id, id),
    UNIQUE (tenant_id, company_id, id)
);
CREATE UNIQUE INDEX brands_name ON brands (tenant_id, company_id, lower(name));

CREATE TABLE product_groups (LIKE brands INCLUDING DEFAULTS INCLUDING CONSTRAINTS INCLUDING INDEXES);
ALTER TABLE product_groups ADD FOREIGN KEY (tenant_id, company_id) REFERENCES companies (tenant_id, id);
CREATE UNIQUE INDEX product_groups_name ON product_groups (tenant_id, company_id, lower(name));

CREATE TABLE products (
    id           uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid          NOT NULL,
    company_id   uuid          NOT NULL,
    brand_id     uuid,
    group_id     uuid,
    code         text          NOT NULL DEFAULT '',
    name         text          NOT NULL CHECK (name <> ''),
    name_bn      text          NOT NULL DEFAULT '',
    pack_name    text          NOT NULL CHECK (pack_name <> ''),
    pack_size    integer       NOT NULL CHECK (pack_size >= 1),
    weight_grams numeric(12,3),
    active       boolean       NOT NULL DEFAULT true,
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies (tenant_id, id),
    FOREIGN KEY (tenant_id, company_id, brand_id) REFERENCES brands (tenant_id, company_id, id),
    FOREIGN KEY (tenant_id, company_id, group_id) REFERENCES product_groups (tenant_id, company_id, id),
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX products_name ON products (tenant_id, company_id, lower(name));
CREATE UNIQUE INDEX products_code ON products (tenant_id, company_id, lower(code)) WHERE code <> '';

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['companies', 'brands', 'product_groups', 'products'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO distributor_app USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id())', t || '_tenant', t);
        -- No DELETE: records are made inactive.
        EXECUTE format('GRANT SELECT, INSERT, UPDATE ON %I TO distributor_app', t);
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE products, product_groups, brands, companies;
