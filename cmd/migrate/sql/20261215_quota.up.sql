-- 配额与用量（T-62）。
-- ctl_usage 只追加：见 TEN012 的静态判据，任何 UPDATE/DELETE 都会被门禁拦。
ALTER TABLE `ctl_tenant` ADD COLUMN `limits_json` varchar(512) NULL DEFAULT NULL COMMENT '配额（T-62）';

CREATE TABLE IF NOT EXISTS `ctl_usage` (
  `id` bigint NOT NULL,
  `tenant_code` varchar(32) NOT NULL,
  `kind` varchar(16) NOT NULL,
  `amount` bigint NOT NULL DEFAULT 0,
  `crtim` datetime(6) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_tenant_kind` (`tenant_code`, `kind`, `crtim`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '用量事件（只追加）';
