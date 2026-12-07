-- 租户级插件开关（T-58）。plugin_name 指向 pkg/plugin 注册表里的 Manifest.Name。
CREATE TABLE IF NOT EXISTS `ctl_tenant_plugin` (
  `tenant_code` varchar(32) NOT NULL,
  `plugin_name` varchar(64) NOT NULL,
  `enabled` bit(1) NOT NULL DEFAULT b'1',
  `crtim` datetime(6) NULL DEFAULT NULL,
  PRIMARY KEY (`tenant_code`, `plugin_name`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '租户级插件开关（控制面）';
