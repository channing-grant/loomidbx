-- 迁移 000003: 为 environments、connections 增加来源打标字段（合并与迁移可区分来源）
-- 参见 data-model.md §7：migrated_at 或 source 区分“本次迁移”与“目标端原有”。

-- environments: source 默认 'local'，迁移写入为 'migrated'；migrated_at 为迁移写入时间（仅迁移行非空）
ALTER TABLE environments ADD COLUMN source TEXT NOT NULL DEFAULT 'local';
ALTER TABLE environments ADD COLUMN migrated_at TEXT;

-- connections: 同上
ALTER TABLE connections ADD COLUMN source TEXT NOT NULL DEFAULT 'local';
ALTER TABLE connections ADD COLUMN migrated_at TEXT;
