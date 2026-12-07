-- 租户索引（T-66）：回调会给每条查询加 WHERE tenant_id = ?，
-- 没有以 tenant_id 打头的索引，那些查询全是全表扫。
--
-- 每张租户表至少一条 (tenant_id)，另按真实查询形状补复合索引：
-- 登录/重名检查按用户名、手机号、邮箱；字典按 dicid；日志与任务日志按时间倒序分页；
-- 关联表按父 id。
--
-- 命名一律 idx_tenant*：分不清「租户索引」与普通索引时，删索引就会删错。

CREATE INDEX `idx_tenant` ON `sys_user` (`tenant_id`);
CREATE INDEX `idx_tenant_username` ON `sys_user` (`tenant_id`,`username`);
CREATE INDEX `idx_tenant_monum` ON `sys_user` (`tenant_id`,`monum`);
CREATE INDEX `idx_tenant_email` ON `sys_user` (`tenant_id`,`email`);
CREATE INDEX `idx_tenant` ON `sys_role` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_role_actor` (`tenant_id`);
CREATE INDEX `idx_tenant_rid` ON `sys_role_actor` (`tenant_id`,`rid`);
CREATE INDEX `idx_tenant` ON `sys_role_api` (`tenant_id`);
CREATE INDEX `idx_tenant_rid` ON `sys_role_api` (`tenant_id`,`rid`);
CREATE INDEX `idx_tenant` ON `sys_role_menu` (`tenant_id`);
CREATE INDEX `idx_tenant_rid` ON `sys_role_menu` (`tenant_id`,`rid`);
CREATE INDEX `idx_tenant` ON `sys_actor` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_org` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_post` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_post_actor` (`tenant_id`);
CREATE INDEX `idx_tenant_pid` ON `sys_post_actor` (`tenant_id`,`pid`);
CREATE INDEX `idx_tenant` ON `sys_group` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_group_actor` (`tenant_id`);
CREATE INDEX `idx_tenant_gid` ON `sys_group_actor` (`tenant_id`,`gid`);
CREATE INDEX `idx_tenant` ON `sys_group_cate` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_config` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `sys_notice` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `mon_login_log` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `mon_oper_log` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `mon_job_log` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `tool_dict` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `tool_dict_data` (`tenant_id`);
CREATE INDEX `idx_tenant_dicid` ON `tool_dict_data` (`tenant_id`,`dicid`);
CREATE INDEX `idx_tenant` ON `tool_form` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `tool_num` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `demo_single` (`tenant_id`);
CREATE INDEX `idx_tenant` ON `demo_single_cate` (`tenant_id`);
