export interface ChangePasswordRequest {
  id: string
  oldPassword: string
  newPassword: string
}

/**
 * 后台修改用户请求
 * @see POST /api/user/back/update
 */
export interface UserBackUpdateRequest {
  id: number
  nickname: string
  email: string
  intro: string
  avatar: string
  gender: number
  roleIds: number[]
}

/**
 * 后台新增用户请求
 * @see POST /api/user/back/add
 */
export interface UserBackCreateRequest {
  username: string
  password: string
  nickname: string
  email: string
  intro: string
  avatar: string
  gender: number
  roleIds: number[]
}
