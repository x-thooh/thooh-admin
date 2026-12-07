-- 控制面：租户注册表（T-56）。表结构与种子都在这里，和 thooh-go.sql 保持一致。
CREATE TABLE IF NOT EXISTS `ctl_tenant` (
  `code` varchar(32) NOT NULL,
  `name` varchar(64) NOT NULL,
  `isolation` varchar(8) NOT NULL DEFAULT 'row',
  `status` varchar(16) NOT NULL DEFAULT 'active',
  `dsn` varchar(255) NULL DEFAULT NULL,
  `expire_at` datetime(6) NULL DEFAULT NULL,
  `deleted_at` datetime(6) NULL DEFAULT NULL,
  `crtim` datetime(6) NULL DEFAULT NULL,
  `uptim` datetime(6) NULL DEFAULT NULL,
  PRIMARY KEY (`code`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '租户（控制面）';

INSERT IGNORE INTO `ctl_tenant` (code,name,isolation,status,crtim) VALUES ('system','系统租户','row','active',NOW(6));
INSERT IGNORE INTO `ctl_tenant` (code,name,isolation,status,crtim) VALUES ('default','默认租户','row','active',NOW(6));
