/**
 * 角色对象（对应 docs/role_api.md）
 * 注意：后端列表/详情接口返回字段名为 roleNname（后端拼写），页面使用前需映射为 roleName
 */
export interface RoleItem {
  id: number
  roleName: string
  roleKey: string
  status: number
  orderNum: string
  remark: string | null
  createTime: string
  updateTime: string
}

/**
 * 分页查询角色列表参数
 * @see POST /api/role/list
 */
export interface RoleListParams {
  page?: number
  pageSize?: number
  roleName?: string
  roleString?: string
  status?: number
  createStartTime?: string
  createEndTime?: string
}

/**
 * 分页查询角色列表结果
 */
export interface RoleListResult {
  list: RoleItem[]
  total: number
  page: number
  size: number
}

/**
 * 新增 / 更新角色参数
 * @see POST /api/role | PUT /api/role（更新时 id 必填）
 */
export interface RoleUpsertParams {
  id?: number
  roleName: string
  roleKey: string
  status?: number
  orderNum?: string
  remark?: string
}
