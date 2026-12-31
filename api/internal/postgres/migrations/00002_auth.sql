-- +goose Up

ALTER TABLE users
    ADD COLUMN failed_logins int NOT NULL DEFAULT 0,
    ADD COLUMN locked_until  timestamptz;

-- One row per refresh token. Rotated tokens stay, to detect reuse.
CREATE TABLE sessions (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    family_id  uuid        NOT NULL,
    user_id    uuid        NOT NULL REFERENCES users (id),
    token_hash bytea       NOT NULL UNIQUE,
    device     text        NOT NULL,
    expires_at timestamptz NOT NULL,
    rotated_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_family_id_idx ON sessions (family_id);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;

-- Signing in happens before any tenant or user is known. The server role gets
-- no table access for it, only these functions.

-- +goose StatementBegin
CREATE FUNCTION auth_find_user(p_phone text)
    RETURNS TABLE (id uuid, password_hash text, disabled boolean, locked boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$
    SELECT u.id, u.password_hash, u.disabled_at IS NOT NULL, COALESCE(u.locked_until > now(), false)
    FROM users u WHERE u.phone = p_phone
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_record_login(p_user uuid, p_ok boolean, p_max int, p_lock interval)
    RETURNS void LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS
$$
    UPDATE users SET
        failed_logins = CASE WHEN p_ok OR failed_logins + 1 >= p_max THEN 0 ELSE failed_logins + 1 END,
        locked_until  = CASE WHEN NOT p_ok AND failed_logins + 1 >= p_max THEN now() + p_lock END
    WHERE id = p_user
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_create_session(p_user uuid, p_hash bytea, p_device text, p_ttl interval)
    RETURNS void LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS
$$
    INSERT INTO sessions (family_id, user_id, token_hash, device, expires_at)
    VALUES (uuidv7(), p_user, p_hash, p_device, now() + p_ttl)
$$;
-- +goose StatementEnd

-- Returns the user, or NULL when the token is unusable. A token presented again
-- after the grace period was probably stolen, so its whole family is revoked.
-- +goose StatementBegin
CREATE FUNCTION auth_rotate_session(p_old bytea, p_new bytea, p_ttl interval, p_grace interval)
    RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS
$$
DECLARE
    s sessions%ROWTYPE;
BEGIN
    SELECT * INTO s FROM sessions WHERE token_hash = p_old FOR UPDATE;
    IF NOT FOUND OR s.revoked_at IS NOT NULL OR s.expires_at <= now()
        OR EXISTS (SELECT 1 FROM users WHERE id = s.user_id AND disabled_at IS NOT NULL) THEN
        RETURN NULL;
    END IF;
    IF s.rotated_at IS NOT NULL AND s.rotated_at + p_grace <= clock_timestamp() THEN
        UPDATE sessions SET revoked_at = now() WHERE family_id = s.family_id AND revoked_at IS NULL;
        RETURN NULL;
    END IF;
    UPDATE sessions SET rotated_at = COALESCE(rotated_at, clock_timestamp()) WHERE id = s.id;
    INSERT INTO sessions (family_id, user_id, token_hash, device, expires_at)
    VALUES (s.family_id, s.user_id, p_new, s.device, now() + p_ttl);
    RETURN s.user_id;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_revoke_session(p_hash bytea)
    RETURNS void LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS
$$
    UPDATE sessions SET revoked_at = now()
    WHERE revoked_at IS NULL AND family_id = (SELECT family_id FROM sessions WHERE token_hash = p_hash)
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION auth_find_user(text), auth_record_login(uuid, boolean, int, interval),
    auth_create_session(uuid, bytea, text, interval), auth_rotate_session(bytea, bytea, interval, interval),
    auth_revoke_session(bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION auth_find_user(text), auth_record_login(uuid, boolean, int, interval),
    auth_create_session(uuid, bytea, text, interval), auth_rotate_session(bytea, bytea, interval, interval),
    auth_revoke_session(bytea) TO distributor_app;

-- +goose Down
DROP FUNCTION auth_find_user(text), auth_record_login(uuid, boolean, int, interval),
    auth_create_session(uuid, bytea, text, interval), auth_rotate_session(bytea, bytea, interval, interval),
    auth_revoke_session(bytea);
DROP TABLE sessions;
ALTER TABLE users DROP COLUMN failed_logins, DROP COLUMN locked_until;
