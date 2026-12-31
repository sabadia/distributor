-- +goose Up

-- The journal and stock movements are only ever added to.
CREATE TABLE journal_entries (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    entry_date date        NOT NULL,
    kind       text        NOT NULL,
    company_id uuid,
    reference  text        NOT NULL DEFAULT '',
    memo       text        NOT NULL DEFAULT '',
    reverses   uuid        UNIQUE,
    created_by uuid        NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies (tenant_id, id),
    FOREIGN KEY (tenant_id, reverses) REFERENCES journal_entries (tenant_id, id)
);

CREATE TABLE journal_lines (
    id         uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid          NOT NULL,
    entry_id   uuid          NOT NULL,
    account    text          NOT NULL CHECK (account <> ''),
    company_id uuid,
    amount     numeric(18,4) NOT NULL CHECK (amount <> 0),
    FOREIGN KEY (tenant_id, entry_id) REFERENCES journal_entries (tenant_id, id),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies (tenant_id, id)
);
CREATE INDEX journal_lines_entry ON journal_lines (tenant_id, entry_id);
CREATE INDEX journal_lines_company ON journal_lines (tenant_id, company_id) WHERE company_id IS NOT NULL;

CREATE TABLE stock_movements (
    id         uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid          NOT NULL,
    entry_id   uuid          NOT NULL,
    product_id uuid          NOT NULL,
    godown_id  uuid          NOT NULL,
    bucket     text          NOT NULL CHECK (bucket IN ('saleable', 'damaged')),
    quantity   integer       NOT NULL CHECK (quantity <> 0),
    cost       numeric(18,4) NOT NULL,
    FOREIGN KEY (tenant_id, entry_id) REFERENCES journal_entries (tenant_id, id),
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
    FOREIGN KEY (tenant_id, godown_id) REFERENCES godowns (tenant_id, id)
);
CREATE INDEX stock_movements_product ON stock_movements (tenant_id, product_id);
CREATE INDEX stock_movements_entry ON stock_movements (tenant_id, entry_id);

-- Debits and credits of an entry must cancel by the end of the transaction.
-- +goose StatementBegin
CREATE FUNCTION check_entry_balances() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (SELECT sum(amount) FROM journal_lines WHERE entry_id = NEW.entry_id) <> 0 THEN
        RAISE EXCEPTION 'journal entry % does not balance', NEW.entry_id USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER journal_balances AFTER INSERT ON journal_lines
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_entry_balances();

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['journal_entries', 'journal_lines', 'stock_movements'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO distributor_app USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id())', t || '_tenant', t);
        EXECUTE format('GRANT SELECT, INSERT ON %I TO distributor_app', t);
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE stock_movements, journal_lines, journal_entries;
DROP FUNCTION check_entry_balances;
