-- 回滚：删掉 tenant_id（T-56）。列里只有 'default' 一种值时安全；
-- 一旦有多租户真实数据，这条 down 会把归属信息一起删掉，改用备份恢复。

ALTER TABLE `sys_role` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_role_actor` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_role_api` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_role_menu` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_actor` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_org` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_post` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_post_actor` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_group` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_group_actor` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_group_cate` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_config` DROP COLUMN `tenant_id`;
ALTER TABLE `sys_notice` DROP COLUMN `tenant_id`;
ALTER TABLE `mon_login_log` DROP COLUMN `tenant_id`;
ALTER TABLE `mon_oper_log` DROP COLUMN `tenant_id`;
ALTER TABLE `mon_job_log` DROP COLUMN `tenant_id`;
ALTER TABLE `tool_dict` DROP COLUMN `tenant_id`;
ALTER TABLE `tool_dict_data` DROP COLUMN `tenant_id`;
ALTER TABLE `tool_form` DROP COLUMN `tenant_id`;
ALTER TABLE `tool_num` DROP COLUMN `tenant_id`;
ALTER TABLE `demo_single` DROP COLUMN `tenant_id`;
ALTER TABLE `demo_single_cate` DROP COLUMN `tenant_id`;
