-- 租户索引（T-66）：回调会给每条查询加 WHERE tenant_id = ?，
-- 没有以 tenant_id 打头的索引，那些查询全是全表扫。
--
-- 每张租户表至少一条 (tenant_id)，另按真实查询形状补复合索引：
-- 登录/重名检查按用户名、手机号、邮箱；字典按 dicid；日志与任务日志按时间倒序分页；
-- 关联表按父 id。
--
-- 命名一律 idx_tenant*：分不清「租户索引」与普通索引时，删索引就会删错。

DROP INDEX `idx_tenant` ON `sys_user`;
DROP INDEX `idx_tenant_username` ON `sys_user`;
DROP INDEX `idx_tenant_monum` ON `sys_user`;
DROP INDEX `idx_tenant_email` ON `sys_user`;
DROP INDEX `idx_tenant` ON `sys_role`;
DROP INDEX `idx_tenant` ON `sys_role_actor`;
DROP INDEX `idx_tenant_rid` ON `sys_role_actor`;
DROP INDEX `idx_tenant` ON `sys_role_api`;
DROP INDEX `idx_tenant_rid` ON `sys_role_api`;
DROP INDEX `idx_tenant` ON `sys_role_menu`;
DROP INDEX `idx_tenant_rid` ON `sys_role_menu`;
DROP INDEX `idx_tenant` ON `sys_actor`;
DROP INDEX `idx_tenant` ON `sys_org`;
DROP INDEX `idx_tenant` ON `sys_post`;
DROP INDEX `idx_tenant` ON `sys_post_actor`;
DROP INDEX `idx_tenant_pid` ON `sys_post_actor`;
DROP INDEX `idx_tenant` ON `sys_group`;
DROP INDEX `idx_tenant` ON `sys_group_actor`;
DROP INDEX `idx_tenant_gid` ON `sys_group_actor`;
DROP INDEX `idx_tenant` ON `sys_group_cate`;
DROP INDEX `idx_tenant` ON `sys_config`;
DROP INDEX `idx_tenant` ON `sys_notice`;
DROP INDEX `idx_tenant` ON `mon_login_log`;
DROP INDEX `idx_tenant` ON `mon_oper_log`;
DROP INDEX `idx_tenant` ON `mon_job_log`;
DROP INDEX `idx_tenant` ON `tool_dict`;
DROP INDEX `idx_tenant` ON `tool_dict_data`;
DROP INDEX `idx_tenant_dicid` ON `tool_dict_data`;
DROP INDEX `idx_tenant` ON `tool_form`;
DROP INDEX `idx_tenant` ON `tool_num`;
DROP INDEX `idx_tenant` ON `demo_single`;
DROP INDEX `idx_tenant` ON `demo_single_cate`;
