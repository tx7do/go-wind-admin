-- =====================================================================
-- 工作流模块测试种子数据（workflow_seed_demo）
-- 生成：2026-12-07，来源：本地 gwa 库实跑导出（pg_dump --inserts）
--
-- 用途：全新（或重置后）的 gwa 库上，一键铺出可用的审批中心测试场景：
--   · 测试租户（code=t1，挂「测试套餐」，套餐含 WORKFLOW 模块白名单
--     + WORKFLOW_INSTANCE 配额 100/月）
--   · 租户管理员 tenant_admin / Abcd@1234（租户管理员角色）
--   · 两个已启用定义：approval-demo v1（审批人=tenant_admin，提交后出现
--     PENDING 待办）/ approval-self v2（审批人=发起人，提交即自审自动通过）
--   · leave-demo v1（M4 请假示例的审批定义，审批人=tenant_admin）——
--     预置后 ensureLeaveDefinition 检测到已有定义会跳过自举
--   · 第二个用户 zhang_san / Abcd@1234（普通员工，同角色绑定）+ 一条
--     tenant_admin → zhang_san 的审批委托（覆盖 workflow_delegations 表）
--   · 两个 approval 实例及任务/令牌/日志：#3 进行中（PENDING 待
--     tenant_admin 审）、#4 已通过
--   · 两个请假单实例链：#5 已通过（挂业务单据 leave #1，zhang_san 申请、
--     tenant_admin 审批，含完整 SUBMIT/APPROVE 日志）、#6 进行中（挂
--     leave #2，PENDING 待 tenant_admin 审）——sys_leave_requests 的
--     instance_id 与实例的 business_id 双向对得上，审批中心/请假页/
--     通知扇出（APPROVAL_FINISHED）都能拿这批数据走通
--
-- 适用时机：**后端至少空库启动一次之后**（Go 侧播种已铺平台默认：
-- admin/Abcd@1234、平台管理员、菜单/API/权限、租户管理员模板）。
-- 本文件按显式 id 插入：假定播种 admin=id 1、平台管理员角色=id 1、
-- 租户管理员模板=id 2（全新库的自然序）。
--
-- 用法：psql -U postgres -d gwa -f backend/sql/workflow_seed_demo.sql
-- 兼容：PG 16+（已剔除 pg_dump 17 头部的 transaction_timeout 与 restrict
--       元命令——citus 线上库是 PG 16，带着它们第一步 SET 就炸）
-- 注意：幂等性未做（重复执行撞主键）；重置请先 TRUNCATE 相关表。
-- =====================================================================
--
-- PostgreSQL database dump
--

-- Dumped from database version 17.12 (Debian 17.12-1.pgdg12+1)
-- Dumped by pg_dump version 17.12 (Debian 17.12-1.pgdg12+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: sys_plans; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.sys_plans (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, name, version, expiry_policy, data_retention_days, description) VALUES (1, '2026-12-07 09:57:56.962052+08', NULL, NULL, 1, NULL, NULL, NULL, '测试套餐', 'FREE', 'READONLY', NULL, '工作流模块测试用（种子脚本生成）');


--
-- Data for Name: sys_plan_modules; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.sys_plan_modules (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, module, plan_id) VALUES (1, '2026-12-07 09:58:16.138016+08', NULL, NULL, 1, NULL, NULL, 'WORKFLOW', 1);


--
-- Data for Name: sys_plan_quotas; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.sys_plan_quotas (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, quota_type, quota_value, plan_id) VALUES (1, '2026-12-07 09:58:16.166985+08', NULL, NULL, 1, NULL, NULL, 'WORKFLOW_INSTANCE', 100, 1);


--
-- Data for Name: sys_tenants; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.sys_tenants (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, name, code, logo_url, domain, industry, admin_user_id, status, type, audit_status, subscription_at, unsubscribe_at, subscription_plan, expired_at, plan_id) VALUES (1, '2026-12-07 09:58:16.193402+08', NULL, NULL, 1, NULL, NULL, '工作流测试种子', '测试租户', 't1', NULL, NULL, NULL, 2, 'ON', 'PAID', NULL, NULL, NULL, NULL, NULL, 1);


--
-- Data for Name: workflow_definitions; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.workflow_definitions (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, remark, code, version, node_config, form_schema, definition_status) VALUES (1, '2026-12-07 09:59:31.012744+08', '2026-12-07 09:59:31.117256+08', NULL, 1, 1, NULL, 1, '种子：单节点审批（审批人 tenant_admin）', 'approval-demo', 1, '{"version": 1, "key": "approval-demo", "name": "approval-demo", "nodes": [{"id": "start", "type": "startEvent", "name": "提交", "ui": {"x": 100, "y": 200}}, {"id": "approve", "type": "userTask", "name": "审批", "approver": {"rules": [{"kind": "USER", "value": "2"}], "strategy": "ANY"}, "ui": {"x": 300, "y": 200}}, {"id": "end", "type": "endEvent", "ui": {"x": 600, "y": 200}}], "edges": [{"id": "f1", "source": "start", "target": "approve"}, {"id": "f2", "source": "approve", "target": "end"}]}', '[]', 'ENABLED');
INSERT INTO public.workflow_definitions (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, remark, code, version, node_config, form_schema, definition_status) VALUES (2, '2026-12-07 09:59:31.147065+08', '2026-12-07 09:59:31.24745+08', NULL, 1, 1, NULL, 1, '种子：自审自动通过路径（审批人=发起人）', 'approval-self', 2, '{"version": 1, "key": "approval-self", "name": "approval-self", "nodes": [{"id": "start", "type": "startEvent", "name": "提交", "ui": {"x": 100, "y": 200}}, {"id": "approve", "type": "userTask", "name": "审批", "approver": {"rules": [{"kind": "USER", "value": "1"}], "strategy": "ANY"}, "ui": {"x": 300, "y": 200}}, {"id": "end", "type": "endEvent", "ui": {"x": 600, "y": 200}}], "edges": [{"id": "f1", "source": "start", "target": "approve"}, {"id": "f2", "source": "approve", "target": "end"}]}', '[]', 'ENABLED');


--
-- Data for Name: workflow_instances; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.workflow_instances (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, instance_status, form_data, business_type, business_id, definition_key, definition_version, parent_instance_id, parent_token_id, ended_at, definition_id) VALUES (3, '2026-12-07 10:05:39.37053+08', '2026-12-07 10:05:39.37053+08', NULL, 1, NULL, NULL, 1, 'PENDING', '{"days":2,"reason":"种子：等 tenant_admin 审批"}', NULL, NULL, 'approval-demo', 1, NULL, NULL, NULL, 1);
INSERT INTO public.workflow_instances (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, instance_status, form_data, business_type, business_id, definition_key, definition_version, parent_instance_id, parent_token_id, ended_at, definition_id) VALUES (4, '2026-12-07 10:05:39.418192+08', '2026-12-07 10:05:39.435963+08', NULL, 1, NULL, NULL, 1, 'APPROVED', '{"days":1,"reason":"种子：自审自动通过"}', NULL, NULL, 'approval-self', 2, NULL, NULL, '2026-12-07 10:05:39.435963+08', 2);


--
-- Data for Name: workflow_logs; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (5, '2026-12-07 10:05:39.372537+08', '2026-12-07 10:05:39.372537+08', NULL, 1, NULL, NULL, 1, '', 'SUBMIT', NULL, 3);
INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (6, '2026-12-07 10:05:39.419473+08', '2026-12-07 10:05:39.419473+08', NULL, 1, NULL, NULL, 1, '', 'SUBMIT', NULL, 4);
INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (7, '2026-12-07 10:05:39.428329+08', '2026-12-07 10:05:39.428329+08', NULL, 1, NULL, NULL, 1, 'approve', 'APPROVE', '审批人为申请人本人，自动通过', 4);


--
-- Data for Name: workflow_tasks; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.workflow_tasks (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, assignee_user_id, reminded_at, escalated_at, task_status, token_id, task_name, outcome, comment, due_at, ended_at, candidate_groups, instance_id) VALUES (3, '2026-12-07 10:05:39.377622+08', '2026-12-07 10:05:39.377622+08', NULL, NULL, NULL, NULL, 1, 'approve', 2, NULL, NULL, 'PENDING', 3, '审批', NULL, NULL, NULL, NULL, NULL, 3);
INSERT INTO public.workflow_tasks (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, assignee_user_id, reminded_at, escalated_at, task_status, token_id, task_name, outcome, comment, due_at, ended_at, candidate_groups, instance_id) VALUES (4, '2026-12-07 10:05:39.423488+08', '2026-12-07 10:05:39.42778+08', NULL, NULL, NULL, NULL, 1, 'approve', 1, NULL, NULL, 'APPROVED', 4, '审批', 'APPROVE', '审批人为申请人本人，自动通过', NULL, '2026-12-07 10:05:39.42778+08', NULL, 4);


--
-- Data for Name: workflow_tokens; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.workflow_tokens (id, created_at, updated_at, deleted_at, node_id, token_status, parent_id, child_instance_id, due_at, locals, instance_id) VALUES (3, '2026-12-07 10:05:39.37053+08', '2026-12-07 10:05:39.377622+08', NULL, 'approve', 'WAITING', NULL, NULL, NULL, NULL, 3);
INSERT INTO public.workflow_tokens (id, created_at, updated_at, deleted_at, node_id, token_status, parent_id, child_instance_id, due_at, locals, instance_id) VALUES (4, '2026-12-07 10:05:39.418192+08', '2026-12-07 10:05:39.434229+08', NULL, 'end', 'ENDED', NULL, NULL, NULL, NULL, 4);


--
-- Name: sys_plan_modules_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.sys_plan_modules_id_seq', 1, true);


--
-- Name: sys_plan_quotas_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.sys_plan_quotas_id_seq', 1, true);


--
-- Name: sys_plans_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.sys_plans_id_seq', 2, true);


--
-- Name: sys_tenants_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.sys_tenants_id_seq', 1, true);


--
-- Name: workflow_definitions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.workflow_definitions_id_seq', 2, true);


--
-- Name: workflow_instances_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.workflow_instances_id_seq', 4, true);


--
-- Name: workflow_logs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.workflow_logs_id_seq', 7, true);


--
-- Name: workflow_tasks_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.workflow_tasks_id_seq', 4, true);


--
-- Name: workflow_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.workflow_tokens_id_seq', 4, true);


--
-- PostgreSQL database dump complete
--



-- ============================================================
-- 以下为过滤行：租户管理员用户/凭证/角色与绑定（平台播种的 admin 行
-- 不在此文件内，避免与启动播种冲突）
-- ============================================================
INSERT INTO public.sys_roles (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, description, sort_order, tenant_id, status, name, code, is_protected, type, data_scope, parent_id, home_path) VALUES (3, '2026-12-07 09:58:16.198364+08', NULL, NULL, 1, NULL, NULL, NULL, '租户管理员角色，拥有租户内所有功能的操作权限，可管理用户、角色及租户内所有资源', 2, 1, 'ON', '租户管理员', 'tenant:manager', true, 'TENANT', 'ALL', NULL, NULL);
INSERT INTO public.sys_user_credentials (id, created_at, updated_at, deleted_at, tenant_id, user_id, identity_type, identifier, credential_type, credential, is_primary, status, extra_info, provider, provider_account_id, activate_token_hash, activate_token_expires_at, activate_token_used_at, reset_token_hash, reset_token_expires_at, reset_token_used_at) VALUES (2, '2026-12-07 09:58:16.411841+08', '2026-12-07 10:09:01.393809+08', NULL, 1, 2, 'USERNAME', 'tenant_admin', 'PASSWORD_HASH', '$2a$12$OZFOzZnDcuTrVJBXNNpV3eyL/StRcNwkLK3R2UrvJeo5.gsXq5R0a', true, 'ENABLED', '{"password_history": ["$2a$12$0oDzH/Wb3C26BuRKqZTQIepcER44Jkmp3jyHGpK1Dhkjd2j.p.oJq"]}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.sys_users (id, created_by, updated_by, deleted_by, created_at, updated_at, deleted_at, remark, tenant_id, username, nickname, realname, email, mobile, telephone, avatar, address, region, locale, description, gender, last_login_at, last_login_ip, locked_until, status) VALUES (2, 1, NULL, NULL, '2026-12-07 09:58:16.204306+08', NULL, NULL, NULL, 1, 'tenant_admin', '租户管理员', NULL, NULL, '', '', NULL, '', '', '', NULL, 'SECRET', NULL, NULL, NULL, 'NORMAL');

INSERT INTO public.sys_user_roles (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, user_id, role_id, start_at, end_at, assigned_at, assigned_by, is_primary, status) VALUES (2, '2026-12-07 09:58:16.206434+08', NULL, NULL, NULL, NULL, NULL, 1, 2, 3, '2026-12-07 09:58:16.206434+08', NULL, '2026-12-07 09:58:16.205382+08', NULL, true, 'ACTIVE');

-- 序列校准（显式 id 插入后推进各表自序列，后续业务插入不再撞号）
SELECT setval('public.sys_plans_id_seq', (SELECT max(id) FROM public.sys_plans));
SELECT setval('public.sys_plan_modules_id_seq', (SELECT max(id) FROM public.sys_plan_modules));
SELECT setval('public.sys_plan_quotas_id_seq', (SELECT max(id) FROM public.sys_plan_quotas));
SELECT setval('public.sys_tenants_id_seq', (SELECT max(id) FROM public.sys_tenants));
SELECT setval('public.sys_users_id_seq', (SELECT max(id) FROM public.sys_users));
SELECT setval('public.sys_user_credentials_id_seq', (SELECT max(id) FROM public.sys_user_credentials));
SELECT setval('public.sys_roles_id_seq', (SELECT max(id) FROM public.sys_roles));
SELECT setval('public.sys_user_roles_id_seq', (SELECT max(id) FROM public.sys_user_roles));
SELECT setval('public.workflow_definitions_id_seq', (SELECT max(id) FROM public.workflow_definitions));
SELECT setval('public.workflow_instances_id_seq', (SELECT max(id) FROM public.workflow_instances));
SELECT setval('public.workflow_tasks_id_seq', (SELECT max(id) FROM public.workflow_tasks));
SELECT setval('public.workflow_logs_id_seq', (SELECT max(id) FROM public.workflow_logs));
SELECT setval('public.workflow_tokens_id_seq', (SELECT max(id) FROM public.workflow_tokens));

-- ============================================================
-- M4 请假 demo：leave-demo 定义 + 员工用户 zhang_san + 两条完整实例链
-- （申请→审批/待审，sys_leave_requests.instance_id ↔ instances.business_id
-- 双向一致；定义已预置，ensureLeaveDefinition 检测到会跳过自举）
-- ============================================================

-- leave-demo 定义（审批人 tenant_admin，form_schema 四字段与申请表单同形）
INSERT INTO public.workflow_definitions (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, remark, code, version, node_config, form_schema, definition_status) VALUES (3, '2026-12-07 10:00:00+08', '2026-12-07 10:00:30+08', NULL, 1, 1, NULL, 1, '种子：请假审批（审批人 tenant_admin，租户可在设计器改造）', 'leave-demo', 1, '{"version": 1, "key": "leave-demo", "name": "请假申请", "nodes": [{"id": "start", "type": "startEvent", "name": "提交", "ui": {"x": 100, "y": 200}}, {"id": "approve", "type": "userTask", "name": "审批", "approver": {"rules": [{"kind": "USER", "value": "2"}], "strategy": "ANY"}, "ui": {"x": 300, "y": 200}}, {"id": "end", "type": "endEvent", "ui": {"x": 600, "y": 200}}], "edges": [{"id": "f1", "source": "start", "target": "approve"}, {"id": "f2", "source": "approve", "target": "end"}]}', '[{"key":"leaveType","label":"请假类型","type":"select","options":["PERSONAL","ANNUAL","SICK","COMPENSATORY"],"required":true},{"key":"startDate","label":"开始日期","type":"date","required":true},{"key":"endDate","label":"结束日期","type":"date","required":true},{"key":"reason","label":"请假事由","type":"textarea","required":true}]', 'ENABLED');

-- 员工 zhang_san（密码同 Abcd@1234，哈希复用 tenant_admin 行）：请假申请的发起人
INSERT INTO public.sys_users (id, created_by, updated_by, deleted_by, created_at, updated_at, deleted_at, remark, tenant_id, username, nickname, realname, email, mobile, telephone, avatar, address, region, locale, description, gender, last_login_at, last_login_ip, locked_until, status) VALUES (3, 2, NULL, NULL, '2026-12-07 10:01:00+08', NULL, NULL, NULL, 1, 'zhang_san', '张三', '张三', NULL, '', '', NULL, '', '', '', NULL, 'SECRET', NULL, NULL, NULL, 'NORMAL');
INSERT INTO public.sys_user_credentials (id, created_at, updated_at, deleted_at, tenant_id, user_id, identity_type, identifier, credential_type, credential, is_primary, status, extra_info, provider, provider_account_id, activate_token_hash, activate_token_expires_at, activate_token_used_at, reset_token_hash, reset_token_expires_at, reset_token_used_at) VALUES (3, '2026-12-07 10:01:00+08', NULL, NULL, 1, 3, 'USERNAME', 'zhang_san', 'PASSWORD_HASH', '$2a$12$OZFOzZnDcuTrVJBXNNpV3eyL/StRcNwkLK3R2UrvJeo5.gsXq5R0a', true, 'ENABLED', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.sys_user_roles (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, user_id, role_id, start_at, end_at, assigned_at, assigned_by, is_primary, status) VALUES (3, '2026-12-07 10:01:00+08', NULL, NULL, 2, NULL, NULL, 1, 3, 3, '2026-12-07 10:01:00+08', NULL, '2026-12-07 10:01:00+08', 2, true, 'ACTIVE');

-- 审批委托：tenant_admin → zhang_san（tenant 内委托人唯一，一人一代理人）
INSERT INTO public.workflow_delegations (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, delegator_user_id, delegate_user_id) VALUES (1, '2026-12-07 10:02:00+08', NULL, NULL, 2, NULL, NULL, 1, 2, 3);

-- 请假单（申请人均 zhang_san；审批人均 tenant_admin）
INSERT INTO public.sys_leave_requests (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, remark, leave_type, start_date, end_date, days, reason, status, instance_id) VALUES (1, '2026-12-07 10:03:00+08', '2026-12-07 10:06:00+08', NULL, 3, 3, NULL, 1, NULL, 'ANNUAL', '2026-12-14 00:00:00+08', '2026-12-15 00:00:00+08', 2, '种子：年假两天（zhang_san 申请，已通过）', 'APPROVED', 5);
INSERT INTO public.sys_leave_requests (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, remark, leave_type, start_date, end_date, days, reason, status, instance_id) VALUES (2, '2026-12-07 10:08:00+08', '2026-12-07 10:08:00+08', NULL, 3, NULL, NULL, 1, NULL, 'SICK', '2026-12-21 00:00:00+08', '2026-12-21 00:00:00+08', 1, '种子：病假一天（zhang_san 申请，审批中）', 'PENDING', 6);

-- 实例 #5：leave #1 的已通过链（business_type/business_id 指回单据）
INSERT INTO public.workflow_instances (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, instance_status, form_data, business_type, business_id, definition_key, definition_version, parent_instance_id, parent_token_id, ended_at, definition_id) VALUES (5, '2026-12-07 10:03:05+08', '2026-12-07 10:05:30+08', NULL, 3, NULL, NULL, 1, 'APPROVED', '{"business":"请假申请","leaveType":"ANNUAL","startDate":"2026-12-14","endDate":"2026-12-15","days":2,"reason":"种子：年假两天","requestId":1}', 'leave', 1, 'leave-demo', 1, NULL, NULL, '2026-12-07 10:05:30+08', 3);
INSERT INTO public.workflow_tokens (id, created_at, updated_at, deleted_at, node_id, token_status, parent_id, child_instance_id, due_at, locals, instance_id) VALUES (5, '2026-12-07 10:03:05+08', '2026-12-07 10:05:25+08', NULL, 'end', 'ENDED', NULL, NULL, NULL, NULL, 5);
INSERT INTO public.workflow_tasks (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, assignee_user_id, reminded_at, escalated_at, task_status, token_id, task_name, outcome, comment, due_at, ended_at, candidate_groups, instance_id) VALUES (5, '2026-12-07 10:03:06+08', '2026-12-07 10:05:20+08', NULL, NULL, 2, NULL, 1, 'approve', 2, NULL, NULL, 'APPROVED', 5, '审批', 'APPROVE', '同意，注意交接', NULL, '2026-12-07 10:05:20+08', NULL, 5);
INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (8, '2026-12-07 10:03:05+08', '2026-12-07 10:03:05+08', NULL, 3, NULL, NULL, 1, '', 'SUBMIT', NULL, 5);
INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (9, '2026-12-07 10:05:20+08', '2026-12-07 10:05:20+08', NULL, 2, NULL, NULL, 1, 'approve', 'APPROVE', '同意，注意交接', 5);

-- 实例 #6：leave #2 的审批中链（待 tenant_admin 审）
INSERT INTO public.workflow_instances (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, instance_status, form_data, business_type, business_id, definition_key, definition_version, parent_instance_id, parent_token_id, ended_at, definition_id) VALUES (6, '2026-12-07 10:08:05+08', '2026-12-07 10:08:05+08', NULL, 3, NULL, NULL, 1, 'PENDING', '{"business":"请假申请","leaveType":"SICK","startDate":"2026-12-21","endDate":"2026-12-21","days":1,"reason":"种子：病假一天","requestId":2}', 'leave', 2, 'leave-demo', 1, NULL, NULL, NULL, 3);
INSERT INTO public.workflow_tokens (id, created_at, updated_at, deleted_at, node_id, token_status, parent_id, child_instance_id, due_at, locals, instance_id) VALUES (6, '2026-12-07 10:08:05+08', '2026-12-07 10:08:06+08', NULL, 'approve', 'WAITING', NULL, NULL, NULL, NULL, 6);
INSERT INTO public.workflow_tasks (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, assignee_user_id, reminded_at, escalated_at, task_status, token_id, task_name, outcome, comment, due_at, ended_at, candidate_groups, instance_id) VALUES (6, '2026-12-07 10:08:06+08', '2026-12-07 10:08:06+08', NULL, NULL, NULL, NULL, 1, 'approve', 2, NULL, NULL, 'PENDING', 6, '审批', NULL, NULL, NULL, NULL, NULL, 6);
INSERT INTO public.workflow_logs (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, tenant_id, node_id, log_action, comment, instance_id) VALUES (10, '2026-12-07 10:08:05+08', '2026-12-07 10:08:05+08', NULL, 3, NULL, NULL, 1, '', 'SUBMIT', NULL, 6);

-- 序列校准（含委托表与请假表）
SELECT setval('public.workflow_delegations_id_seq', (SELECT max(id) FROM public.workflow_delegations));
SELECT setval('public.sys_leave_requests_id_seq', (SELECT max(id) FROM public.sys_leave_requests));
