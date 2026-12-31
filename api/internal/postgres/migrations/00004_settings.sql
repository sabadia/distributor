-- +goose Up

-- Dated changes to business rules. Rows are only ever added.
CREATE TABLE setting_changes (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    key            text        NOT NULL CHECK (key <> ''),
    level          text        NOT NULL CHECK (level IN ('tenant', 'company', 'product', 'route', 'staff')),
    scope_id       uuid,
    value          text        NOT NULL,
    effective_from date        NOT NULL,
    created_by     uuid        NOT NULL REFERENCES users (id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK ((level = 'tenant') = (scope_id IS NULL))
);
CREATE INDEX setting_changes_tenant ON setting_changes (tenant_id, id);
ALTER TABLE setting_changes ENABLE ROW LEVEL SECURITY;
CREATE POLICY setting_changes_tenant ON setting_changes TO distributor_app
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT ON setting_changes TO distributor_app;

-- +goose Down
DROP TABLE setting_changes;
