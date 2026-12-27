import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const routes: RouteRecordRaw[] = [
  {
    name: "BI",
    path: "/bi",
    component: Layout,
    meta: {
      icon: "lucide:pie-chart",
      order: 20,
      title: "routes.bi.title",
      authority: ["sys:platform_admin", "sys:tenant_manager"],
    },
    children: [
      {
        name: "BiDashboard",
        path: "/bi/dashboard",
        component: () => import("@/pages/app/bi/dashboard/index.vue"),
        meta: {
          order: 1,
          icon: "lucide:bar-chart-big",
          title: "routes.bi.dashboard",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
      {
        name: "BiManage",
        path: "/bi/manage",
        component: () => import("@/pages/app/bi/manage.vue"),
        meta: {
          order: 2,
          icon: "lucide:panels-top-left",
          title: "routes.bi.manage",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
      {
        name: "BiDesigner",
        path: "/bi/designer",
        component: () => import("@/pages/app/bi/designer/index.vue"),
        meta: {
          order: 3,
          icon: "lucide:paintbrush",
          title: "routes.bi.designer",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
    ],
  },
];

export default routes;
