-- 回滚控制面表（T-56）。只有在没有任何真实租户时才是安全的：
-- 一旦别的表里已经有 tenant_id 数据，删掉这张表就没人说得清那些值是谁。
DROP TABLE IF EXISTS `ctl_tenant`;
