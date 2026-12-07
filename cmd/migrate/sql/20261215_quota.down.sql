-- 回滚配额与用量（T-62）。
DROP TABLE IF EXISTS `ctl_usage`;
ALTER TABLE `ctl_tenant` DROP COLUMN `limits_json`;
