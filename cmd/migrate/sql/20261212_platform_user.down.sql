-- 回滚平台运营身份（T-68）。
DROP TABLE IF EXISTS `ctl_platform_user`;
ALTER TABLE `ctl_tenant` DROP COLUMN `owner_id`;
