import { defineStore } from "pinia";

import type {
  permissionservicev1_ListPermissionGroupResponse as ListPermissionGroupResponse,
  permissionservicev1_ListPermissionResponse as ListPermissionResponse,
} from "@/api/generated/admin/service/v1";
import { fetchListPermissionGroups, fetchListPermissions } from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";

/**
 * 权限视图状态接口
 */
interface PermissionViewState {
  loading: boolean; // 加载状态
  needReloadGroupList: boolean; // 是否需要重新加载分组列表
  needReloadPermissionList: boolean; // 是否需要重新加载权限列表

  currentGroupId: null | string; // 当前选中的分组ID
  currentGroup: any | null; // 当前选中的分组对象
  groupList: ListPermissionGroupResponse; // 权限分组列表
  permList: ListPermissionResponse; // 权限列表
}

/**
 * 权限视图状态
 */
export const usePermissionViewStore = defineStore("permission-view", {
  state: (): PermissionViewState => ({
    currentGroupId: null,
    currentGroup: null,
    loading: false,
    needReloadGroupList: false,
    needReloadPermissionList: false,
    groupList: { items: [], total: "0" },
    permList: { items: [], total: "0" },
  }),

  actions: {
    /**
     * 获取分组列表
     */
    async fetchGroupList(currentPage: number, pageSize: number, formValues: any) {
      this.loading = true;
      try {
        this.groupList = await fetchListPermissionGroups(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues,
          })
        );
        return this.groupList;
      } catch (error) {
        console.error("获取权限分组失败:", error);
        this.resetGroupList();
      } finally {
        this.loading = false;
      }

      return this.groupList;
    },

    /**
     * 根据分组ID获取权限列表
     * @param groupId 分组ID
     * @param currentPage
     * @param pageSize
     * @param formValues
     */
    async fetchPermissionList(
      groupId: null | string,
      currentPage: number,
      pageSize: number,
      formValues: any
    ) {
      if (!groupId) {
        this.resetPermissionList();
        return this.permList;
      }

      this.loading = true;
      try {
        this.permList = await fetchListPermissions(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              group_id: groupId,
            },
          })
        );
      } catch (error) {
        console.error(`获取分组[${groupId}]的权限点失败:`, error);
        this.resetPermissionList();
      } finally {
        this.loading = false;
      }

      return this.permList;
    },

    /**
     * 设置当前选中的分组ID，并联动刷新权限列表
     * @param groupId 分组ID
     * @param group 分组对象
     */
    async setCurrentGroupId(groupId: string, group?: any) {
      this.currentGroupId = groupId; // 更新当前选中的分组ID
      this.currentGroup = group ?? null;
      this.needReloadPermissionList = true;
    },

    resetGroupList() {
      this.groupList = { items: [], total: "0" };
    },

    resetPermissionList() {
      this.permList = { items: [], total: "0" };
    },

    reloadGroupList() {
      this.groupList = { items: [], total: "0" };
      this.permList = { items: [], total: "0" };
      this.currentGroupId = null;
      this.currentGroup = null;
      this.needReloadGroupList = true;
      this.needReloadPermissionList = true;
    },
  },
});
