-- 回滚 000003：移除 source、migrated_at 列（需 SQLite 3.35+）
ALTER TABLE environments DROP COLUMN source;
ALTER TABLE environments DROP COLUMN migrated_at;
ALTER TABLE connections DROP COLUMN source;
ALTER TABLE connections DROP COLUMN migrated_at;
