import { defineStore } from 'pinia';

import {
  type permissionservicev1_ListPermissionGroupResponse as ListPermissionGroupResponse,
  type permissionservicev1_ListPermissionResponse as ListPermissionResponse,
} from '#/api';
import {
  fetchListPermissionGroups,
  fetchListPermissions,
  PaginationQuery,
} from '#/api';

/**
 * 权限视图状态接口
 */
interface PermissionViewState {
  loading: boolean; // 加载状态
  needReloadGroupList: boolean; // 是否需要重新加载分组列表
  needReloadPermissionList: boolean; // 是否需要重新加载权限列表

  currentGroupId: null | string; // 当前选中的分组ID
  groupList: ListPermissionGroupResponse; // 权限分组列表
  permList: ListPermissionResponse; // 权限列表
}

/**
 * 权限视图状态
 */
export const usePermissionViewStore = defineStore('permission-view', {
  state: (): PermissionViewState => ({
    currentGroupId: null,
    loading: false,
    needReloadGroupList: false,
    needReloadPermissionList: false,
    groupList: { items: [], total: '0' },
    permList: { items: [], total: '0' },
  }),

  actions: {
    /**
     * 获取分组列表
     */
    async fetchGroupList(
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      this.loading = true;
      try {
        this.groupList = await fetchListPermissionGroups(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues,
          }),
        );
        return this.groupList;
      } catch (error) {
        console.error('获取权限分组失败:', error);
        this.resetGroupList();
      } finally {
        this.loading = false;
      }

      return this.groupList;
    },

    /**
     * 根据分组ID获取权限列表
     * @param groupId 分组ID（空 = 不过滤，默认展示全部权限点——
     *   三端统一「默认全部、选分组过滤」语义，2026-12-05 对齐 users 页；
     *   原先空分组直接清空列表，右表初始恒为「暂无数据」。
     *   注意：分组表是平铺数据（61 组全部无 parentId，path 都是「/自身id/」，
     *   同名分组是按租户/模块播种的多份副本），不存在父子层级，
     *   服务端 group_id 精确匹配即完整语义；部分组本来就 0 权限点，不是 bug。）
     * @param currentPage
     * @param pageSize
     * @param formValues
     */
    async fetchPermissionList(
      groupId: null | string,
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      this.loading = true;
      try {
        this.permList = await fetchListPermissions(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              group_id: groupId ? groupId.toString() : undefined,
            },
          }),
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
     */
    async setCurrentGroupId(groupId: string) {
      this.currentGroupId = groupId; // 更新当前选中的分组ID
      this.needReloadPermissionList = true;
    },

    resetGroupList() {
      this.groupList = { items: [], total: '0' };
    },

    resetPermissionList() {
      this.permList = { items: [], total: '0' };
    },

    reloadGroupList() {
      this.groupList = { items: [], total: '0' };
      this.permList = { items: [], total: '0' };
      this.currentGroupId = '';
      this.needReloadGroupList = true;
      this.needReloadPermissionList = true;
    },
  },
});
