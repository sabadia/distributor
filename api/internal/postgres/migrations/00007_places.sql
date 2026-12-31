-- +goose Up

CREATE TABLE areas (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL REFERENCES tenants (id),
    parent_id uuid,
    name      text    NOT NULL CHECK (name <> ''),
    active    boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, parent_id) REFERENCES areas (tenant_id, id)
);
CREATE UNIQUE INDEX areas_name ON areas (tenant_id, coalesce(parent_id, tenant_id), lower(name));

CREATE TABLE routes (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL,
    area_id   uuid    NOT NULL,
    name      text    NOT NULL CHECK (name <> ''),
    weekdays  text[]  NOT NULL DEFAULT '{}',
    active    boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, area_id) REFERENCES areas (tenant_id, id)
);
CREATE UNIQUE INDEX routes_name ON routes (tenant_id, area_id, lower(name));

-- Shops may share a name; a phone number or address tells them apart.
CREATE TABLE shops (
    id         uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid    NOT NULL,
    route_id   uuid    NOT NULL,
    name       text    NOT NULL CHECK (name <> ''),
    name_bn    text    NOT NULL DEFAULT '',
    owner_name text    NOT NULL DEFAULT '',
    phone      text    NOT NULL DEFAULT '',
    address    text    NOT NULL DEFAULT '',
    active     boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, route_id) REFERENCES routes (tenant_id, id)
);

CREATE TABLE staff (
    id          uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid    NOT NULL REFERENCES tenants (id),
    name        text    NOT NULL CHECK (name <> ''),
    phone       text    NOT NULL DEFAULT '',
    designation text    NOT NULL CHECK (designation <> ''),
    active      boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id)
);

CREATE TABLE vehicles (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL REFERENCES tenants (id),
    name      text    NOT NULL CHECK (name <> ''),
    active    boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX vehicles_name ON vehicles (tenant_id, lower(name));

CREATE TABLE godowns (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL REFERENCES tenants (id),
    name      text    NOT NULL CHECK (name <> ''),
    active    boolean NOT NULL DEFAULT true,
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX godowns_name ON godowns (tenant_id, lower(name));

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['areas', 'routes', 'shops', 'staff', 'vehicles', 'godowns'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO distributor_app USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id())', t || '_tenant', t);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE ON %I TO distributor_app', t);
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE godowns, vehicles, staff, shops, routes, areas;
