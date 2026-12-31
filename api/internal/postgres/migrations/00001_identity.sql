-- +goose Up

-- The role the server runs as. Login roles are members of it; it owns nothing,
-- so row-level security always applies to it.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE distributor_app NOLOGIN;
EXCEPTION
    -- Roles are shared by the cluster: it exists, or another database is creating it now.
    WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION current_tenant_id() RETURNS uuid LANGUAGE sql STABLE AS
$$ SELECT NULLIF(current_setting('app.tenant_id', true), '')::uuid $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION current_user_id() RETURNS uuid LANGUAGE sql STABLE AS
$$ SELECT NULLIF(current_setting('app.user_id', true), '')::uuid $$;
-- +goose StatementEnd

CREATE TABLE tenants (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    name       text        NOT NULL CHECK (name <> ''),
    status     text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- One person, one login, possibly working for several tenants.
CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    phone         text        NOT NULL UNIQUE CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    name          text        NOT NULL CHECK (name <> ''),
    password_hash text        NOT NULL,
    disabled_at   timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    user_id    uuid        NOT NULL REFERENCES users (id),
    role       text        NOT NULL CHECK (role <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, user_id, role)
);
CREATE INDEX memberships_user_id_idx ON memberships (user_id);

ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;

-- A signed-in user sees their own memberships, to choose a tenant.
CREATE POLICY memberships_own ON memberships FOR SELECT TO distributor_app
    USING (user_id = current_user_id());
CREATE POLICY memberships_tenant ON memberships TO distributor_app
    USING (tenant_id = current_tenant_id())
    WITH CHECK (tenant_id = current_tenant_id());

CREATE POLICY tenants_visible ON tenants FOR SELECT TO distributor_app
    USING (id = current_tenant_id()
        OR EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = tenants.id AND m.user_id = current_user_id()));

CREATE POLICY users_visible ON users FOR SELECT TO distributor_app
    USING (id = current_user_id()
        OR EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = users.id AND m.tenant_id = current_tenant_id()));

GRANT SELECT ON tenants TO distributor_app;
-- Password hashes are not readable by the server role.
GRANT SELECT (id, phone, name, disabled_at, created_at) ON users TO distributor_app;
GRANT SELECT, INSERT, DELETE ON memberships TO distributor_app;

-- +goose Down
DROP TABLE memberships, users, tenants;
DROP FUNCTION current_tenant_id(), current_user_id();
