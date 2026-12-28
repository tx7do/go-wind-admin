import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const routes: RouteRecordRaw[] = [
  {
    name: "Workflow",
    path: "/workflow",
    component: Layout,
    meta: {
      icon: "lucide:workflow",
      order: 30,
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
      {
        name: "WorkflowDesigner",
        path: "/workflow/designer",
        component: () => import("@/pages/app/workflow/designer.vue"),
        meta: {
          activePath: "/workflow/approval-center",
          hideInMenu: true,
          icon: "lucide:pencil-ruler",
          title: "pages.workflow.designerTitle",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
      {
        name: "WorkflowLeaveDemo",
        path: "/workflow/leave-demo",
        component: () => import("@/pages/app/workflow/leave-demo.vue"),
        meta: {
          order: 2,
          icon: "lucide:plane",
          title: "routes.workflow.leaveDemo",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
    ],
  },
];

export default routes;
