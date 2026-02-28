DROP TRIGGER IF EXISTS trg_users_updated_at ON users;

DROP FUNCTION IF EXISTS set_users_updated_at();

ALTER TABLE users
DROP COLUMN IF EXISTS updated_at;