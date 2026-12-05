-- 回滚 20261204_sys_api_rule.up.sql：整表删除。
--
-- 为什么敢 DROP：这张表是**新增**的派生数据，来源是旧 Go 表 guardResources（那条路径在
-- 回滚时由代码侧的旧实现接回）。没有任何既有数据依赖它，删掉不会丢用户数据。
DROP TABLE IF EXISTS `sys_api_rule`;
