<script setup lang="ts">
import { message } from "ant-design-vue";
import type { Rule } from "ant-design-vue/es/form";
import { LoadingOutlined, PlusOutlined } from "@ant-design/icons-vue";
import { userBackAdd, userUploadAvatar } from "~/api/user";
import { roleList } from "~/api/role";
import { compressImage } from "~/utils/CompressedImage.ts";
import type { UserBackCreateRequest } from "~/api/user/type.ts";

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits(["update:close", "submit"]);

const modalOpen = computed(() => props.open);
const loading = ref(false);
const avatarUploading = ref(false);
// 待提交的头像文件，点击确认时才真正上传，避免取消后产生未被引用的资源
const pendingAvatar = ref<File>();
const avatarPreviewUrl = ref("");
const formRef = ref();
const roleOptions = ref<{ label: string; value: number }[]>([]);

const formState = reactive<UserBackCreateRequest>({
  username: "",
  password: "",
  nickname: "",
  email: "",
  intro: "",
  avatar: "",
  gender: 0,
  roleIds: [],
});

const rules: Record<string, Rule[]> = {
  username: [{ required: true, message: "请输入用户名", trigger: "blur" }],
  password: [
    { required: true, message: "请输入密码", trigger: "blur" },
    { min: 6, message: "密码长度不能少于 6 位", trigger: "blur" },
  ],
  email: [
    { required: true, message: "请输入用户邮箱", trigger: "blur" },
    { type: "email", message: "邮箱格式不正确", trigger: "blur" },
  ],
};

watch(
  () => props.open,
  (value) => {
    if (value) openModal();
    else closeModal();
  }
);

async function openModal() {
  clearPendingAvatar();
  formRef.value?.resetFields();
  const roleRes = await roleList({ page: 1, pageSize: 100 });
  roleOptions.value = (roleRes?.data?.list ?? []).map((item: any) => ({
    label: item.roleName ?? item.roleNname,
    value: Number(item.id),
  }));
}

async function handleOk() {
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  loading.value = true;
  const uploadSuccess = await uploadPendingAvatar();
  if (!uploadSuccess) {
    loading.value = false;
    return;
  }
  const res = await userBackAdd({ ...formState });
  loading.value = false;
  if (res?.code === 200) {
    message.success("新增成功");
    emit("submit");
    emit("update:close");
  }
}

// 选择头像：仅本地预览，不立即上传
async function beforeUploadAvatar(file: File) {
  const isImage = ["image/jpeg", "image/png", "image/webp"].includes(file.type);
  if (!isImage) {
    message.error("头像格式必须是 jpg、png 或 webp");
    return false;
  }
  avatarUploading.value = true;
  try {
    const compressedFile = await compressImage(file);
    clearPendingAvatar();
    pendingAvatar.value = compressedFile;
    avatarPreviewUrl.value = URL.createObjectURL(compressedFile);
    message.success("头像已选择，点击确认后生效");
  } catch {
    message.error("图片处理失败");
  } finally {
    avatarUploading.value = false;
  }
  return false;
}

// 提交时才上传头像，未提交则不会产生无用文件
async function uploadPendingAvatar() {
  if (!pendingAvatar.value) return true;
  const formData = new FormData();
  formData.append("avatarFile", pendingAvatar.value, pendingAvatar.value.name);
  const res = await userUploadAvatar(formData);
  if (res?.code !== 200 || !res.data) {
    message.error(`头像上传失败：${res?.message ?? ""}`);
    return false;
  }
  formState.avatar = res.data;
  pendingAvatar.value = undefined;
  return true;
}

// 释放本地预览地址，丢弃未提交的文件
function clearPendingAvatar() {
  if (avatarPreviewUrl.value) URL.revokeObjectURL(avatarPreviewUrl.value);
  avatarPreviewUrl.value = "";
  pendingAvatar.value = undefined;
}

function closeModal() {
  loading.value = false;
  avatarUploading.value = false;
  clearPendingAvatar();
  formRef.value?.resetFields();
}

function handleClose() {
  emit("update:close");
}
</script>

<template>
  <a-modal v-model:open="modalOpen" title="新增用户" width="600px" ok-text="确认" cancel-text="取消" :confirm-loading="loading"
    @ok="handleOk" @cancel="handleClose">
    <a-form ref="formRef" :model="formState" :rules="rules" :label-col="{ span: 5 }" :wrapper-col="{ span: 18 }"
      style="margin-top: 1rem">
      <a-form-item label="用户名" name="username">
        <a-input v-model:value="formState.username" placeholder="请输入用户名" />
      </a-form-item>
      <a-form-item label="密码" name="password">
        <a-input-password v-model:value="formState.password" placeholder="请输入密码（至少 6 位）"
          autocomplete="new-password" />
      </a-form-item>
      <a-form-item label="用户昵称" name="nickname">
        <a-input v-model:value="formState.nickname" placeholder="请输入用户昵称" show-count :maxlength="20" />
      </a-form-item>
      <a-form-item label="用户邮箱" name="email">
        <a-input v-model:value="formState.email" placeholder="请输入用户邮箱" />
      </a-form-item>
      <a-form-item label="用户性别" name="gender">
        <a-radio-group v-model:value="formState.gender">
          <a-radio :value="0">未知</a-radio>
          <a-radio :value="1">男</a-radio>
          <a-radio :value="2">女</a-radio>
        </a-radio-group>
      </a-form-item>
      <a-form-item label="用户头像" name="avatar">
        <a-upload list-type="picture-card" class="avatar-uploader" :show-upload-list="false"
          :before-upload="beforeUploadAvatar">
          <img v-if="(avatarPreviewUrl || formState.avatar) && !avatarUploading"
            :src="avatarPreviewUrl || formState.avatar" alt="用户头像" />
          <div v-else>
            <LoadingOutlined v-if="avatarUploading" />
            <PlusOutlined v-else />
            <div class="ant-upload-text">上传头像</div>
          </div>
        </a-upload>
        <div v-if="pendingAvatar" class="avatar-tip">已选择头像，点击「确认」后才会保存</div>
      </a-form-item>
      <a-form-item label="用户角色" name="roleIds">
        <a-select v-model:value="formState.roleIds" mode="multiple" placeholder="请选择用户角色" :options="roleOptions"
          allow-clear />
      </a-form-item>
      <a-form-item label="个人简介" name="intro">
        <a-textarea v-model:value="formState.intro" placeholder="请输入个人简介" show-count :maxlength="100" :rows="3" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<style scoped lang="scss">
.avatar-uploader {
  :deep(.ant-upload) {
    width: 100px;
    height: 100px;
    margin: 0;
  }

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.avatar-tip {
  margin-top: 8px;
  font-size: 12px;
  color: #999;
}
</style>
