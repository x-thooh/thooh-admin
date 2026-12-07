-- 租户数据表加 tenant_id（T-56）。清单与理由在 .harness/specs/tenant-tables.json；

-- 平台资产表（sys_api/sys_api_rule/sys_menu/mon_job/tool_code_*）不加，理由见 D-42。

-- sys_user 已由 20261208_tenant_user.up.sql 加过，这里跳过。

--

-- 列不加 AFTER：thooh-go.sql 里这些表的样例 INSERT 是位置式的，加在中间会错位；

-- dump 与这条 ALTER 的列序必须一致（都在表尾）。

--

-- 不做幂等：MySQL 8.0 的 ADD COLUMN 没有 IF NOT EXISTS，第二次执行会报 1060 duplicate column。

-- 那是预期行为——重复执行前先确认列是否已在，别把报错当成迁移失败。



ALTER TABLE `sys_role`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_role_actor`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_role_api`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_role_menu`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_actor`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_org`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_post`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_post_actor`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_group`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_group_actor`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_group_cate`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_config`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `sys_notice`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `mon_login_log`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `mon_oper_log`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `mon_job_log`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `tool_dict`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `tool_dict_data`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `tool_form`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `tool_num`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `demo_single`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';

ALTER TABLE `demo_single_cate`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';
