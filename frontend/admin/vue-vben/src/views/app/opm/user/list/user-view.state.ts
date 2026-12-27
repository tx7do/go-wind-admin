import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import {
  type identityservicev1_ListOrgUnitResponse as ListOrgUnitResponse,
  type identityservicev1_ListTenantResponse as ListTenantResponse,
  type identityservicev1_ListUserResponse as ListUserResponse,
} from '#/api';
import {
  fetchListOrgUnits,
  fetchListTenants,
  fetchListUsers,
  PaginationQuery,
} from '#/api';

const userStore = useUserStore();

interface UserViewState {
  loading: boolean; // 加载状态

  currentTenantId: string | undefined; // 当前选中的租户ID
  currentOrgUnitId: string | undefined; // 当前选中的组织ID

  userList: ListUserResponse; // 用户列表
  tenantList: ListTenantResponse; // 租户列表
  orgUnitList: ListOrgUnitResponse; // 组织列表
}

/**
 * 用户视图状态管理
 */
export const useUserViewStore = defineStore('user-view', {
  state: (): UserViewState => ({
    currentTenantId: undefined,
    currentOrgUnitId: undefined,
    loading: false,
    userList: { items: [], total: '0' },
    tenantList: { items: [], total: '0' },
    orgUnitList: { items: [], total: '0' },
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
            formValues: { ...formValues, status: 'ON' },
          }),
        );
        return this.tenantList;
      } catch (error) {
        console.error('获取租户列表失败:', error);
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
              // 三端统一「默认全部、选租户过滤」：显式 undefined 让 makeQueryString
              // 剥掉该键（原 ?? '' 空串是否等于不过滤依赖后端宽容，语义不明）
              tenant_id: this.currentTenantId || undefined,
              status: 'ON',
            },
          }),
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
      formValues: any,
    ): Promise<ListUserResponse> {
      this.loading = true;
      try {
        this.userList = await fetchListUsers(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              // 同 fetchOrgUnitList：默认全部、选租户过滤（显式 undefined 剥键）
              tenant_id: this.currentTenantId || undefined,
              org_unit_id: this.currentOrgUnitId,
            },
          }),
        );
      } catch (error) {
        console.error(
          `获取租户[${this.currentTenantId}]组织[${this.currentOrgUnitId}]的用户失败:`,
          error,
        );
        this.resetUserList();
      } finally {
        this.loading = false;
      }

      return this.userList;
    },

    resetTenantList() {
      this.tenantList = { items: [], total: '0' };
    },

    resetOrgUnitList() {
      this.orgUnitList = { items: [], total: '0' };
    },

    resetUserList() {
      this.userList = { items: [], total: '0' };
    },

    setCurrentTenantId(tenantId: string | undefined) {
      this.currentTenantId = tenantId;
      this.currentOrgUnitId = undefined;
    },

    setCurrentOrgUnitId(orgUnitId: string | undefined) {
      this.currentOrgUnitId = orgUnitId;
    },

    getCurrentTenantId(): string {
      if (userStore.isTenantUser()) {
        return userStore.tenantId ?? '';
      }
      return this.currentTenantId ?? '';
    },

    /**
     * 当前用户是否为租户用户（排除平台租户 tenantId === 0 / '0'）
     */
    isTenantUser(): boolean {
      return Number(userStore.userInfo?.tenantId ?? 0) > 0;
    },
  },
});
