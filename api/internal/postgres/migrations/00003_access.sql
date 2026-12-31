-- +goose Up

-- A tenant's changes to the platform's role permissions.
CREATE TABLE role_permissions (
    tenant_id  uuid    NOT NULL REFERENCES tenants (id),
    role       text    NOT NULL CHECK (role <> ''),
    permission text    NOT NULL CHECK (permission <> ''),
    allowed    boolean NOT NULL,
    PRIMARY KEY (tenant_id, role, permission)
);
ALTER TABLE role_permissions ENABLE ROW LEVEL SECURITY;
CREATE POLICY role_permissions_tenant ON role_permissions TO distributor_app
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, UPDATE, DELETE ON role_permissions TO distributor_app;

-- +goose Down
DROP TABLE role_permissions;
