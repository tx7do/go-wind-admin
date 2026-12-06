import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const routes: RouteRecordRaw[] = [
  {
    name: "Workflow",
    path: "/workflow",
    component: Layout,
    meta: {
      icon: "lucide:git-branch",
      order: 3,
      title: "routes.workflow.title",
      authority: ["sys:platform_admin", "sys:tenant_manager"],
    },
    children: [
      {
        name: "WorkflowApprovalCenter",
        path: "/workflow/approval-center",
        component: () => import("@/pages/app/workflow/approval-center.vue"),
        meta: {
          order: 1,
          icon: "lucide:check-check",
          title: "routes.workflow.approvalCenter",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
    ],
  },
];

export default routes;
