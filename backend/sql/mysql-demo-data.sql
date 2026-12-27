-- Description: 初始化测试数据（租户/用户/组织架构/字典/站内信分类等）- MySQL版
-- Note: 表结构创建完成后执行，执行前备份数据；MySQL需5.7+（支持JSON/COALESCE）
-- 关闭外键检查，避免TRUNCATE关联表报错
SET FOREIGN_KEY_CHECKS = 0;
-- 开启事务，保证数据原子性
START TRANSACTION;

-- 一次性清理相关表并重置自增（MySQL无外键级联TRUNCATE，先关外键检查）
TRUNCATE TABLE sys_org_units AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_positions AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_tasks AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_login_policies AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_dict_types AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_dict_entries AUTO_INCREMENT = 1;
TRUNCATE TABLE internal_message_categories AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_tenants AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_users AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_user_credentials AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_memberships AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_membership_roles AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_plan_modules AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_plan_quotas AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_plans AUTO_INCREMENT = 1;
TRUNCATE TABLE monitor_alert_rules AUTO_INCREMENT = 1;
TRUNCATE TABLE notification_templates AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_ai_agent_apps AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_ai_agent_revisions AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_membership_org_units AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_membership_positions AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_permission_policies AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_role_field_permissions AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_role_org_units AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_user_mfa_factors AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_user_org_units AUTO_INCREMENT = 1;
TRUNCATE TABLE sys_user_positions AUTO_INCREMENT = 1;
TRUNCATE TABLE workflow_delegations AUTO_INCREMENT = 1;

-- 测试租户
INSERT INTO sys_tenants(id, name, code, type, audit_status, status, admin_user_id, created_at)
VALUES (1, '测试租户', 'super', 'PAID', 'APPROVED', 'ON', 2, NOW());
-- 重置自增，后续新增从MAX(id)+1开始（COALESCE处理空表情况）
ALTER TABLE sys_tenants AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_tenants);

-- 插入租户管理员用户
INSERT INTO sys_users (id, tenant_id, username, nickname, realname, email, gender, created_at)
VALUES (2, 1, 'tenant_admin', '租户管理', '张管理员', 'tenant@company.com', 'MALE', NOW());
ALTER TABLE sys_users AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_users);

-- 插入租户管理员的登录凭证（密码：admin，与平台管理员哈希值一致）
INSERT INTO sys_user_credentials (tenant_id, user_id, identity_type, identifier, credential_type, credential, status,
                                  is_primary, created_at)
VALUES
    -- 租户管理员（对应users表id=2，tenant_id=1）
    (1, 2, 'USERNAME', 'tenant_admin', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a',
     'ENABLED', true, NOW()),
    (1, 2, 'EMAIL', 'tenant@company.com', 'PASSWORD_HASH',
     '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', false, NOW());
ALTER TABLE sys_user_credentials AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_user_credentials);

-- 组织架构单元
INSERT INTO sys_org_units (id, tenant_id, parent_id, type, name, code, description, path, sort_order, leader_id, status, created_at)
VALUES
    (1, 1, NULL, 'COMPANY', 'XX集团总部', 'HEADQUARTERS', '集团核心管理机构，统筹全集团战略规划、业务管控及资源调配', '/1', 1, 1, 'ON', NOW()),
    (2, 1, 1, 'DIVISION', '技术部', 'TECH', '负责集团整体技术架构规划、研发管理、系统运维及技术创新', '/1/2', 2, 5, 'ON', NOW()),
    (3, 1, 1, 'DIVISION', '财务部', 'FIN', '负责集团财务核算、资金管理、税务筹划、预算编制及财务风控', '/1/3', 3, 8, 'ON', NOW()),
    (4, 1, 1, 'DIVISION', '人事部', 'HR', '负责人力资源规划、招聘配置、薪酬绩效、员工培训及组织发展', '/1/4', 4, 9, 'ON', NOW()),
    (5, 1, 2, 'DEPARTMENT', '研发一部', 'DEV-1', '聚焦新能源领域产品研发、技术迭代及核心模块开发', '/1/2/5', 1, 6, 'ON', NOW()),
    (6, 1, 1, 'REGION', '华北大区', 'NORTH', '负责华北区域市场运营、客户维护、销售管理及本地化服务落地', '/1/6', 3, 12, 'ON', NOW()),
    (7, 1, 1, 'SUBSIDIARY', '广州分公司', 'GZ', '负责华南区域（广州及周边）业务拓展、客户服务及本地化运营', '/1/7', 5, 2, 'ON', NOW()),
    (8, 1, 1, 'SUBSIDIARY', '深圳子公司', 'SZ', '负责深圳区域市场开拓、科技创新业务落地及高端客户对接', '/1/8', 6, 4, 'ON', NOW()),
    (9, 1, 1, 'DIVISION', '销售部', 'SALES', '统筹集团整体销售策略制定、销售团队管理及业绩目标达成', '/1/9', 7, 16, 'ON', NOW()),
    (10, 1, 9, 'DEPARTMENT', '海外事业部', 'INTL', '负责海外市场拓展、国际客户合作、跨境业务管理及本地化运营', '/1/9/10', 1, 17, 'ON', NOW()),
    (11, 1, 10, 'TEAM', '海外销售组', 'INTL-SALES-1', '具体执行海外市场销售任务，跟进客户需求及订单落地', '/1/9/10/11', 1, 18, 'ON', NOW()),
    (12, 1, 5, 'PROJECT', '新能源项目组', 'NEO-PROJ', '专项负责新能源项目的研发、落地、运营及成果转化', '/1/2/5/12', 1, 6, 'ON', NOW()),
    (13, 1, 1, 'COMMITTEE', '审计委员会', 'AUDIT', '独立开展集团内部审计、风控检查、合规监督及问题整改跟进', '/1/13', 8, 12, 'ON', NOW()),
    (14, 1, 1, 'DEPARTMENT', '客服部', 'CS', '负责全集团客户咨询、投诉处理、售后服务及客户满意度提升', '/1/14', 9, 11, 'ON', NOW()),
    (15, 1, 14, 'TEAM', '客服一组', 'CS-1', '承接华南区域客户服务、售后问题处理及客户关系维护', '/1/14/15', 1, 20, 'ON', NOW());
ALTER TABLE sys_org_units AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_org_units);

-- 岗位数据
INSERT INTO sys_positions (id, tenant_id, type, name, code, org_unit_id, reports_to_position_id, description, job_family, job_grade, level, headcount, is_key_position, status, sort_order, created_at)
VALUES
    (1, 1, 'LEADER', '技术总监', 'TECH-DIRECTOR-001', 2, NULL, '负责公司整体技术战略规划、团队管理及核心技术决策', 'TECH', 1, 1, 1, true, 'ON', 1, NOW()),
    (2, 1, 'MANAGER', '技术部经理', 'TECH-MANAGER-001', 2, 1, '负责技术部日常管理、项目排期及团队协作', 'TECH', 2, 2, 1, true, 'ON', 2, NOW()),
    (3, 1, 'MANAGER', '前端主管', 'TECH-FE-LEADER-001', 2, 2, '负责前端团队开发管理、技术方案评审及需求落地', 'TECH', 3, 3, 3, false, 'ON', 3, NOW()),
    (4, 1, 'MANAGER', '后端主管', 'TECH-BE-LEADER-001', 2, 2, '负责后端服务架构设计、数据库优化及接口开发管理', 'TECH', 4, 3, 3, false, 'ON', 4, NOW()),
    (5, 1, 'REGULAR', '前端开发专员', 'TECH-FE-DEV-001', 2, 3, '负责Web/移动端前端页面开发、交互实现及兼容性优化', 'TECH', 5, 4, 5, false, 'ON', 5, NOW()),
    (6, 1, 'REGULAR', '后端开发专员', 'TECH-BE-DEV-001', 2, 4, '负责后端接口开发、业务逻辑实现及系统稳定性维护', 'TECH', 6, 4, 5, false, 'ON', 6, NOW()),
    (7, 1, 'REGULAR', '测试工程师', 'TECH-TEST-001', 2, 2, '负责项目功能测试、性能测试及自动化测试脚本开发', 'TECH', 3, 4, 3, false, 'ON', 7, NOW()),
    (8, 1, 'LEADER', '人力总监', 'HR-DIRECTOR-001', 2, NULL, '负责人力资源战略规划、组织架构设计及人才梯队建设', 'HR', 1, 1, 1, true, 'ON', 1, NOW()),
    (9, 1, 'MANAGER', '招聘主管', 'HR-RECRUIT-LEADER-001', 2, 8, '负责公司各部门招聘需求对接、简历筛选及面试安排', 'HR', 2, 2, 1, false, 'ON', 2, NOW()),
    (10, 1, 'REGULAR', '薪酬绩效专员', 'HR-C&P-001', 2, 8, '负责员工薪酬核算、绩效考核制度落地及社保公积金管理', 'HR', 3, 2, 1, false, 'ON', 3, NOW()),
    (11, 1, 'REGULAR', 'HRBP', 'HR-BP-001', 2, 8, '对接业务部门，提供人力资源支持（入离职、员工关系等）', 'HR', 4, 2, 1, false, 'ON', 4, NOW()),
    (12, 1, 'LEADER', '财务总监', 'FIN-DIRECTOR-001', 2, NULL, '负责公司财务战略、预算管理及财务风险控制', 'FIN', 1, 1, 1, true, 'ON', 1, NOW()),
    (13, 1, 'MANAGER', '会计主管', 'FIN-ACCOUNT-LEADER-001', 2, 12, '负责账务处理、财务报表编制及税务申报管理', 'FIN', 2, 2, 1, false, 'ON', 2, NOW()),
    (14, 1, 'REGULAR', '出纳专员', 'FIN-CASHIER-001', 2, 13, '负责日常资金收付、银行对账及票据管理', 'FIN', 3, 3, 1, false, 'ON', 3, NOW()),
    (15, 1, 'REGULAR', '成本会计', 'FIN-COST-001', 2, 13, '负责成本核算、成本分析及成本控制方案制定', 'FIN', 4, 3, 1, false, 'ON', 4, NOW()),
    (16, 1, 'LEADER', '市场总监', 'MKT-DIRECTOR-001', 4, NULL, '负责市场战略规划、品牌建设及营销活动策划', 'MKT', 1, 1, 1, true, 'ON', 1, NOW()),
    (17, 1, 'MANAGER', '新媒体运营主管', 'MKT-NEWS-LEADER-001', 4, 16, '负责新媒体平台内容运营及用户增长', 'MKT', 2, 2, 1, false, 'ON', 2, NOW()),
    (18, 1, 'REGULAR', '活动策划专员', 'MKT-EVENT-001', 4, 16, '负责线下活动策划、执行及效果复盘', 'MKT', 3, 3, 1, false, 'ON', 3, NOW()),
    (19, 1, 'REGULAR', '市场调研专员', 'MKT-RESEARCH-001', 4, 16, '负责行业动态调研、竞品分析及市场趋势报告撰写', 'MKT', 4, 3, 1, false, 'ON', 4, NOW()),
    (20, 1, 'REGULAR', '行政助理', 'ADMIN-ASSIST-001', 2, 8, '负责办公用品采购、会议安排等行政工作（已合并至HRBP）', 'ADMIN', 5, 5, 1, false, 'OFF', 5, NOW());
ALTER TABLE sys_positions AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_positions);

-- 用户-租户关联关系
INSERT INTO sys_memberships (id, tenant_id, user_id, org_unit_id, position_id, role_id, is_primary, status)
VALUES (2, 1, 2, null, null, 2, true, 'ACTIVE');
ALTER TABLE sys_memberships AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_memberships);

-- 租户成员-角色关联关系（修复原脚本少分号、缺分隔符错误）
INSERT INTO sys_membership_roles (id, membership_id, tenant_id, role_id, is_primary, status)
VALUES (2, 2, 1, 2, true, 'ACTIVE');
ALTER TABLE sys_membership_roles AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_membership_roles);

-- 调度任务（JSON字段直接保留字符串，MySQL5.7+支持）
INSERT INTO sys_tasks(type, type_name, task_payload, cron_spec, enable, created_at)
VALUES ('PERIODIC', 'backup', '{ "name": "test"}', '0 * * * *', true, NOW());
ALTER TABLE sys_tasks AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_tasks);

-- 登录策略
INSERT INTO sys_login_policies(id, target_id, type, method, value, reason, created_at)
VALUES
    (1, 1, 'BLACKLIST', 'IP', '127.0.0.1', '无理由', NOW()),
    (2, 1, 'WHITELIST', 'REGION', 'CN', '办公地区白名单', NOW());
ALTER TABLE sys_login_policies AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_login_policies);

-- 字典类型（移除PG的序列重置指令，MySQL TRUNCATE已重置）
INSERT INTO sys_dict_types(id, type_code, type_name, sort_order, description, is_enabled, created_at)
VALUES
    (1, 'USER_STATUS', '用户状态', 10, '系统用户的状态管理，包括正常、冻结、注销', true, NOW()),
    (2, 'DEVICE_TYPE', '设备类型', 20, 'IoT平台接入的设备品类，新增需同步至设备接入模块', true, NOW()),
    (3, 'ORDER_STATUS', '订单状态', 30, '电商订单的全生命周期状态', true, NOW()),
    (4, 'GENDER', '性别', 40, '用户性别枚举，默认未知', true, NOW()),
    (5, 'PAYMENT_METHOD', '支付方式', 50, '支持的支付渠道，含第三方支付和自有渠道', true, NOW());
ALTER TABLE sys_dict_types AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_dict_types);

-- 字典条目
INSERT INTO sys_dict_entries(id, type_id, entry_value, entry_label, numeric_value, sort_order, description, is_enabled, created_at)
VALUES
    -- 用户状态
    (1, 1, 'NORMAL', '正常', 1, 1, '用户可正常登录和操作', true, NOW()),
    (2, 1, 'FROZEN', '冻结', 2, 2, '因违规被临时冻结，需管理员解冻', true, NOW()),
    (3, 1, 'CANCELED', '注销', 3, 3, '用户主动注销，数据保留但不可登录', true, NOW()),
    -- 设备类型
    (4, 2, 'TEMP_SENSOR', '温湿度传感器', 101, 1, '支持温度（-20~80℃）和湿度（0~100%RH）采集', true, NOW()),
    (5, 2, 'CURRENT_METER', '电流仪表', 102, 2, '交流/直流电流测量，精度0.5级', true, NOW()),
    (6, 2, 'GAS_DETECTOR', '气体探测器', 103, 3, '暂不支持，待硬件适配（2025Q4计划启用）', false, NOW()),
    -- 订单状态
    (7, 3, 'PENDING', '待支付', 1, 1, '下单后未支付，超时自动取消', true, NOW()),
    (8, 3, 'PAID', '已支付', 2, 2, '支付成功，等待发货', true, NOW()),
    (9, 3, 'SHIPPED', '已发货', 3, 3, '商品已出库，物流配送中', true, NOW()),
    (10, 3, 'COMPLETED', '已完成', 4, 4, '用户确认收货，订单结束', true, NOW()),
    (11, 3, 'CANCELED', '已取消', 5, 5, '用户或系统取消订单', true, NOW()),
    -- 性别
    (12, 4, 'MALE', '男', 1, 1, '', true, NOW()),
    (13, 4, 'FEMALE', '女', 2, 2, '', true, NOW()),
    (14, 4, 'UNKNOWN', '未知', 0, 3, '用户未填写时默认值', true, NOW()),
    -- 支付方式
    (15, 5, 'ALIPAY', '支付宝', 1, 1, '支持花呗、余额宝', true, NOW()),
    (16, 5, 'WECHAT', '微信支付', 2, 2, '需绑定微信', true, NOW()),
    (17, 5, 'UNIONPAY', '银联支付', 3, 3, '支持信用卡、储蓄卡', true, NOW()),
    (18, 5, 'CASH', '现金支付', 4, 4, '线下支付，已废弃（2025-01停用）', false, NOW());
ALTER TABLE sys_dict_entries AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_dict_entries);

-- 站内信分类（扁平结构，无树形层级）
INSERT INTO internal_message_categories (id, code, name, remark, sort_order, is_enabled, created_at)
VALUES
    -- 订单相关分类
    (1, 'order', '订单通知', '包含订单支付、发货、退款等全流程通知', 1, true, NOW()),
    (101, 'order_paid', '支付成功', '订单支付完成时触发的通知', 2, true, NOW()),
    (102, 'order_unpaid', '支付超时', '订单未在规定时间内支付的提醒', 3, true, NOW()),
    (103, 'order_shipped', '已发货', '商家发货后通知用户', 4, true, NOW()),
    (104, 'order_refunded', '已退款', '订单退款流程完成的通知', 5, true, NOW()),
    -- 系统相关分类
    (2, 'system', '系统通知', '系统公告、维护提醒、版本更新等平台级通知', 6, true, NOW()),
    (201, 'system_announcement', '系统公告', '平台规则更新、重要通知等', 7, true, NOW()),
    (202, 'system_maintenance', '维护通知', '系统计划内维护的时间提醒', 8, true, NOW()),
    (203, 'system_upgrade', '版本更新', '客户端或功能升级的提示', 9, true, NOW()),
    -- 活动相关分类
    (3, 'activity', '活动通知', '营销活动报名、开始、结束等提醒', 10, true, NOW()),
    (301, 'activity_signup', '报名成功', '用户报名活动后确认通知', 11, true, NOW()),
    (302, 'activity_start', '活动开始', '活动即将开始的倒计时提醒', 12, true, NOW()),
    (303, 'activity_end', '活动结束', '活动结束及结果公示通知', 13, true, NOW()),
    -- 用户相关分类
    (4, 'user', '用户通知', '账号安全、信息变更、权限调整等个人相关通知', 14, true, NOW()),
    (401, 'user_login_abnormal', '异地登录', '账号在陌生设备登录的安全提醒', 15, true, NOW()),
    (402, 'user_profile_updated', '资料变更', '用户手机号、邮箱等信息修改后通知', 16, true, NOW()),
    (403, 'user_permission_changed', '权限变更', '账号角色或功能权限调整通知', 17, true, NOW());
ALTER TABLE internal_message_categories AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM internal_message_categories);

-- 套餐目录种子（三版本：免费/标准/企业）
INSERT INTO sys_plans (id, name, version, expiry_policy, data_retention_days, description, created_at)
VALUES
    (1, '免费版', 'FREE', 'READONLY', 0, '免费版套餐，仅基础功能', NOW()),
    (2, '标准版', 'STANDARD', 'BLOCK_LOGIN', 30, '标准版套餐，含核心业务模块', NOW()),
    (3, '企业版', 'ENTERPRISE', 'FREEZE', 90, '企业版套餐，全功能模块', NOW());
ALTER TABLE sys_plans AUTO_INCREMENT = (SELECT COALESCE(MAX(id) + 1, 1) FROM sys_plans);

-- 套餐配额种子
INSERT INTO sys_plan_quotas (plan_id, quota_type, quota_value, created_at)
VALUES
    (1, 'USER_LIMIT', 5, NOW()),
    (1, 'STORAGE', 1073741824, NOW()),
    (1, 'API_CALL', 1000, NOW()),
    (2, 'USER_LIMIT', 50, NOW()),
    (2, 'STORAGE', 10737418240, NOW()),
    (2, 'API_CALL', 10000, NOW()),
    (3, 'USER_LIMIT', 500, NOW()),
    (3, 'STORAGE', 107374182400, NOW()),
    (3, 'API_CALL', 100000, NOW());

-- 套餐模块白名单种子
-- 免费版（plan_id=1）：DASHBOARD + TENANT
INSERT INTO sys_plan_modules (plan_id, module, created_at)
VALUES
    (1, 'DASHBOARD', NOW()),
    (1, 'TENANT', NOW());

-- 标准版（plan_id=2）：DASHBOARD + OPM + SYSTEM + DICT + LOG + TENANT
INSERT INTO sys_plan_modules (plan_id, module, created_at)
VALUES
    (2, 'DASHBOARD', NOW()),
    (2, 'OPM', NOW()),
    (2, 'SYSTEM', NOW()),
    (2, 'DICT', NOW()),
    (2, 'LOG', NOW()),
    (2, 'TENANT', NOW());

-- 企业版（plan_id=3）：全模块
INSERT INTO sys_plan_modules (plan_id, module, created_at)
VALUES
    (3, 'DASHBOARD', NOW()),
    (3, 'OPM', NOW()),
    (3, 'SYSTEM', NOW()),
    (3, 'DICT', NOW()),
    (3, 'TENANT', NOW()),
    (3, 'PERMISSION', NOW()),
    (3, 'LOG', NOW()),
    (3, 'INTERNAL_MESSAGE', NOW()),
    (3, 'FILE', NOW()),
    (3, 'TASK', NOW());

-- 监控告警规则（指标 tag：GO_GOROUTINES/GO_MEM_ALLOC_MB/DB_OPEN_CONNECTIONS/DB_PING_FAIL/REDIS_DB_SIZE；
-- 运算 tag：GE/LE；渠道 tag：EMAIL/WEBHOOK。DB_PING_FAIL 是布尔指标，op/threshold 留空。
-- last_firing=上次扫描是否越限；last_alerted_at 有值而 last_firing=false 表示「曾触发后已恢复」）
INSERT INTO monitor_alert_rules (name, metric, op, threshold, cooldown_minutes, channel, target,
                                 is_enabled, last_firing, last_value, last_alerted_at,
                                 remark, created_by, updated_by, created_at, updated_at) VALUES
    ('Go 协程数过高告警', 'GO_GOROUTINES', 'GE', 500, 30, 'EMAIL', 'ops@example.com',
     true, true, 612, NOW() - INTERVAL 5 MINUTE,
     '协程数超 500 视为疑似泄漏，邮件通知值班', 1, 1, NOW() - INTERVAL 30 DAY, NOW() - INTERVAL 5 MINUTE),
    ('Go 内存占用过高告警', 'GO_MEM_ALLOC_MB', 'GE', 1024, 30, 'WEBHOOK', 'https://hooks.example.com/alert/go-mem',
     true, false, 456.8, NOW() - INTERVAL 26 HOUR,
     '内存超 1GB 回调运维机器人，昨日触发后已回落', 1, 1, NOW() - INTERVAL 25 DAY, NOW() - INTERVAL 26 HOUR),
    ('数据库连接数过高告警', 'DB_OPEN_CONNECTIONS', 'GE', 80, 15, 'WEBHOOK', 'https://hooks.example.com/alert/db-conn',
     true, true, 87, NOW() - INTERVAL 12 MINUTE,
     '连接池接近上限，回调告警群', 1, 1, NOW() - INTERVAL 20 DAY, NOW() - INTERVAL 12 MINUTE),
    ('数据库连通性告警', 'DB_PING_FAIL', NULL, NULL, 5, 'EMAIL', 'ops@example.com',
     true, false, NULL, NULL,
     '布尔指标：ping 失败即触发，无需阈值', 1, 1, NOW() - INTERVAL 18 DAY, NOW() - INTERVAL 18 DAY),
    ('Redis 键数量过高告警', 'REDIS_DB_SIZE', 'GE', 100000, 60, 'EMAIL', 'dba@example.com',
     true, true, 128450, NOW() - INTERVAL 47 MINUTE,
     '键数量超十万，提示评估淘汰策略', 1, 1, NOW() - INTERVAL 10 DAY, NOW() - INTERVAL 47 MINUTE),
    ('Redis 键数量异常回落告警', 'REDIS_DB_SIZE', 'LE', 1000, 60, 'EMAIL', 'dba@example.com',
     true, false, 8642, NOW() - INTERVAL 3 DAY,
     '键数量骤降，提示缓存被清空或大量淘汰', 1, 1, NOW() - INTERVAL 8 DAY, NOW() - INTERVAL 3 DAY),
    ('旧版内存告警（停用）', 'GO_MEM_ALLOC_MB', 'GE', 2048, 30, 'EMAIL', 'legacy@example.com',
     false, false, NULL, NULL,
     '已被 WEBHOOK 版本替代，保留备查', 1, 1, NOW() - INTERVAL 60 DAY, NOW() - INTERVAL 60 DAY);

-- ============================================================
-- 增补：空表演示数据（通知模板 / AI agent 快照 / 组织岗位关联 /
--       权限策略 / 数据范围·字段权限 / MFA / 工作流委托）
-- ============================================================

-- 通知模板（占位符语法 {{var}}；code 唯一）
INSERT INTO notification_templates (name, code, title_template, content_template, is_enabled, remark, created_by, updated_by, created_at, updated_at) VALUES
    ('验证码通知模板', 'verify-code', '{{title}}', '您的验证码是 {{code}}，{{expireMinutes}} 分钟内有效，请勿泄露给他人。', true, '验证码类通知（登录/重置/绑定）', 1, 1, NOW() - INTERVAL 45 DAY, NOW() - INTERVAL 45 DAY),
    ('内部消息通知模板', 'internal-message', '新站内信：{{title}}', '{{senderName}} 向您发送了一条站内信：{{content}}，请及时查收。', true, '站内信到达提醒', 1, 1, NOW() - INTERVAL 44 DAY, NOW() - INTERVAL 44 DAY),
    ('监控告警通知模板', 'monitor-alert', '【告警】{{metricName}} 越限', '指标 {{metricName}} 当前值 {{value}}，已越过阈值 {{threshold}}（规则：{{ruleName}}），请及时处理。', true, '监控告警外发文本', 1, 1, NOW() - INTERVAL 40 DAY, NOW() - INTERVAL 40 DAY);

-- AI agent 应用 + 修订快照（graph 为画布 JSON；SAVE=更新前留底，RESTORE=恢复前留底）
INSERT INTO sys_ai_agent_apps (tenant_id, name, description, graph, enabled, created_by, created_at, updated_at) VALUES
    (0, '客服问答助手', '基于知识库检索的客服问答智能体（演示）',
     '{"nodes":[{"id":"start_1","type":"start","position":{"x":120,"y":90},"data":{"inputVars":[{"name":"question","label":"question","required":true}]}},{"id":"kb_1","type":"knowledge","position":{"x":150,"y":180},"data":{"topK":3}},{"id":"llm_1","type":"llm","position":{"x":180,"y":240},"data":{"systemPrompt":"你是客服助手，优先依据检索到的知识回答。","userPrompt":"参考：{{kb_1.chunks}} 问题：{{start_1.question}}","temperature":0.3}},{"id":"end_1","type":"end","position":{"x":240,"y":330},"data":{"output":"{{llm_1.answer}}"}}],"edges":[{"source":"start_1","target":"kb_1"},{"source":"kb_1","target":"llm_1"},{"source":"llm_1","target":"end_1"}]}',
     true, 1, NOW() - INTERVAL 35 DAY, NOW() - INTERVAL 5 DAY);

INSERT INTO sys_ai_agent_revisions (tenant_id, app_id, graph, source, created_by, created_at)
SELECT a.tenant_id, a.id, '{"nodes":[{"id":"start_1","type":"start","position":{"x":120,"y":90},"data":{"inputVars":[{"name":"question","label":"question","required":true}]}}],"edges":[]}', 'SAVE', 1, NOW() - INTERVAL 30 DAY
FROM sys_ai_agent_apps a
WHERE a.tenant_id = 0 AND a.name = '客服问答助手'
UNION ALL
SELECT a.tenant_id, a.id, '{"nodes":[{"id":"start_1","type":"start","position":{"x":120,"y":90},"data":{"inputVars":[{"name":"question","label":"question","required":true}]}},{"id":"llm_1","type":"llm","position":{"x":180,"y":180},"data":{"systemPrompt":"你是客服助手。","userPrompt":"请回答：{{start_1.question}}","temperature":0.3}},{"id":"end_1","type":"end","position":{"x":240,"y":270},"data":{"output":"{{llm_1.answer}}"}}],"edges":[{"source":"start_1","target":"llm_1"},{"source":"llm_1","target":"end_1"}]}', 'SAVE', 1, NOW() - INTERVAL 10 DAY
FROM sys_ai_agent_apps a
WHERE a.tenant_id = 0 AND a.name = '客服问答助手'
UNION ALL
SELECT a.tenant_id, a.id, '{"nodes":[{"id":"start_1","type":"start","position":{"x":120,"y":90},"data":{"inputVars":[{"name":"question","label":"question","required":true}]}},{"id":"kb_1","type":"knowledge","position":{"x":150,"y":180},"data":{"topK":3}},{"id":"llm_1","type":"llm","position":{"x":180,"y":240},"data":{"systemPrompt":"你是客服助手，优先依据检索到的知识回答。","userPrompt":"参考：{{kb_1.chunks}} 问题：{{start_1.question}}","temperature":0.3}},{"id":"end_1","type":"end","position":{"x":240,"y":330},"data":{"output":"{{llm_1.answer}}"}}],"edges":[{"source":"start_1","target":"kb_1"},{"source":"kb_1","target":"llm_1"},{"source":"llm_1","target":"end_1"}]}', 'RESTORE', 1, NOW() - INTERVAL 5 DAY
FROM sys_ai_agent_apps a
WHERE a.tenant_id = 0 AND a.name = '客服问答助手';

-- 演示角色（sys_roles 由服务启动播种，此处只做守卫增量插入，不 TRUNCATE）
INSERT INTO sys_roles (tenant_id, code, name, type, data_scope, status, sort_order, description, remark, is_protected, created_by, updated_by, created_at, updated_at)
SELECT 1, 'demo:dept-manager', '部门主管（演示）', 'TENANT', 'CUSTOM', 'ON', 90,
       '演示：数据范围 CUSTOM + 字段级权限黑名单', '演示数据范围与字段权限的样例角色，未绑定任何用户', false, 1, 1, NOW() - INTERVAL 35 DAY, NOW() - INTERVAL 35 DAY
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM sys_roles WHERE tenant_id = 1 AND code = 'demo:dept-manager');

-- 角色数据范围绑定（CUSTOM → 技术部 + 华北大区）
INSERT INTO sys_role_org_units (tenant_id, role_id, org_unit_id, created_by, created_at)
SELECT r.tenant_id, r.id, o.id, 1, NOW() - INTERVAL 35 DAY
FROM sys_roles r
JOIN sys_org_units o ON o.tenant_id = r.tenant_id
WHERE r.tenant_id = 1 AND r.code = 'demo:dept-manager' AND o.code IN ('TECH', 'NORTH');

-- 角色字段级权限（User 资源黑名单 mobile/email）
INSERT INTO sys_role_field_permissions (tenant_id, role_id, resource, field_name, created_by, created_at)
SELECT r.tenant_id, r.id, f.resource, f.field_name, 1, NOW() - INTERVAL 35 DAY
FROM sys_roles r
JOIN (SELECT 'User' AS resource, 'mobile' AS field_name UNION ALL SELECT 'User', 'email') f
WHERE r.tenant_id = 1 AND r.code = 'demo:dept-manager';

-- 用户 MFA 因子（DISABLED 不参与登录闸门，仅作已停用认证器展示）
INSERT INTO sys_user_mfa_factors (tenant_id, user_id, method, secret_hash, display_name, status, created_at, updated_at) VALUES
    (1, 2, 'TOTP', 'demo-disabled-not-a-real-secret', '旧手机认证器（已停用）', 'DISABLED', NOW() - INTERVAL 60 DAY, NOW() - INTERVAL 30 DAY);

-- 用户直挂组织/岗位（tenant_admin → 技术部/技术部经理，主组织）
INSERT INTO sys_user_org_units (tenant_id, user_id, org_unit_id, position_id, is_primary, status, assigned_at, assigned_by, remark, created_by, created_at)
SELECT o.tenant_id, 2, o.id, p.id, true, 'ACTIVE', NOW() - INTERVAL 90 DAY, 2, '演示：用户直挂组织', 1, NOW() - INTERVAL 90 DAY
FROM sys_org_units o
JOIN sys_positions p ON p.tenant_id = o.tenant_id
WHERE o.tenant_id = 1 AND o.code = 'TECH' AND p.code = 'TECH-MANAGER-001';

INSERT INTO sys_user_positions (tenant_id, user_id, position_id, is_primary, status, assigned_at, assigned_by, remark, created_by, created_at)
SELECT p.tenant_id, 2, p.id, true, 'ACTIVE', NOW() - INTERVAL 90 DAY, 2, '演示：用户直挂岗位', 1, NOW() - INTERVAL 90 DAY
FROM sys_positions p
WHERE p.tenant_id = 1 AND p.code = 'TECH-MANAGER-001';

-- membership 多组织/多岗位关联（挂到上方 tenant_admin 的 membership）
INSERT INTO sys_membership_org_units (tenant_id, membership_id, org_unit_id, position_id, role_id, is_primary, status, assigned_at, assigned_by, remark, created_by, created_at)
SELECT m.tenant_id, m.id, o.id, p.id, m.role_id, true, 'ACTIVE', NOW() - INTERVAL 90 DAY, 2, '演示：membership 多组织挂靠', 1, NOW() - INTERVAL 90 DAY
FROM sys_memberships m
JOIN sys_org_units o ON o.tenant_id = m.tenant_id
JOIN sys_positions p ON p.tenant_id = m.tenant_id
WHERE m.tenant_id = 1 AND m.user_id = 2 AND o.code = 'TECH' AND p.code = 'TECH-MANAGER-001';

INSERT INTO sys_membership_positions (tenant_id, membership_id, position_id, is_primary, status, assigned_at, assigned_by, remark, created_by, created_at)
SELECT m.tenant_id, m.id, p.id, true, 'ACTIVE', NOW() - INTERVAL 90 DAY, 2, '演示：membership 多岗位兼任', 1, NOW() - INTERVAL 90 DAY
FROM sys_memberships m
JOIN sys_positions p ON p.tenant_id = m.tenant_id
WHERE m.tenant_id = 1 AND m.user_id = 2 AND p.code = 'TECH-MANAGER-001';

-- 权限点动态策略（演示数据置 OFF，不参与真实鉴权；permission 按稳定 code 解析——权限行由服务启动播种）
INSERT INTO sys_permission_policies (status, permission_id, policy_engine, definition, version, eval_order, cache_ttl, created_by, created_at, updated_at)
SELECT 'OFF', p.id, 'CEL', '{"expression":"claims.tenant_id == request.tenant_id","description":"租户上下文一致性校验（演示）"}', 1, 10, 300, 1, NOW() - INTERVAL 30 DAY, NOW() - INTERVAL 30 DAY
FROM sys_permissions p
WHERE p.code = 'sys:tenant_manager'
UNION ALL
SELECT 'OFF', p.id, 'CASBIN', '{"model":"rbac","effect":"allow","policy":["p, demo_role, tenants, list"],"description":"租户列表访问的 ABAC 示例（演示）"}', 1, 20, 300, 1, NOW() - INTERVAL 28 DAY, NOW() - INTERVAL 28 DAY
FROM sys_permissions p
WHERE p.code = 'sys:manage_tenants';

-- 工作流委托（每委托人在租户内唯一；委托链演示 tenant_admin→admin 与 admin→tenant_admin）
INSERT INTO workflow_delegations (tenant_id, delegator_user_id, delegate_user_id, created_by, created_at) VALUES
    (1, 2, 1, 2, NOW() - INTERVAL 20 DAY),
    (0, 1, 2, 1, NOW() - INTERVAL 20 DAY);

-- 提交事务+恢复外键检查
COMMIT;
SET FOREIGN_KEY_CHECKS = 1;

SELECT '测试数据初始化完成' AS result;