-- mon_job 补 concurrent 列（T-69）。原来这个字段在 model 上是 gorm:"-"，恒为 0，
-- 而 cron 用 if concurrent == 0 做并发判断——等于并发策略从来没生效过。
ALTER TABLE `mon_job` ADD COLUMN `concurrent` int NULL DEFAULT 0 COMMENT '并发策略：0 允许';
