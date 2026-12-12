<template>
  <section v-loading="loading" class="content-groups">
    <div class="panel-head">
      <h3>{{ kind === "carousel" ? "轮播图组" : "文章分类" }}</h3>
      <div class="panel-actions">
        <el-tooltip content="刷新列表" placement="top"
          ><el-button
            text
            size="small"
            icon="Refresh"
            :loading="loading"
            :disabled="busy"
            aria-label="刷新列表"
            @click="loadGroups"
        /></el-tooltip>
        <el-button
          text
          type="primary"
          size="small"
          icon="Plus"
          :disabled="busy"
          @click="editGroup()"
          >新增</el-button
        >
      </div>
    </div>
    <div class="group-list">
      <el-alert
        v-if="errorMessage"
        :title="errorMessage"
        type="error"
        :closable="false"
        show-icon
      />
      <div
        v-for="group in groups"
        :key="group.id"
        class="group-row"
        :class="{ active: selectedId === group.id }"
      >
        <button
          type="button"
          class="group-name"
          :disabled="isArchived(group)"
          @click="emit('select', group.id)"
          >{{ group.name
          }}<small v-if="isArchived(group)">已停用</small></button
        >
        <el-dropdown
          v-if="!isArchived(group)"
          :disabled="busy"
          trigger="click"
          @command="
            (command) =>
              command === 'edit' ? editGroup(group) : archiveGroup(group)
          "
        >
          <el-button
            text
            size="small"
            icon="MoreFilled"
            :aria-label="`管理${group.name}`"
          />
          <template #dropdown
            ><el-dropdown-menu
              ><el-dropdown-item command="edit"
                >编辑名称 / 排序</el-dropdown-item
              ><el-dropdown-item command="archive"
                >停用</el-dropdown-item
              ></el-dropdown-menu
            ></template
          >
        </el-dropdown>
      </div>
      <el-empty
        v-if="!loading && !groups.length"
        :description="
          kind === 'carousel' ? '先创建一个轮播图组' : '先创建文章分类'
        "
        :image-size="50"
      />
      <el-pagination
        v-if="total > 20"
        v-model:current-page="page"
        :page-size="20"
        :total="total"
        layout="prev, next"
        small
        @current-change="loadGroups"
      />
    </div>
    <div class="panel-note"
      ><el-icon><InfoFilled /></el-icon
      ><p
        >停用后保留数据，但不可再选用或编辑。被草稿或历史版本引用时不能停用。</p
      ></div
    >
  </section>
  <el-dialog
    v-model="dialogVisible"
    append-to-body
    :show-close="!busy"
    :title="
      form.id
        ? '编辑名称与排序'
        : kind === 'carousel'
          ? '新增轮播图组'
          : '新增文章分类'
    "
    width="min(440px, 94vw)"
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
  >
    <el-form label-position="top" @submit.prevent="submitGroup">
      <p v-if="kind === 'carousel'" class="form-hint"
        >一个轮播图组用于管理同一展示位置的图片或视频，可以混合轮播。先为图组命名，保存后再添加素材，最后在编辑器中选择使用。</p
      >
      <el-form-item
        :label="kind === 'carousel' ? '图组名称' : '分类名称'"
        required
      >
        <el-input
          v-model="form.name"
          maxlength="100"
          :placeholder="
            kind === 'carousel'
              ? '例如：首页顶部轮播、产品展示轮播'
              : '例如：公司新闻、行业资讯'
          "
        />
      </el-form-item>
      <el-form-item label="排序值"
        ><el-input-number v-model="form.sort_order" :min="0" :max="99999"
      /></el-form-item>
    </el-form>
    <template #footer
      ><el-button :disabled="busy" @click="dialogVisible = false"
        >取消</el-button
      ><el-button type="primary" :loading="busy" @click="submitGroup"
        >保存</el-button
      ></template
    >
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import { ElMessageBox } from "element-plus";
import {
  archiveArticleCategory,
  archiveCarouselGroup,
  articleCategoryOptions,
  carouselGroupOptions,
  listArticleCategories,
  listCarouselGroups,
  saveArticleCategory,
  saveCarouselGroup,
  type SiteContentGroup,
  type SiteContentOption,
} from "@/api/biz/siteContent";
const props = defineProps<{
  projectId: number;
  kind: "carousel" | "article";
  selectedId?: number;
}>();
const emit = defineEmits<{
  (event: "select", id: number): void;
  (event: "options", rows: SiteContentOption[]): void;
  (event: "close-blocked", blocked: boolean): void;
}>();
const groups = ref<SiteContentGroup[]>([]);
const page = ref(1);
const total = ref(0);
const loading = ref(false);
const busy = ref(false);
const errorMessage = ref("");
const dialogVisible = ref(false);
const form = reactive<{ id?: number; name: string; sort_order: number }>({
  name: "",
  sort_order: 0,
});
const closeBlocked = computed(() => busy.value || dialogVisible.value);
watch(closeBlocked, (blocked) => emit("close-blocked", blocked), {
  immediate: true,
  flush: "sync",
});
let generation = 0;
let requestId = 0;
function isArchived(group: SiteContentGroup) {
  return !!group.archived;
}

async function loadGroups() {
  const projectId = props.projectId;
  const current = generation;
  const request = ++requestId;
  if (!projectId) return;
  loading.value = true;
  errorMessage.value = "";
  try {
    const [listResponse, optionsResponse] = await Promise.all(
      props.kind === "carousel"
        ? [
            listCarouselGroups(projectId, page.value),
            carouselGroupOptions(projectId),
          ]
        : [
            listArticleCategories(projectId, page.value),
            articleCategoryOptions(projectId),
          ],
    );
    if (current !== generation || request !== requestId) return;
    const data = listResponse.data;
    if (data.code !== 0) throw data;
    if (optionsResponse.data.code !== 0) throw optionsResponse.data;
    groups.value = data.result?.rows || [];
    total.value = Number(data.result?.total) || 0;
    const options: SiteContentOption[] = optionsResponse.data.result || [];
    emit("options", options);
    if (!options.some((group) => group.id === props.selectedId))
      emit("select", options[0]?.id || 0);
  } catch (error: any) {
    if (current === generation && request === requestId)
      errorMessage.value = error?.err_msg || "加载分组失败";
  } finally {
    if (current === generation && request === requestId) loading.value = false;
  }
}

function editGroup(group?: SiteContentGroup) {
  if (busy.value) return;
  Object.assign(form, {
    id: group?.id,
    name: group?.name || "",
    sort_order: group?.sort_order || 0,
  });
  dialogVisible.value = true;
}

async function submitGroup() {
  if (busy.value || !form.name.trim()) {
    if (!form.name.trim()) showToastFail("请输入名称");
    return;
  }
  const current = generation;
  const projectId = props.projectId;
  const payload = { ...form, name: form.name.trim() };
  busy.value = true;
  try {
    const { data } = await (props.kind === "carousel"
      ? saveCarouselGroup(projectId, payload)
      : saveArticleCategory(projectId, payload));
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    dialogVisible.value = false;
    showToastSuccess("已保存");
    await loadGroups();
  } catch (error: any) {
    if (current === generation) showToastFail(error?.err_msg || "保存失败");
  } finally {
    if (current === generation) busy.value = false;
  }
}

async function archiveGroup(group: SiteContentGroup) {
  if (busy.value) return;
  const current = generation;
  const kind = props.kind;
  busy.value = true;
  try {
    const restrictions =
      kind === "carousel"
        ? "仍有素材正在处理时，也不能停用。"
        : "分类下仍有文章时，也不能停用。";
    await ElMessageBox.confirm(
      `停用「${group.name}」后，数据仍会保留，但不能再被站点模块选择使用，也不能继续编辑维护，公开内容接口不再读取它。当前没有重新启用入口，请确认该内容来源已不再需要。\n\n为保护站点展示和历史版本回滚，草稿、历史版本或未完成构建仍引用它时，系统会阻止停用，不会直接中断正在使用的内容。${restrictions}`,
      kind === "carousel" ? "停用轮播图组" : "停用文章分类",
      {
        type: "warning",
        confirmButtonText: "确认停用",
        cancelButtonText: "保留使用",
      },
    );
    if (current !== generation) return;
    const { data } = await (kind === "carousel"
      ? archiveCarouselGroup(group.id)
      : archiveArticleCategory(group.id));
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    showToastSuccess("已停用");
    await loadGroups();
  } catch (error: any) {
    if (current === generation && error !== "cancel" && error !== "close")
      showToastFail(error?.err_msg || "停用失败");
  } finally {
    if (current === generation) busy.value = false;
  }
}
watch(
  () => [props.projectId, props.kind] as const,
  () => {
    generation++;
    requestId++;
    groups.value = [];
    page.value = 1;
    total.value = 0;
    busy.value = false;
    dialogVisible.value = false;
    loadGroups();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  generation++;
  requestId++;
});
</script>

<style scoped lang="scss">
.form-hint {
  margin: 0 0 18px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.7;
}
.content-groups {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
}
.group-list {
  flex: 1;
  min-width: 0;
}
.panel-actions {
  display: flex;
  align-items: center;
  gap: 2px;
}
.panel-actions .el-button {
  margin-left: 0;
}
.group-row:hover {
  background: var(--el-fill-color-light);
}
.group-row.active .group-name {
  color: var(--el-color-primary);
  font-weight: 600;
}
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--el-border-color);
}
h3 {
  margin: 0;
  font-size: 14px;
}
.group-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 1px;
  border-radius: 8px;
  transition: background-color 0.18s ease;
}
.group-row::after {
  position: absolute;
  right: 8px;
  bottom: -1px;
  left: 8px;
  height: 1px;
  background: var(--el-border-color);
  content: "";
  pointer-events: none;
}
.group-row.active {
  border: 0;
  background: var(--el-color-primary-light-9);
  box-shadow: none;
}
.group-row.active::after {
  display: none;
}
.group-name {
  flex: 1;
  min-width: 0;
  padding: 9px;
  border: 0;
  background: transparent;
  color: var(--el-text-color-regular);
  text-align: left;
  font: inherit;
  font-size: 13px;
  overflow-wrap: anywhere;
  cursor: pointer;
}
.group-name small {
  display: inline-block;
  margin-left: 5px;
  color: var(--el-text-color-regular);
}
.group-name:disabled {
  cursor: default;
  opacity: 0.65;
}
.group-name:focus-visible {
  outline: 2px solid var(--el-color-primary);
}
.panel-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color);
  color: var(--el-text-color-regular);
}
.panel-note .el-icon {
  flex-shrink: 0;
  margin-top: 3px;
  color: var(--el-color-info);
  font-size: 13px;
}
.panel-note p {
  margin: 0;
  font-size: 12px;
  line-height: 1.7;
}
</style>
