// 查询所有用户
import { message } from "ant-design-vue";
import type {
  ChangePasswordRequest,
  UserBackCreateRequest,
  UserBackUpdateRequest,
} from "~/api/user/type.ts";

export async function userList() {
  return useGet("/user/list").catch((msg) => message.warn(msg));
}

/**
 * 搜索用户
 */
export async function userSearch(data: any) {
  return usePost("/user/search", data).catch((msg) => message.warn(msg));
}

/**
 * 修改状态
 * @param id 用户id
 * @param status 状态
 */
export async function userUpdateStatus(id: string, status: number) {
  return usePost("/user/update/status", { id, status });
}

/**
 * 用户详细
 * @param id 用户id
 */
export async function userDetail(id: string) {
  return useGet(`/user/details/${id}`).catch((msg) => message.warn(msg));
}

/**
 * 删除用户
 * @param ids 用户id
 */
export async function userDelete(ids: string[]) {
  return useDelete("/user/delete", { ids }).catch((msg) => message.warn(msg));
}
/**
 * 修改密码
 * @param id 用户id
 * @param oldPassword 旧密码
 * @param newPassword 确认密码
 */

export async function userChangePassword(data: ChangePasswordRequest) {
  return usePost("/user/info/update", data).catch((msg) => message.warn(msg));
}

/**
 * 后台修改用户
 * @see POST /api/user/back/update
 */
export async function userBackUpdate(data: UserBackUpdateRequest) {
  return usePost("/user/back/update", data).catch((msg) => message.warn(msg));
}

/**
 * 后台新增用户
 * @see POST /api/user/back/add
 */
export async function userBackAdd(data: UserBackCreateRequest) {
  return usePost("/user/back/add", data).catch((msg) => message.warn(msg));
}

/**
 * 上传用户头像
 * @see POST /api/user/auth/upload/avatar
 */
export async function userUploadAvatar(data: FormData) {
  return usePost("/user/auth/upload/avatar", data, {
    headers: {
      "Content-Type": "multipart/form-data",
    },
  }).catch((msg) => message.warn(msg));
}
/**
 * 查询用户关联角色
 * @param id 用户id
 */
export async function userRoleList(id: string) {
  return useGet(`/user/back/userRoles/${id}`).catch((msg) => message.warn(msg));
}
