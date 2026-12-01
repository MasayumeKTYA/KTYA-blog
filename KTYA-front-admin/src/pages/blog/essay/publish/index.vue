<script setup lang="ts">
import "md-editor-v3/lib/style.css";
import { MdEditor } from "md-editor-v3";
import type { UploadProps } from "ant-design-vue";
import { message } from "ant-design-vue";
import type { Ref, UnwrapRef } from "vue";
import {
  addCategory,
  addTag,
  articleCategory,
  articleTag,
  deleteCover,
  getArticle,
  publishArticle,
  uploadArticleFileStep,
  uploadArticleImage,
  uploadCover,
} from "~/api/blog/article";
import type { CategoryType, TagType } from "~/pages/blog/essay/publish/type.ts";
import { useMultiTab } from "~/stores/multi-tab.ts";
import { compressImage } from "~/utils/CompressedImage.ts";
import { useThreejs, type ThreeViewer } from "~/utils/threejs.ts";
const route = useRoute();

const multiTab = useMultiTab();
// 日夜切换
const mode: any = useColorMode();

const fileList = ref<UploadProps["fileList"]>([]);
// 预览Base64
const previewBase64 = ref<string>();
const formData = ref({
  categoryId: undefined,
  tagId: undefined,
  articleCover: "",
  articleTitle: undefined,
  articleContent: '',
  articleType: 1,
  isTop: 0,
  status: 1,
  id: 0,
});

function getBase64(img: Blob, callback: (base64Url: string) => void) {
  const reader = new FileReader();
  reader.addEventListener("load", () => callback(reader.result as string));
  reader.readAsDataURL(img);
}

const VNodes = defineComponent({
  props: {
    vnodes: {
      type: Object,
      required: true,
    },
  },
  render() {
    return this.vnodes;
  },
});

const inputRef = ref();
const categoryName = ref();
const tagName = ref();

// 分类
const categoryList: Ref<UnwrapRef<CategoryType[]>> = ref([]);
// 标签
const tagList: Ref<TagType[]> = ref([]);

onMounted(async () => {
  getFormData();
  await getCategory();
  await getTag();
});

async function getCategory() {
  const { data } = await articleCategory();
  categoryList.value = data;
}
async function getTag() {
  const { data } = await articleTag();
  tagList.value = data;
}

const categoryLoading = ref(false);

function addCategoryFunc(e: MouseEvent) {
  categoryLoading.value = true;
  e.preventDefault();
  const data = {
    categoryName: categoryName.value,
    id: categoryList.value[categoryList.value.length - 1].id + 1,
  };
  addCategory(data).then((res) => {
    if (res.code === 200) categoryLoading.value = false;
    categoryList.value.push(data);
  });
  categoryName.value = "";
  setTimeout(() => {
    inputRef.value?.focus();
  }, 0);
}

const tagLoading = ref(false);

function addTagFunc(e: MouseEvent) {
  tagLoading.value = true;
  e.preventDefault();
  const data = {
    tagName: tagName.value,
    id: tagList.value[tagList.value.length - 1].id + 1,
  };
  addTag(data).then((res) => {
    if (res.code === 200) tagLoading.value = false;
    tagList.value.push(data);
  });
  tagName.value = "";
  setTimeout(() => {
    inputRef.value?.focus();
  }, 0);
}

const beforeUpload: UploadProps["beforeUpload"] = async (file) => {
  const isJpgOrPng =
    file.type === "image/jpeg" ||
    file.type === "image/png" ||
    file.type === "image/webp";
  if (!isJpgOrPng) {
    message.error("文件格式必须是jpg或png或webp");
    return false;
  }
  // 压缩图片
  const compressedFile = await compressImage(file);
  // const isLt03M = compressedFile.size / 1024 / 1024 < 0.3;fileList
  // if (!isLt03M) {
  //   message.error("图片压缩后大于 0.3MB");
  //   return false;
  // }

  fileList.value = [compressedFile];
  getBase64(file, (base64Url: string) => {
    previewBase64.value = base64Url;
  });
  console.log(fileList.value);
  return false;
};

async function onFinish() {
  if (
    !formData.value.articleTitle ||
    !formData.value.categoryId ||
    !formData.value.tagId ||
    !formData.value.articleContent
  ) {
    message.warn("请检查是否填写完整");
    return;
  }
  console.log(fileList.value);
  if (!fileList.value) return;
  if (!formData.value.articleCover && fileList.value.length === 0) {
    message.warn("请上传文章封面");
    return;
  }

  if (fileList.value?.length === 0 && formData.value.articleCover) {
    publishArticle(formData.value).then((res) => {
      if (res.code === 200) message.success("发布成功");
      else message.error(`发布失败`);
    });
  } else {
    const articleCover = new FormData();
    const file = fileList.value[0] as unknown as File; // 明
    articleCover.append("articleCover", file, file.name);
    const resUpload = await uploadCover(articleCover);
    if (resUpload.code !== 200) message.error(`上传文章封面失败`);
    formData.value.articleCover = resUpload.data;
    publishArticle(formData.value)
      .then((res) => {
        if (res.code === 200) {
          message.success("发布成功");
          formData.value.categoryId = undefined;
          formData.value.tagId = undefined;
          formData.value.articleCover = "";
          formData.value.articleTitle = undefined;
          formData.value.articleContent = '';
          formData.value.articleType = 1;
          formData.value.isTop = 0;
          formData.value.status = 1;
          formData.value.id = 0;
          fileList.value = [];
          previewBase64.value = "";
        } else {
          message.error(`发布失败`);
          deleteCover(resUpload.data);
        }
      })
      .catch(() => {
        deleteCover(resUpload.data);
      });
  }
}

async function onUploadArticleImg(files: any, callback: any) {
  const res = await Promise.all(
    files.map(async (file: File) => {
      const compressedFile = await compressImage(file);
      return new Promise((rev, rej) => {
        const form = new FormData();
        form.append("articleImage", compressedFile, compressedFile.name);
        uploadArticleImage(form)
          .then((res) => {
            if (res.code === 200) rev(res.data);
          })
          .catch((error) => rej(error));
      });
    })
  );
  callback(res);
}

const toolbars: any = [
  "bold",
  "underline",
  "italic",
  "-",
  "title",
  "strikeThrough",
  "sub",
  "sup",
  "quote",
  "unorderedList",
  "orderedList",
  "task",
  "-",
  "codeRow",
  "code",
  "link",
  "image",
  0, // 自定义工具栏：上传文件（对应 defToolbars 下标）
  "table",
  "mermaid",
  "katex",
  "-",
  "revoke",
  "next",
  "save",
  "=",
  "pageFullscreen",
  "fullscreen",
  "preview",
  "htmlPreview",
  "catalog",
];

// 数据回显
function getFormData() {
  if (route.query.id) {
    getArticle(route.query.id as string).then((res) => {
      if (res.data) formData.value = res.data;
    });
  }
}

function close() {
  multiTab.close(route.fullPath);
}

const vnodeToolbars: Ref<any[]> = ref([]);

// ========== 自定义工具栏：上传文件（插入占位符）==========
const fileInputRef = ref<HTMLInputElement | null>(null);
// md-editor-v3 通过属性注入的插入方法
type EditorInsert = (
  generate: (selectedText: string) => {
    targetValue: string;
    select?: boolean;
    deviationStart?: number;
    deviationEnd?: number;
  },
) => void;
let editorInsert: EditorInsert | null = null;

/** 点击 toolbar 按钮时触发隐藏 file input */
function triggerFileUpload() {
  fileInputRef.value?.click();
}

/** 文件上传后在光标处插入占位符，占位符格式可自定义 */
async function handleFileSelected(e: Event) {
  const input = e.target as HTMLInputElement;
  const originalFile = input.files?.[0];
  if (!originalFile) return;
  try {
    const stepFile = new File([originalFile], originalFile.name, {
      type: 'model/step'  // 或 'application/step'
    });
    console.log(stepFile);

    const form = new FormData();
    form.append("file", stepFile, stepFile.name);
    const res = await uploadArticleFileStep(form);
    if (res.code !== 200) {
      message.error("文件上传失败");
      return;
    }
    // 自定义占位符格式：{{file:文件名:url}}
    // 可根据后端渲染约定调整，例如 [附件：xxx](url)
    const placeholder = `{threejs3d:“${res.data}“}`;
    insertText(placeholder);
  } catch {
    message.error("文件上传异常");
  } finally {
    // 清空以便重复选择同名文件
    input.value = "";
  }
}

/** 在编辑器光标处插入文本，无可用插入方法时追加到末尾 */
function insertText(text: string) {
  if (typeof editorInsert === "function") {
    // 官方约定：generate 返回插入内容，targetValue 为插入文本
    editorInsert(() => ({ targetValue: text }));
    return;
  }
  formData.value.articleContent += text
}

const UploadFileToolbar = defineComponent({
  name: "UploadFileToolbar",
  inheritAttrs: false,
  props: {
    insert: { type: Function, default: null },
  },
  setup(props) {
    editorInsert = props.insert as typeof editorInsert;
    return () =>
      h(
        "div",
        {
          class: "md-editor-toolbar-item",
          title: "上传文件并插入占位符",
          onClick: triggerFileUpload,
        },
        [
          h(
            "svg",
            {
              viewBox: "0 0 24 24",
              width: "16",
              height: "16",
              fill: "none",
              stroke: "currentColor",
              "stroke-width": "2",
              "stroke-linecap": "round",
              "stroke-linejoin": "round",
              // 工具栏项为 inline-block + text-align:center，这里做垂直居中
              style: {
                display: "inline-block",
                verticalAlign: "middle",
              },
            },
            [
              h("path", {
                d: "M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z",
              }),
              h("path", { d: "M14 3v5h5" }),
              h("path", { d: "M12 12v6" }),
              h("path", { d: "M9 15h6" }),
            ]
          ),
        ]
      );
  },
});

// 将自定义按钮注入工具栏（toolbars 中用数字 0 引用）
vnodeToolbars.value.push(h(UploadFileToolbar));

// ========== 预览自定义渲染：把 {type:"value"} 占位符渲染成自定义内容 ==========
const editorWrapRef = ref<HTMLElement | null>(null);
// 匹配 {threejs3d:"xxx"} 这类占位符，type 为类型，value 为内容（如模型地址）
const PLACEHOLDER_RE = /\{threejs3d:[^}]+\}/g


const { initScene } = useThreejs();

/** 已创建的 three 实例，预览重建或页面卸载时负责销毁 */
const viewerHandles = new Map<
  HTMLDivElement,
  { viewer: ThreeViewer; stopLoadingWatch: () => void }
>();

/** 预览 innerHTML 整体替换后，销毁已脱离文档的实例，避免 WebGL 上下文泄漏 */
function disposeDetachedViewers() {
  viewerHandles.forEach(({ viewer, stopLoadingWatch }, div) => {
    if (div.isConnected) return;
    stopLoadingWatch();
    viewer.destroy();
    viewerHandles.delete(div);
  });
}

onBeforeUnmount(() => {
  viewerHandles.forEach(({ viewer, stopLoadingWatch }) => {
    stopLoadingWatch();
    viewer.destroy();
  });
  viewerHandles.clear();
});

/** 遍历预览 DOM，把纯文本占位符替换为自定义内容 */
function renderPlaceholders(root: ParentNode) {

  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);

  const textNodes: Text[] = [];
  while (walker.nextNode()) {
    const node = walker.currentNode as Text;
    const parent = node.parentElement;
    // 跳过代码块与已处理过的节点
    if (!parent || parent.closest("pre, code, .md-custom-rendered")) continue;
    PLACEHOLDER_RE.lastIndex = 0;
    if (PLACEHOLDER_RE.test(node.nodeValue || "")) {
      textNodes.push(node);
    }
  }

  textNodes.forEach((textNode, index) => {
    const text = textNode.nodeValue || ""
    console.log(text);
    const PLACEHOLDER_RE2 = /\{threejs3d:\s*"([^"]*)"\s*\}/g;
    let match;
    let url: string = ''
    while ((match = PLACEHOLDER_RE2.exec(text))) {
      url = match[1];
    }
    const div = document.createElement("div");
    div.id = "viewerRef" + index;
    div.className = "three-step-viewer is-loading";
    div.style.width = "100%";
    div.style.height = "320px";
    div.setAttribute('path', url)

    // 加载遮罩：initScene 内部把 loading 置为 true，解析完成后置为 false
    const loader = document.createElement("div");
    loader.className = "three-step-viewer__loading";
    loader.innerHTML = '<span class="three-step-viewer__spinner"></span><span>模型解析中…</span>';
    div.appendChild(loader);

    textNode.replaceWith(div);

    // 每个容器一个独立的 three 实例，loading 也各管各的
    const viewer = initScene(div);
    const stopLoadingWatch = watch(
      viewer.loading,
      (val) => div.classList.toggle("is-loading", val),
      { immediate: true },
    );
    viewerHandles.set(div, { viewer, stopLoadingWatch });
  });
}

/** 预览 html 每次更新后重新处理占位符 */
function refreshPlaceholders() {
  nextTick(() => {
    disposeDetachedViewers();
    editorWrapRef.value
      ?.querySelectorAll<HTMLElement>(".md-editor-preview")
      .forEach((root) => renderPlaceholders(root));
  });
}


onMounted(refreshPlaceholders);
</script>

<template>
  <layout :is-list="false">
    <template #form-items>
      <a-form-item label="标题" style="margin-right: 1rem">
        <a-input v-model:value="formData.articleTitle" placeholder="输入文章标题" style="width: 15em" />
      </a-form-item>
      <a-form-item label="分类" style="margin-right: 1rem">
        <a-space>
          <a-select v-if="categoryList" v-model:value="formData.categoryId" :loading="categoryLoading"
            placeholder="选择分类" style="width: 15em" :options="categoryList.map((item) => ({
              value: item.id,
              label: item.categoryName,
            }))
              ">
            <template #dropdownRender="{ menuNode: menu }">
              <VNodes :vnodes="menu" />
              <a-divider style="margin: 4px 0" />
              <a-space style="padding: 4px 8px">
                <a-input ref="inputRef" v-model:value="categoryName" placeholder="添加分类" />
                <a-button type="text" @click="addCategoryFunc">
                  <template #icon>
                    <plus-outlined />
                  </template>
                  添加
                </a-button>
              </a-space>
            </template>
          </a-select>
        </a-space>
      </a-form-item>
      <a-form-item label="标签" style="margin-right: 1rem">
        <a-select v-if="tagList" v-model:value="formData.tagId" mode="multiple" :loading="tagLoading" placeholder="选择标签"
          style="width: 15em" :options="tagList.map((item) => ({ value: item.id, label: item.tagName }))
            ">
          <template #dropdownRender="{ menuNode: menu }">
            <VNodes :vnodes="menu" />
            <a-divider style="margin: 4px 0" />
            <a-space style="padding: 4px 8px">
              <a-input ref="inputRef" v-model:value="tagName" placeholder="添加标签" />
              <a-button type="text" @click="addTagFunc">
                <template #icon>
                  <plus-outlined />
                </template>
                添加
              </a-button>
            </a-space>
          </template>
        </a-select>
      </a-form-item>
      <a-form-item label="类型" style="margin-right: 1rem">
        <a-select v-model:value="formData.articleType" style="width: 15em">
          <a-select-option :value="1"> 原创 </a-select-option>
          <a-select-option :value="2"> 转载 </a-select-option>
          <a-select-option :value="3"> 翻译 </a-select-option>
        </a-select>
      </a-form-item>
      <a-form-item label="状态" style="margin-right: 1rem">
        <a-space>
          <a-select v-model:value="formData.status" style="width: 120px">
            <a-select-option :value="1"> 公开 </a-select-option>
            <a-select-option :value="2"> 私密 </a-select-option>
            <a-select-option :value="3"> 草稿 </a-select-option>
          </a-select>
        </a-space>
      </a-form-item>
      <a-form-item label="是否顶置" style="margin-right: 1rem">
        <a-select v-model:value="formData.isTop" style="width: 13em">
          <a-select-option :value="1"> 是 </a-select-option>
          <a-select-option :value="0"> 否 </a-select-option>
        </a-select>
      </a-form-item>
      <a-form-item>
        <a-space>
          <template v-if="previewBase64 || formData.articleCover">
            <a-popover title="预览">
              <template #content>
                <a-image :width="200" :src="previewBase64 || formData.articleCover" />
              </template>
              <a-upload :file-list="fileList" :before-upload="beforeUpload" :max-count="1" :show-upload-list="false">
                <a-button>
                  <PictureOutlined />
                  上传封面
                </a-button>
              </a-upload>
            </a-popover>
          </template>
          <template v-else>
            <a-upload :file-list="fileList" :before-upload="beforeUpload" :max-count="1"
              :show-upload-list="{ showRemoveIcon: false }">
              <a-button>
                <PictureOutlined />
                上传封面
              </a-button>
            </a-upload>
          </template>
          <a-button type="primary" @click="onFinish"> 发布 </a-button>
          <a-button class="orange" style="margin-right: 10px" @click="close">
            <template #icon>
              <CloseOutlined />
            </template>
            关闭
          </a-button>
        </a-space>
      </a-form-item>
    </template>
    <template #table-content>
      <div ref="editorWrapRef" style="height: 80vh; width: 100%">
        <MdEditor v-model="formData.articleContent" :theme="mode" style="height: 80vh" :toolbars="toolbars"
          :def-toolbars="vnodeToolbars" @onUploadImg="onUploadArticleImg" @onHtmlChanged="refreshPlaceholders" />
        <!-- 隐藏的文件选择器，由自定义 toolbar 按钮触发 -->
        <input accept=".step,.stp,model/step,application/step" ref="fileInputRef" type="file" style="display: none"
          @change="handleFileSelected" />
      </div>
    </template>
  </layout>
</template>

<style lang="scss">
/* 容器由 renderPlaceholders 动态创建，没有 scoped 属性，因此使用全局类名 */
.three-step-viewer {
  position: relative;
  overflow: hidden;
  background: #f0f2f5;
}

.three-step-viewer__loading {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: none;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #8c8c8c;
  font-size: 13px;
  background: rgba(240, 242, 245, 0.9);
}

.three-step-viewer.is-loading .three-step-viewer__loading {
  display: flex;
}

.three-step-viewer__spinner {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(0, 0, 0, 0.12);
  border-top-color: #1677ff;
  border-radius: 50%;
  animation: three-step-viewer-spin 0.8s linear infinite;
}

@keyframes three-step-viewer-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
