import { message } from 'ant-design-vue'
import type { RoleListParams, RoleListResult, RoleUpsertParams } from '~/api/role/type'

/**
 * 分页查询角色列表（含条件搜索）
 * @see POST /api/role/list
 */
export async function roleList(params?: RoleListParams) {
  return usePost<RoleListResult>('/role/list', {
    page: 1,
    pageSize: 10,
    ...params,
  }).catch(msg => message.warn(msg))
}

/**
 * 查询角色详情
 * @see GET /api/role/:id
 */
export async function roleInfoById(id: string | number) {
  return useGet(`/role/${id}`).catch(msg => message.warn(msg))
}

/**
 * 新增角色
 * @see POST /api/role
 */
export async function roleInsert(data: RoleUpsertParams) {
  return usePost('/role', data).catch(msg => message.warn(msg))
}

/**
 * 更新角色（也可用于修改状态，id 必填）
 * @see PUT /api/role
 */
export async function roleUpdate(data: RoleUpsertParams) {
  return usePut('/role', data).catch(msg => message.warn(msg))
}

/**
 * 删除角色（软删除，单条）
 * @see DELETE /api/role/:id
 */
export async function roleDelete(id: string | number) {
  return useDelete(`/role/${id}`).catch(msg => message.warn(msg))
}
