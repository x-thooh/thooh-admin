-- sys_user 加租户列（T-65）。登录查询要先能按租户限定，否则两个租户各有一个
-- admin 时 First() 拿到谁取决于主键顺序。
--
-- 默认 'default' 是刻意的：存量用户全部落在默认租户，不带租户头的老客户端行为不变。
-- 列宽 32 与 pkg/tenant.MaxLen 一致；租户码用字符串而不是自增数字，理由见 pkg/tenant 的包注释。
--
-- 列加在最后（不带 AFTER）：thooh-go.sql 里这张表的 9 条样例 INSERT 是位置式的，
-- 加在中间会让所有样例数据错位。dump 与这条 ALTER 的列序必须一致。
ALTER TABLE `sys_user`
  ADD COLUMN `tenant_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'default' COMMENT '租户码（见 pkg/tenant）';
