<template>
  <el-dialog v-model="show" title="知识库详情" append-to-body align-center width="min(620px, calc(100vw - 32px))" destroy-on-close>
    <div class="kb-detail" v-loading="loading">
      <el-alert v-if="loadError" title="无法加载知识库详情" type="error" :closable="false" show-icon>
        <el-button size="small" text @click="loadDetail(props.kbId)">重新加载</el-button>
      </el-alert>
      <template v-else-if="data">
        <!-- 品牌概览 -->
        <div class="kb-header">
          <div class="kb-header-avatar">{{ (data.name || "?")[0] }}</div>
          <div class="kb-header-info">
            <div class="kb-header-name">{{ data.name || "-" }}</div>
            <div class="kb-header-sub">
              <span v-if="data.brand_name">{{ data.brand_name }}</span>
              <span v-if="data.company_name" class="kb-header-divider">·</span>
              <span v-if="data.company_name">{{ data.company_name }}</span>
            </div>
          </div>
        </div>
        <!-- 标签行 -->
        <div class="kb-quick-info">
          <div v-if="data.brand_keywords" class="kb-quick-item">
            <el-icon size="13"><PriceTag /></el-icon>
            <span>{{ data.brand_keywords }}</span>
          </div>
          <div v-if="data.creation_directions" class="kb-quick-item">
            <el-icon size="13"><Compass /></el-icon>
            <span>{{ data.creation_directions }}</span>
          </div>
          <div v-if="data.copywriting_types" class="kb-quick-item">
            <el-icon size="13"><Document /></el-icon>
            <span>{{ data.copywriting_types }}</span>
          </div>
        </div>
        <!-- 内容手风琴 -->
        <el-collapse v-if="modules.length" v-model="activeNames" class="kb-collapse">
          <el-collapse-item v-for="module in modules" :key="module.id" :name="module.id">
            <template #title>
              <div class="kb-collapse-title">
                <span>{{ module.title || knowledgeModuleTypeLabel(module.type) }}</span>
                <el-tag size="small" type="info">{{ knowledgeModuleTypeLabel(module.type) }}</el-tag>
              </div>
            </template>
            <div v-if="module.content.trim()" class="kb-collapse-body">{{ module.content }}</div>
            <div v-if="module.images.length" class="kb-gallery">
              <template v-for="(image, index) in module.images" :key="image.key">
                <el-image v-if="image.url" :src="image.url" :alt="image.name || `模块图片 ${index + 1}`"
                  :preview-src-list="[image.url]" preview-teleported fit="cover" lazy>
                  <template #error><span class="kb-image-fallback">{{ image.name.trim() || "图片无法加载" }}</span></template>
                </el-image>
                <span v-else class="kb-image-fallback">{{ image.name.trim() || "暂无预览" }}</span>
              </template>
            </div>
            <div v-if="!module.content.trim() && !module.images.length" class="kb-empty-module">此模块暂无内容</div>
          </el-collapse-item>
        </el-collapse>
        <el-empty v-else description="暂无资料模块" :image-size="54" />
      </template>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { getKnowledgeBaseDetail, knowledgeModuleTypeLabel, type KnowledgeModuleDetail } from "@/api/biz/knowledgeBase";

const props = defineProps<{ modelValue: boolean; kbId: number | string }>();
const emit = defineEmits<{ (e: "update:modelValue", val: boolean): void }>();

const show = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit("update:modelValue", val),
});

const data = ref<any>(null);
const loading = ref(false);
const loadError = ref(false);
const activeNames = ref<string[]>([]);
let detailRequest = 0;
const modules = computed<KnowledgeModuleDetail[]>(() => Array.isArray(data.value?.modules) ? data.value.modules : []);
async function loadDetail(id: string | number) {
  const request = ++detailRequest;
  data.value = null;
  activeNames.value = [];
  loadError.value = !id;
  loading.value = !!id;
  if (!id) return;
  try {
    const { data: res } = await getKnowledgeBaseDetail(id);
    if (request !== detailRequest) return;
    if (!res?.result) throw new Error();
    data.value = res.result;
    const first = modules.value[0]?.id;
    if (first) activeNames.value = [first];
  } catch {
    if (request === detailRequest) loadError.value = true;
  } finally {
    if (request === detailRequest) loading.value = false;
  }
}

watch([() => props.modelValue, () => props.kbId], ([open, id]) => {
  if (open) loadDetail(id);
  else { detailRequest++; loading.value = false; }
}, { immediate: true });
</script>

<style lang="scss" scoped>
.kb-detail {
  min-height: 90px;
  max-height: 68vh;
  overflow-y: auto;
}

.kb-gallery {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 8px;
}

.kb-gallery .el-image, .kb-image-fallback {
  width: 76px;
  height: 64px;
  border-radius: 5px;
  background: var(--el-fill-color-light);
}

.kb-image-fallback {
  display: grid;
  place-items: center;
  color: var(--el-text-color-secondary);
  font-size: 11px;
}

.kb-empty-module { color: var(--el-text-color-secondary); }

/* 品牌概览 */
.kb-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 14px;
  margin-bottom: 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);

  .kb-header-avatar {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    flex-shrink: 0;
    border-radius: 10px;
    background: linear-gradient(135deg, #334155, #1e293b);
    font-size: 18px;
    font-weight: 600;
    color: #fff;
  }

  .kb-header-info {
    flex: 1;
    min-width: 0;

    .kb-header-name {
      font-size: 16px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    .kb-header-sub {
      display: flex;
      align-items: center;
      gap: 4px;
      margin-top: 2px;
      font-size: 13px;
      color: var(--el-text-color-secondary);

      .kb-header-divider {
        color: var(--el-text-color-placeholder);
      }
    }
  }
}

/* 快速信息行 */
.kb-quick-info {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;

  .kb-quick-item {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 10px;
    border-radius: 8px;
    background-color: var(--el-fill-color-light);
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

/* 手风琴内容 */
.kb-collapse {
  border: none;

  :deep(.el-collapse-item__header) {
    height: 42px;
    border-radius: 8px;
    padding: 0 14px;
    margin-bottom: 4px;
    background-color: var(--el-fill-color-light);
    border: none;
    font-weight: 500;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--el-fill-color);
    }

    &.is-active {
      background-color: var(--el-color-primary-light-9);
    }
  }

  :deep(.el-collapse-item__wrap) {
    border: none;
  }

  :deep(.el-collapse-item__content) {
    padding: 10px 14px 14px;
  }
}

.kb-collapse-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.kb-collapse-body {
  font-size: 13px;
  line-height: 1.8;
  color: var(--el-text-color-regular);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
