-- Rollback migration 000002_users_and_memberships

DROP TABLE IF EXISTS tenant_memberships;
DROP TABLE IF EXISTS users;