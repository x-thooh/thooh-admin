-- 回滚 sys_user 的租户列（T-65）。列里只有 'default' 一种值时是安全的；
-- 一旦有多租户的真实数据，这条 down 会把归属信息一起删掉——那种情况下不要跑它，
-- 改用备份恢复。这是本仓库对不可逆操作的统一口径（AGENTS.md 硬规则）。
ALTER TABLE `sys_user` DROP COLUMN `tenant_id`;
