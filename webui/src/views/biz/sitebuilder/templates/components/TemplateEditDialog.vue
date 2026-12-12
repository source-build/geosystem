<template>
  <el-dialog
    v-model="visible"
    :title="item ? '编辑模板' : admin ? '发布系统模板' : '分享站点模板'"
    width="min(780px, 94vw)"
    class="template-edit-dialog"
    :align-center="false"
    top="5vh"
    append-to-body
    destroy-on-close
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
    :show-close="!saving"
  >
    <el-alert
      :title="
        admin
          ? '系统模板面向全平台展示，请从自己的云空间选择展示图片。'
          : '分享后所有租户均可浏览和使用，当前发布会直接通过审核。'
      "
      type="info"
      :closable="false"
      show-icon
    />
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-position="top"
      class="template-form"
      :disabled="saving"
    >
      <el-form-item v-if="!item" label="来源项目" prop="project_id">
        <el-select
          v-model="form.project_id"
          filterable
          remote
          :remote-method="loadProjects"
          :loading="projectsLoading"
          placeholder="搜索自己的站点项目"
          class="full-width"
          @visible-change="
            (value) => {
              if (value && !projects.length) loadProjects('');
            }
          "
        >
          <el-option
            v-for="project in projects"
            :key="project.id"
            :label="project.name"
            :value="project.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="模板名称" prop="name"
        ><el-input
          v-model="form.name"
          maxlength="100"
          show-word-limit
          placeholder="例如：简洁企业品牌官网"
      /></el-form-item>
      <el-form-item label="模板介绍"
        ><el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          maxlength="1000"
          show-word-limit
          placeholder="介绍适用场景、页面结构与视觉特点，不要填写企业私密信息"
      /></el-form-item>
      <el-form-item label="通用创作要求"
        ><el-input
          v-model="form.instructions"
          type="textarea"
          :rows="3"
          maxlength="2000"
          show-word-limit
          placeholder="面向使用者的通用风格和内容组织要求，请勿放入原企业资料"
      /></el-form-item>
      <el-form-item label="封面图（1 张）">
        <div class="media-section">
          <el-image
            v-if="coverUrl"
            :src="coverUrl"
            alt="模板封面"
            class="cover-preview"
            fit="cover"
            :preview-src-list="[coverUrl]"
            preview-teleported
          />
          <el-button icon="Picture" @click="openPicker('cover')">{{
            coverUrl ? "更换封面" : "从云空间选择封面"
          }}</el-button>
        </div>
      </el-form-item>
      <el-form-item label="效果图（可选，选择 3～5 张）">
        <div class="screenshots-field">
          <div v-if="screenPreviews.length" class="screenshot-grid">
            <div
              v-for="(image, index) in screenPreviews"
              :key="image.key || image.url"
              class="screenshot-item"
            >
              <el-image
                :src="image.url"
                :alt="`效果图 ${index + 1}`"
                fit="cover"
                :preview-src-list="screenPreviews.map((value) => value.url)"
                :initial-index="index"
                preview-teleported
              />
              <div v-if="replacingImages" class="image-actions"
                ><el-button
                  text
                  size="small"
                  :disabled="index === 0"
                  :aria-label="`前移第 ${index + 1} 张效果图`"
                  @click="moveScreenshot(index, -1)"
                  ><el-icon><ArrowLeft /></el-icon></el-button
                ><span>{{ index + 1 }}</span
                ><el-button
                  text
                  size="small"
                  :disabled="index === screenshots.length - 1"
                  :aria-label="`后移第 ${index + 1} 张效果图`"
                  @click="moveScreenshot(index, 1)"
                  ><el-icon><ArrowRight /></el-icon></el-button
                ><el-button
                  text
                  size="small"
                  type="danger"
                  aria-label="移除效果图"
                  @click="screenshots.splice(index, 1)"
                  ><el-icon><Delete /></el-icon></el-button
              ></div>
            </div>
          </div>
          <div class="image-buttons"
            ><el-button icon="Picture" @click="openPicker('screenshots')">{{
              screenPreviews.length ? "重新选择效果图" : "从云空间选择效果图"
            }}</el-button
            ><el-button
              v-if="screenPreviews.length"
              text
              type="danger"
              @click="clearScreenshots"
              >不使用效果图</el-button
            ><el-button
              v-if="item && replacingImages"
              text
              @click="restoreImages"
              >保留原图片</el-button
            ></div
          >
        </div>
      </el-form-item>
      <p v-if="item && !replacingImages" class="form-help"
        >当前保留已关联图片。更换图片需重新选择整组封面和效果图，保存成功后才替换。</p
      >
      <el-alert
        title="仅公开脱敏后的页面结构、主题和上述通用要求，不复制原知识库、联系方式、云素材或运营内容绑定。展示图会公开展示，但再次 AI 构建不保证像素级一致。"
        type="warning"
        :closable="false"
        show-icon
      />
      <p class="form-help"
        >模板仅引用所选云空间图片。更换图片或删除模板只解除旧关联，不删除云空间文件。请选择可公开访问的图片；若在云空间删除图片，模板将无法展示该图片。</p
      >
    </el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button
        v-if="!item || item.status === 'draft'"
        :loading="saving"
        @click="save(false)"
        >保存草稿</el-button
      ><el-button
        type="primary"
        :loading="saving"
        @click="save(item ? item.status === 'published' : true)"
        >{{ item ? "保存修改" : "确认发布" }}</el-button
      ></template
    >
  </el-dialog>
  <CloudMediaPicker
    :key="pickerSession"
    v-model="pickerVisible"
    media-type="image"
    :multiple="pickerTarget === 'screenshots'"
    :max="5"
    :selected-keys="
      pickerTarget === 'cover'
        ? cover
          ? [cover.key]
          : []
        : screenshots.map((value) => value.key)
    "
    @confirm="confirmImages"
  />
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import type { FormInstance, FormRules } from "element-plus";
import CloudMediaPicker, {
  type SelectedMedia,
} from "@/components/CloudMediaPicker/index.vue";
import { querySiteProjectList, type SiteProject } from "@/api/biz/siteBuilder";
import {
  createTemplateRequestKey,
  shareSiteTemplate,
  updateSiteTemplate,
  type SiteTemplate,
} from "@/api/biz/siteTemplate";
const props = defineProps<{
  modelValue: boolean;
  item?: SiteTemplate;
  project?: Pick<SiteProject, "id" | "name">;
  admin?: boolean;
}>();
const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "saved"): void;
}>();
const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit("update:modelValue", value),
});
const formRef = ref<FormInstance>();
const form = reactive({
  project_id: undefined as number | undefined,
  name: "",
  description: "",
  instructions: "",
});
const rules: FormRules = {
  name: [{ required: true, message: "请输入模板名称", trigger: "blur" }],
  project_id: [
    { required: true, message: "请选择来源项目", trigger: "change" },
  ],
};
const saving = ref(false);
const projects = ref<Array<Pick<SiteProject, "id" | "name">>>([]);
const projectsLoading = ref(false);
const cover = ref<SelectedMedia>();
const screenshots = ref<SelectedMedia[]>([]);
const replacingImages = ref(false);
const pickerVisible = ref(false);
const pickerTarget = ref<"cover" | "screenshots">("cover");
const pickerSession = ref(0);
const requestKey = ref("");
let requestBody = "";
let projectSearchVersion = 0;
const coverUrl = computed(() =>
  replacingImages.value ? cover.value?.url : props.item?.cover_url,
);
const screenPreviews = computed(() =>
  replacingImages.value
    ? screenshots.value
    : (props.item?.screenshots || []).map((value) => ({
        key: String(value.id),
        url: value.url,
      })),
);
watch(visible, (value) => {
  if (!value) return;
  Object.assign(form, {
    project_id: props.project?.id,
    name: props.item?.name || props.project?.name || "",
    description: props.item?.description || "",
    instructions: props.item?.snapshot?.instructions || "",
  });
  projects.value = props.project ? [props.project] : [];
  restoreImages();
  requestKey.value = createTemplateRequestKey();
  requestBody = "";
});

async function loadProjects(name: string) {
  const version = ++projectSearchVersion;
  projectsLoading.value = true;
  try {
    const { data: response } = await querySiteProjectList({
      name,
      page: 1,
      page_size: 50,
    });
    if (version !== projectSearchVersion) return;
    if (response.code !== 0) throw response;
    projects.value = response.result?.rows || [];
    if (
      props.project &&
      !projects.value.some((value) => value.id === props.project?.id)
    )
      projects.value.unshift(props.project);
  } catch (error: any) {
    if (version === projectSearchVersion)
      showToastFail(error?.err_msg || "加载来源项目失败");
  } finally {
    if (version === projectSearchVersion) projectsLoading.value = false;
  }
}
function openPicker(target: "cover" | "screenshots") {
  pickerTarget.value = target;
  pickerSession.value++;
  pickerVisible.value = true;
}
function confirmImages(media: SelectedMedia | SelectedMedia[]) {
  const values = Array.isArray(media) ? media : [media];
  if (!replacingImages.value) {
    cover.value = undefined;
    screenshots.value = [];
  }
  replacingImages.value = true;
  if (pickerTarget.value === "cover") cover.value = values[0];
  else screenshots.value = values.slice(0, 5);
  pickerVisible.value = false;
}
function moveScreenshot(index: number, direction: number) {
  const next = index + direction;
  if (next < 0 || next >= screenshots.value.length) return;
  [screenshots.value[index], screenshots.value[next]] = [
    screenshots.value[next],
    screenshots.value[index],
  ];
}
function clearScreenshots() {
  replacingImages.value = true;
  screenshots.value = [];
}
function restoreImages() {
  cover.value = undefined;
  screenshots.value = [];
  replacingImages.value = !props.item?.cover_url;
}
async function save(publish: boolean) {
  if (saving.value || !(await formRef.value?.validate().catch(() => false)))
    return;
  if (replacingImages.value && !cover.value?.key) {
    showToastFail("请选择 1 张封面；更换效果图时也需重新选择封面");
    return;
  }
  if (
    replacingImages.value &&
    screenshots.value.length > 0 &&
    screenshots.value.length < 3
  ) {
    showToastFail("效果图可不选，选择时必须为 3～5 张");
    return;
  }
  const data = {
    project_id: props.item ? undefined : form.project_id,
    name: form.name.trim(),
    description: form.description.trim(),
    instructions: form.instructions.trim(),
    cover_key: replacingImages.value ? cover.value?.key || "" : "",
    screenshot_keys: replacingImages.value
      ? screenshots.value.map((value) => value.key)
      : [],
    publish,
    version: props.item?.version,
    request_key: requestKey.value,
  };
  const body = JSON.stringify({ ...data, request_key: undefined });
  if (requestBody && requestBody !== body)
    requestKey.value = createTemplateRequestKey();
  requestBody = body;
  data.request_key = requestKey.value;
  saving.value = true;
  try {
    const { data: response } = await (props.item
      ? updateSiteTemplate(props.item.id, data, props.admin)
      : shareSiteTemplate(data, props.admin));
    if (response.code !== 0) throw response;
    showToastSuccess(
      props.item ? "模板已更新" : publish ? "模板已发布" : "草稿已保存",
    );
    visible.value = false;
    emit("saved");
  } catch (error: any) {
    showToastFail(error?.err_msg || "保存模板失败，请重试");
  } finally {
    saving.value = false;
  }
}
</script>

<style lang="scss" scoped>
.template-edit-dialog {
  display: flex;
  flex-direction: column;
  max-height: 90vh;
  margin-bottom: 5vh;

  :deep(.el-dialog__header),
  :deep(.el-dialog__footer) {
    flex-shrink: 0;
  }
  :deep(.el-dialog__body) {
    min-height: 0;
    overflow-y: auto;
  }
}
.template-form {
  margin-top: 18px;
}
.full-width,
.screenshots-field {
  width: 100%;
}
.media-section,
.image-buttons {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.cover-preview {
  width: 168px;
  height: 105px;
  border-radius: 8px;
}
.screenshot-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 10px;
  margin-bottom: 10px;
}
.screenshot-item {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  .el-image {
    display: block;
    width: 100%;
    height: 90px;
  }
}
.image-actions {
  display: flex;
  align-items: center;
  justify-content: space-around;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  .el-button {
    margin-left: 0;
    padding: 5px;
  }
}
.form-help {
  margin: 8px 0 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.7;
}
</style>
