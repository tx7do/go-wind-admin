import { defineStore } from "pinia";

import type {
  identityservicev1_ListOrgUnitResponse as ListOrgUnitResponse,
  identityservicev1_ListTenantResponse as ListTenantResponse,
  identityservicev1_ListUserResponse as ListUserResponse,
} from "@/api/generated/admin/service/v1";
import { useAppUserStore } from '@go-wind/admin-element';
import { fetchListTenants, fetchListOrgUnits, fetchListUsers } from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";

interface UserViewState {
  loading: boolean; // 加载状
  currentTenantId: string | undefined; // 当前选中的租户ID
  currentOrgUnitId: string | undefined; // 当前选中的组织ID

  userList: ListUserResponse; // 用户列表
  tenantList: ListTenantResponse; // 租户列表
  orgUnitList: ListOrgUnitResponse; // 组织列表
}

/**
 * 用户视图状态管理
 */
export const useUserViewStore = defineStore("user-view", {
  state: (): UserViewState => ({
    currentTenantId: undefined,
    currentOrgUnitId: undefined,
    loading: false,
    userList: { items: [], total: "0" },
    tenantList: { items: [], total: "0" },
    orgUnitList: { items: [], total: "0" },
  }),

  actions: {
    /**
     * 获取租户列表
     */
    async fetchTenantList(formValues?: any): Promise<ListTenantResponse> {
      this.loading = true;
      try {
        this.tenantList = await fetchListTenants(
          new PaginationQuery({
            formValues: { ...formValues, status: "ON" },
          })
        );
        return this.tenantList;
      } catch (error) {
        console.error("获取租户列表失败:", error);
        this.resetTenantList();
      } finally {
        this.loading = false;
      }

      return this.tenantList;
    },

    /**
     * 根据租户获取组织列表
     */
    async fetchOrgUnitList(formValues?: any): Promise<ListOrgUnitResponse> {
      this.loading = true;
      try {
        this.orgUnitList = await fetchListOrgUnits(
          new PaginationQuery({
            formValues: {
              ...formValues,
              // 未选租户时不过滤（原默认 '0' 会把树查成恒空——组织都挂在真实租户下，
              // 平台根 tenant_id=0 没有任何组织；后端租户闸门对租户用户兜底）
              tenant_id: this.currentTenantId || undefined,
              status: "ON",
            },
          })
        );
      } catch (error) {
        console.error(`获取租户[${this.currentTenantId}]的组织失败:`, error);
        this.resetOrgUnitList();
      } finally {
        this.loading = false;
      }

      return this.orgUnitList;
    },

    /**
     * 根据租户以及组织获取用户列表
     */
    async fetchUserList(
      currentPage: number,
      pageSize: number,
      formValues: any
    ): Promise<ListUserResponse> {
      this.loading = true;
      try {
        this.userList = await fetchListUsers(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              // 与 fetchOrgUnitList 同语义（三端统一「默认全部、选租户过滤」）：
              // 原默认 '0' 只放行平台租户用户，租户用户在默认视图不可见；
              // 未选租户时省略过滤，后端租户闸门对租户用户兜底
              tenant_id: this.currentTenantId || undefined,
              org_unit_id: this.currentOrgUnitId,
            },
          })
        );
      } catch (error) {
        console.error(
          `获取租户[${this.currentTenantId}]组织[${this.currentOrgUnitId}]的用户失败:`,
          error
        );
        this.resetUserList();
      } finally {
        this.loading = false;
      }

      return this.userList;
    },

    resetTenantList() {
      this.tenantList = { items: [], total: "0" };
    },

    resetOrgUnitList() {
      this.orgUnitList = { items: [], total: "0" };
    },

    resetUserList() {
      this.userList = { items: [], total: "0" };
    },

    setCurrentTenantId(tenantId: string | undefined) {
      this.currentTenantId = tenantId;
      this.currentOrgUnitId = undefined;
    },

    setCurrentOrgUnitId(orgUnitId: string | undefined) {
      this.currentOrgUnitId = orgUnitId;
    },

    getCurrentTenantId(): string {
      const userStore = useAppUserStore();
      if (userStore.isTenantUser()) {
        return userStore.tenantId as string;
      }
      return this.currentTenantId ?? "";
    },

    /**
     * 当前用户是否为租户用户
     */
    isTenantUser(): boolean {
      const userStore = useAppUserStore();
      return userStore.isTenantUser();
    },
  },
});
