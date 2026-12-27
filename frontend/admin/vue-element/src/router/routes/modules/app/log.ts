import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const log: RouteRecordRaw[] = [
  {
    path: "/log",
    name: "LogAuditManagement",
    component: Layout,
    redirect: "/log/login-audit-logs",
    meta: {
      order: 120,
      icon: "lucide:scroll-text",
      title: "routes.log.moduleName",
      keepAlive: true,
      authority: ["sys:platform_admin"],
    },
    children: [
      {
        path: "login-audit-logs",
        name: "LoginAuditLog",
        meta: {
          order: 1,
          icon: "lucide:user-lock",
          title: "routes.log.loginAuditLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/login_audit_log/index.vue"),
      },

      {
        path: "operation-audit-logs",
        name: "OperationAuditLog",
        meta: {
          order: 2,
          icon: "lucide:file-pen-line",
          title: "routes.log.operationAuditLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/operation_audit_log/index.vue"),
      },

      {
        path: "api-audit-logs",
        name: "ApiAuditLog",
        meta: {
          order: 3,
          icon: "lucide:file-clock",
          title: "routes.log.apiAuditLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/api_audit_log/index.vue"),
      },

      {
        path: "data-access-audit-logs",
        name: "DataAccessAuditLog",
        meta: {
          order: 4,
          icon: "lucide:database-zap",
          title: "routes.log.dataAccessAuditLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/data_access_audit_log/index.vue"),
      },

      {
        path: "permission-audit-logs",
        name: "PermissionAuditLog",
        meta: {
          order: 5,
          icon: "lucide:shield-alert",
          title: "routes.log.permissionAuditLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/permission_audit_log/index.vue"),
      },

      {
        path: "policy-evaluation-logs",
        name: "PolicyEvaluationLog",
        meta: {
          order: 6,
          icon: "lucide:gavel",
          title: "routes.log.policyEvaluationLog",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/policy_evaluation_log/index.vue"),
      },
    ],
  },
];

export default log;
