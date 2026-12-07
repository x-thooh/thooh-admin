-- 平台运营身份（T-68）：与租户内超管分开。
--
-- ctl_platform_user 在控制面，不属于任何租户；ctl_tenant.owner_id 指明该租户的超管是谁。
ALTER TABLE `ctl_tenant` ADD COLUMN `owner_id` varchar(36) NULL DEFAULT NULL COMMENT '本租户超管的用户 id（T-68）';
UPDATE `ctl_tenant` SET `owner_id` = 'u1' WHERE `code` = 'default';

CREATE TABLE IF NOT EXISTS `ctl_platform_user` (
  `id` varchar(36) NOT NULL COMMENT '主键ID',
  `username` varchar(32) NOT NULL COMMENT '登录名',
  `password` varchar(64) NOT NULL COMMENT '口令（散列）',
  `status` varchar(16) NOT NULL DEFAULT 'active' COMMENT '状态闭集：active/disabled',
  `crtim` datetime(6) NULL DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uk_username` (`username`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '平台运营（控制面）';
