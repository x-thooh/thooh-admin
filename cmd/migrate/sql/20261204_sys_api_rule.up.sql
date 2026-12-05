-- 权限规则表：把「哪个请求要哪个权限」从 Go 里的手写表搬到数据侧（T-47）。
--
-- 为什么是新表而不是给 sys_api 加列：一个权限码对应**多条**路由
-- （`system:user:edit` 实测管 9 条：POST/PUT /sys/user、/system/user 及其子路径），
-- 加列只能一行放一个 path，表达不了这个 1:N。
--
-- 为什么保留 apiid 而不是直接存 perm 字符串：sys_api 是权限字典，改名只改一处；
-- 直接存 perm 会让「改权限码」变成要同时改两张表，漏一处就是静默不设防。
--
-- down 在 20261204_sys_api_rule.down.sql：DROP TABLE 一张，规则数据随表一起消失。
CREATE TABLE IF NOT EXISTS `sys_api_rule` (
  `id` bigint NOT NULL COMMENT '主键ID',
  `apiid` bigint NULL DEFAULT NULL COMMENT 'sys_api.id：这条规则要求的权限',
  `method` varchar(8) NOT NULL COMMENT 'HTTP 方法',
  `path` varchar(128) NOT NULL COMMENT '路径模式，:param 表示任意一段',
  `notes` varchar(255) NULL DEFAULT NULL COMMENT '备注',
  `crtim` datetime(6) NULL DEFAULT NULL COMMENT '创建时间',
  `uptim` datetime(6) NULL DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uk_method_path` (`method`, `path`) USING BTREE,
  KEY `idx_apiid` (`apiid`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '权限规则：请求 → 权限' ROW_FORMAT = Dynamic;

-- 初始规则：由旧 guardResources 表逐条展开（9 个资源 × 写方法，75 条路由）。
-- 只填「当前守着的」那批：其余 38 条 perm（query/list/avtag 与 demo/bpmbus）没有路由归属，
-- 空着比填错安全——填错等于给一条没人验证过的规则盖章。
INSERT INTO `sys_api_rule` VALUES (10600201, 106002, 'POST', '/sys/api', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10600202, 106002, 'PUT', '/sys/api', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10600301, 106003, 'DELETE', '/sys/api/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800201, 108002, 'POST', '/sys/config', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800202, 108002, 'POST', '/system/config', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800203, 108002, 'POST', '/system/config/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800204, 108002, 'PUT', '/sys/config', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800205, 108002, 'PUT', '/system/config', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800301, 108003, 'DELETE', '/sys/config/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800302, 108003, 'DELETE', '/system/config/:configIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10800303, 108003, 'DELETE', '/system/config/refreshCache', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100201, 101002, 'POST', '/sys/org', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100202, 101002, 'POST', '/system/dept', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100203, 101002, 'PUT', '/sys/org', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100204, 101002, 'PUT', '/system/dept', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100301, 101003, 'DELETE', '/sys/org/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10100302, 101003, 'DELETE', '/system/dept/:deptId', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100201, 301002, 'POST', '/system/dict/data', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100202, 301002, 'POST', '/system/dict/data/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100203, 301002, 'POST', '/system/dict/type', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100204, 301002, 'POST', '/system/dict/type/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100205, 301002, 'PUT', '/system/dict/data', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100206, 301002, 'PUT', '/system/dict/type', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100301, 301003, 'DELETE', '/system/dict/data/:dictCodes', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100302, 301003, 'DELETE', '/system/dict/type/:dictIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (30100303, 301003, 'DELETE', '/system/dict/type/refreshCache', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400201, 104002, 'POST', '/sys/group', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400202, 104002, 'PUT', '/sys/group', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400301, 104003, 'DELETE', '/sys/group/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400501, 104005, 'POST', '/sys/groupc', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400502, 104005, 'PUT', '/sys/groupc', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10400601, 104006, 'DELETE', '/sys/groupc/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500201, 105002, 'POST', '/sys/menu', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500202, 105002, 'POST', '/system/menu', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500203, 105002, 'PUT', '/sys/menu', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500204, 105002, 'PUT', '/system/menu', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500301, 105003, 'DELETE', '/sys/menu/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10500302, 105003, 'DELETE', '/system/menu/:menuId', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900201, 109002, 'POST', '/sys/notice', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900202, 109002, 'POST', '/system/notice', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900203, 109002, 'PUT', '/sys/notice', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900204, 109002, 'PUT', '/system/notice', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900301, 109003, 'DELETE', '/sys/notice/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10900302, 109003, 'DELETE', '/system/notice/:noticeIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300201, 103002, 'POST', '/sys/post', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300202, 103002, 'POST', '/system/post', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300203, 103002, 'POST', '/system/post/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300204, 103002, 'PUT', '/sys/post', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300205, 103002, 'PUT', '/system/post', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300301, 103003, 'DELETE', '/sys/post/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10300302, 103003, 'DELETE', '/system/post/:postIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700201, 107002, 'POST', '/sys/role', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700202, 107002, 'POST', '/system/role', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700203, 107002, 'POST', '/system/role/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700204, 107002, 'PUT', '/sys/role', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700205, 107002, 'PUT', '/system/role', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700206, 107002, 'PUT', '/system/role/authUser/cancel', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700207, 107002, 'PUT', '/system/role/authUser/cancelAll', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700208, 107002, 'PUT', '/system/role/authUser/selectAll', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700209, 107002, 'PUT', '/system/role/changeStatus', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700210, 107002, 'PUT', '/system/role/dataScope', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700301, 107003, 'DELETE', '/sys/role/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10700302, 107003, 'DELETE', '/system/role/:roleIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200201, 102002, 'POST', '/sys/user', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200202, 102002, 'POST', '/system/user', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200203, 102002, 'POST', '/system/user/export', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200204, 102002, 'POST', '/system/user/importData', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200205, 102002, 'POST', '/system/user/importTemplate', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200206, 102002, 'PUT', '/sys/user', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200207, 102002, 'PUT', '/system/user', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200208, 102002, 'PUT', '/system/user/authRole', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200209, 102002, 'PUT', '/system/user/changeStatus', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200501, 102005, 'PUT', '/system/user/resetPwd', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200301, 102003, 'DELETE', '/sys/user/:ids', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
INSERT INTO `sys_api_rule` VALUES (10200302, 102003, 'DELETE', '/system/user/:userIds', 'T-47 由旧 guardResources 表迁移', '2026-12-04 00:00:00.000000', '2026-12-04 00:00:00.000000');
