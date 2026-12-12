<template>
  <main class="kb-page">
    <header class="kb-heading">
      <div class="kb-heading-main">
        <el-button class="kb-back" text circle icon="ArrowLeft" aria-label="返回知识库" title="返回知识库" :disabled="submitLoading" @click="goBack" />
        <span class="kb-mark" aria-hidden="true"><el-icon><Collection /></el-icon></span>
        <div>
          <h1>{{ editingId ? "编辑知识库" : "新增知识库" }}</h1>
          <span v-if="editingId && form.name" class="kb-heading-name">{{ form.name }}</span>
        </div>
      </div>
      <div v-if="detailError || (editingId === undefined && !detailLoading)" class="kb-heading-actions">
        <el-button v-if="editingId === undefined && !detailError && !detailLoading" text type="primary" icon="CopyDocument"
          title="从剪贴板导入文本，图片需重新选择" :disabled="submitLoading" @click="handlePaste">粘贴</el-button>
        <el-button v-if="detailError" @click="loadEditor">重新加载</el-button>
      </div>
      <el-form v-if="!detailLoading && !detailError" ref="formRef" class="kb-basics" :model="form" :rules="rules"
        label-position="top" :disabled="submitLoading" @submit.prevent>
        <div class="kb-fields">
          <el-form-item data-kind="company" label="知识库名称" prop="name">
            <el-input v-model="form.name" placeholder="请输入知识库名称" maxlength="64" show-word-limit />
          </el-form-item>
          <el-form-item data-kind="product" label="公司名称" prop="company_name">
            <el-input v-model="form.company_name" placeholder="请输入公司名称" maxlength="100" show-word-limit />
          </el-form-item>
          <el-form-item data-kind="brand" label="品牌简称" prop="brand_name">
            <el-input v-model="form.brand_name" placeholder="请输入品牌简称" maxlength="100" show-word-limit />
          </el-form-item>
          <el-form-item data-kind="case" label="品牌命中词" prop="brand_keywords">
            <div class="kb-brand-line flex min-w-0 gap-1 w-full items-center">
              <el-input v-model="brandKeywordsText" class="flex-1 min-w-0" placeholder="多个命中词用逗号分隔" @input="syncBrandKeywords" />
              <el-button text type="primary" size="small" :icon="ArrowDown" :disabled="submitLoading" @click="openBrandPicker">选品牌</el-button>
              <el-button text type="primary" size="small" :disabled="submitLoading" @click="openWritingPreferences">创作偏好</el-button>
            </div>
          </el-form-item>
        </div>
      </el-form>
    </header>
    <div v-loading="detailLoading" class="kb-editor">
      <el-alert v-if="detailError" :title="detailError" type="error" :closable="false" />
      <template v-else-if="!detailLoading">
        <el-form class="kb-form" label-position="top" :disabled="submitLoading">
          <section class="kb-workspace">
            <aside class="kb-outline" aria-label="知识库资料模块">
              <div class="kb-outline-heading">
                <h2>资料模块</h2>
                <el-dropdown trigger="click" :disabled="submitLoading || sections.length >= MAX_MODULES" @command="addSection">
                  <el-button type="primary" text icon="Plus" aria-label="新增资料模块">新增</el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item v-for="category in categories" :key="category.kind" :command="category.kind"
                        :disabled="!category.multiple && sections.some((section) => section.kind === category.kind)">
                        <el-icon><component :is="category.icon" /></el-icon>{{ category.label }}
                      </el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
              <div class="kb-outline-list">
                <div v-for="section in sections" :key="section.id" class="kb-section-row" :data-kind="section.kind"
                  :class="{ 'is-active': activeSectionId === section.id }">
                  <button type="button" class="kb-section-button" :disabled="submitLoading"
                    :aria-pressed="activeSectionId === section.id" @click="selectSection(section)"
                    @mouseenter="measureSectionTitle($event, section.id)" @focus="measureSectionTitle($event, section.id)">
                    <span class="kb-mark" aria-hidden="true"><el-icon><component :is="categories.find((category) => category.kind === section.kind)?.icon" /></el-icon></span>
                    <span class="kb-section-name" :class="{ 'is-overflowing': overflowingSectionId === section.id }" :title="section.title || undefined">
                      <span class="kb-section-text">{{ section.title || "未命名模块" }}</span>
                    </span>
                  </button>
                  <el-button v-if="categories.some((category) => category.kind === section.kind && category.multiple)"
                    class="kb-copy-module" text circle icon="CopyDocument" :aria-label="`复制${section.title || '资料模块'}`"
                    :title="canCopySection(section) ? '复制模块' : '复制后会超过模块或图片数量上限'"
                    :disabled="submitLoading || !canCopySection(section)" @click="copySection(section)" />
                  <span class="kb-count" :aria-label="`${cardsFor(section.id).length} 个子模块`">{{ cardsFor(section.id).length }}</span>
                </div>
              </div>
            </aside>

            <div v-if="activeSection" class="kb-section-panel" :data-kind="activeSection.kind">
              <div class="kb-toolbar kb-panel-heading">
                <h2><span class="kb-mark" aria-hidden="true"><el-icon><component :is="activeCategory?.icon" /></el-icon></span>{{ activeSection.title }}</h2>
                <el-button link type="danger" @click="removeSection(activeSection)">删除资料模块</el-button>
              </div>
              <el-form-item class="kb-section-title-field" label="资料模块名称" label-position="left" label-width="auto" required>
                <el-input v-model="activeSection.title" placeholder="输入模块名称" maxlength="64" />
              </el-form-item>
              <div class="kb-toolbar kb-tab-heading">
                <div class="kb-tab-label">
                  <h3>图文子模块</h3>
                  <div class="kb-presets" aria-label="添加子模块">
                    <el-button v-for="(title, index) in presets[activeSection.kind]" :key="title"
                      class="kb-preset-action" :data-kind="presetKinds[index % presetKinds.length]" text size="small" icon="Plus"
                      :disabled="childModuleLimitReached || hasCardTitle(activeCards, title)" @click="addModule(title)">{{ title }}</el-button>
                    <el-button class="kb-add-card" text type="primary" size="small" icon="Plus"
                      :disabled="childModuleLimitReached" @click="addModule()">自定义</el-button>
                  </div>
                  <span v-if="childModuleLimitReached" class="kb-module-limit" role="status">
                    整个知识库已达 {{ MAX_MODULES }} 个子模块上限，请先移除无需保留的子模块或空白草稿。
                  </span>
                </div>
              </div>
              <el-tabs v-if="activeCards.length" v-model="activeModuleId">
                <el-tab-pane v-for="(module, index) in activeCards" :key="module.id" :name="module.id" :label="moduleLabel(module)" lazy>
                  <div class="kb-toolbar kb-card-heading">
                    <el-form-item class="kb-section-title-field" label="子模块标题" label-position="left" label-width="auto" required>
                      <el-input v-model="module.title" placeholder="输入子模块标题" maxlength="64" />
                    </el-form-item>
                    <div class="kb-card-actions">
                      <el-button size="small" text icon="ArrowLeft" :disabled="index === 0" @click="moveModule(index, -1)">前移</el-button>
                      <el-button size="small" text icon="ArrowRight" :disabled="index === activeCards.length - 1" @click="moveModule(index, 1)">后移</el-button>
                      <el-button size="small" link type="danger" @click="removeModule(module)">删除子模块</el-button>
                    </div>
                  </div>
                  <el-form-item label="文字内容">
                    <el-input v-model="module.content" type="textarea" :autosize="{ minRows: 7, maxRows: 18 }" placeholder="在这里填写资料正文" />
                  </el-form-item>
                  <div class="kb-toolbar">
                    <div class="kb-image-heading">
                      <h3>图片内容</h3>
                      <span v-if="module.images.length" class="kb-image-notice" role="status">
                        <el-icon aria-hidden="true"><WarningFilled /></el-icon>
                        保存后，任何持有图片链接的人都可访问模块图片。
                      </span>
                      <span v-else class="kb-image-empty-hint">未选择图片</span>
                      <span v-if="remainingImageSlots === 0" class="kb-image-notice">整库已达 {{ MAX_IMAGES }} 张图片上限</span>
                    </div>
                    <el-button text type="primary" icon="Picture" :disabled="remainingImageSlots === 0" @click="openImagePicker(module)">上传或选择图片</el-button>
                  </div>
                  <div v-if="module.images.length" class="kb-gallery">
                    <div v-for="(image, imageIndex) in module.images" :key="image.key" class="kb-image-card">
                      <el-image v-if="image.url" :src="image.url" :alt="image.name"
                        :preview-src-list="[image.url]" preview-teleported fit="cover">
                        <template #error><span class="kb-image-fallback">{{ image.name.trim() || "图片无法加载" }}</span></template>
                      </el-image>
                      <span v-else class="kb-image-fallback">{{ image.name.trim() || "暂无预览" }}</span>
                      <el-input v-model="image.name" class="kb-image-name" aria-label="图片名称(选填)" placeholder="图片名称(选填)" maxlength="128" size="small" />
                      <el-button link type="danger" size="small" @click="removeImage(module, imageIndex)">移除图片</el-button>
                    </div>
                  </div>
                </el-tab-pane>
              </el-tabs>
            </div>
            <div v-else class="kb-section-panel kb-workspace-empty">
              <p>从左侧新增资料模块，再为它添加图文子模块。</p>
            </div>
          </section>
        </el-form>
        <footer class="kb-agreement">
          <div class="kb-agreement-copy">
            <el-checkbox v-model="agreed" :disabled="submitLoading">我已阅读并同意</el-checkbox>
            <el-button type="primary" link @click="agreementShow = true">《AI 品牌内容生成工具使用协议》</el-button>
            <div class="kb-agreement-tip"><el-icon><WarningFilled /></el-icon>请确保企业信息、案例与服务数据真实准确。AI 将基于此生成营销文案，如因内容不实或违反《广告法》引发纠纷，责任由使用者自行承担。</div>
          </div>
          <div class="kb-save-actions">
            <span id="kb-save-reason" class="kb-save-reason" role="status">
              <template v-if="saveBlockedReason">
                <el-icon aria-hidden="true"><WarningFilled /></el-icon>
                <span>{{ saveBlockedReason }}</span>
              </template>
            </span>
            <el-button type="primary" :loading="submitLoading" :disabled="Boolean(saveBlockedReason)"
              :aria-describedby="saveBlockedReason ? 'kb-save-reason' : undefined" @click="submitForm">保存知识库</el-button>
          </div>
        </footer>
      </template>
    </div>
    <el-dialog v-model="brandPickerShow" title="选择品牌" width="min(620px, calc(100vw - 32px))" append-to-body
      @opened="brandSearchInput?.focus()">
      <el-input ref="brandSearchInput" v-model="brandSearch" class="kb-brand-search" clearable
        aria-label="搜索品牌或主关键词" placeholder="搜索品牌或主关键词" />
      <el-table v-loading="brandOptionsLoading" :data="filteredBrandOptions" row-key="name" :max-height="400">
        <el-table-column prop="name" label="品牌" min-width="130" show-overflow-tooltip />
        <el-table-column prop="keywordText" label="关联主关键词" min-width="180" show-overflow-tooltip />
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ row }">
            <el-button type="primary" link :aria-label="`选择品牌 ${row.name}`" @click="onPickKeyword(row.name)">选择</el-button>
          </template>
        </el-table-column>
        <template #empty>
          <span v-if="brandOptionsLoading" role="status">正在加载品牌…</span>
          <div v-else-if="brandOptionsFailed" role="alert">品牌加载失败 <el-button type="primary" link @click="loadBrandOptions">重试</el-button></div>
          <span v-else-if="brandSearch.trim()">未找到匹配的品牌</span>
          <span v-else>暂无可选品牌，可关闭弹窗后手动填写</span>
        </template>
      </el-table>
      <template #footer>
        <el-button @click="brandPickerShow = false">关闭</el-button>
      </template>
    </el-dialog>
    <el-dialog v-model="writingPreferencesShow" title="创作偏好" width="min(560px, calc(100vw - 32px))" append-to-body>
      <p class="kb-writing-dialog-hint">设为此知识库的默认写法，两项均可留空。</p>
      <el-form :model="writingPreferencesDraft" label-position="top" @submit.prevent>
        <KnowledgeWritingPreferences v-model:directions="writingPreferencesDraft.creation_directions"
          v-model:copywriting-types="writingPreferencesDraft.copywriting_types" :disabled="submitLoading" />
      </el-form>
      <template #footer>
        <el-button @click="writingPreferencesShow = false">取消</el-button>
        <el-button type="primary" :disabled="submitLoading" @click="applyWritingPreferences">确定</el-button>
      </template>
    </el-dialog>
    <CloudMediaPicker v-model="pickerShow" media-type="image" multiple :max="remainingImageSlots"
      :excluded-keys="pickerModule?.images.map((image) => image.key)" confirm-text="添加到子模块" default-upload-acl="private"
      private-selection-message="私有图片在保存知识库后将设为公开可读。是否继续选择？" @confirm="addPickedImages" />
    <AgreementDialog v-model="agreementShow" @agree="agreed = true" />
  </main>
</template>

<script setup lang="ts" name="knowledgeBaseEditor">
import { ArrowDown, Box, Collection, FolderOpened, OfficeBuilding, Star, Files } from "@element-plus/icons-vue";
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import {
  getKnowledgeBaseDetail, createKnowledgeBase, updateKnowledgeBase,
  knowledgeModuleTypeLabel, knowledgeModuleTypes, parseWritingOptions, type KnowledgeModuleDetail, type KnowledgeSection,
} from "@/api/biz/knowledgeBase";
import { queryKeywordOptions } from "@/api/biz/keyword";
import { showToastOk, showToastFail } from "@/components/f-toast";
import CloudMediaPicker, { type SelectedMedia } from "@/components/CloudMediaPicker/index.vue";
import KnowledgeWritingPreferences from "@/components/KnowledgeWritingPreferences/index.vue";
import AgreementDialog from "./components/AgreementDialog.vue";

const router = useRouter();
const route = useRoute();
const MAX_MODULES = 150;
const MAX_IMAGES = 30;
const categories = [
  { kind: "company", icon: OfficeBuilding, label: "企业介绍", multiple: false },
  { kind: "brand", icon: Star, label: "品牌介绍", multiple: false },
  { kind: "product", icon: Box, label: "产品", multiple: true },
  { kind: "case", icon: FolderOpened, label: "项目案例", multiple: true },
  { kind: "custom", icon: Files, label: "自定义模块", multiple: true },
] as const;
const presetKinds = ["brand", "product", "case"] as const;
const introductionPresets = ["简介", "资质", "荣誉", "愿景", "FAQ"];
const presets = {
  company: introductionPresets,
  brand: introductionPresets,
  product: ["品名", "产品特点", "产品服务", "规格", "功效", "成份", "资质", "FAQ"],
  case: ["名称", "内容", "标准", "资质", "FAQ"],
  custom: ["简介", "说明", "FAQ"],
};
const starterSections: KnowledgeSection[] = [
  { id: "company", kind: "company", title: "企业介绍" },
  { id: "brand", kind: "brand", title: "品牌介绍" },
  { id: "starter-product-1", kind: "product", title: "产品1" },
  { id: "starter-case-1", kind: "case", title: "项目案例1" },
];
const createStarterSections = () => starterSections.map((section) => ({ ...section }));
const sections = ref<KnowledgeSection[]>([]);
const activeSectionId = ref("");
const overflowingSectionId = ref("");
const editingId = computed(() => typeof route.query.id === "string" ? route.query.id : undefined);
const detailLoading = ref(false);
const detailError = ref("");
let editorRequest = 0;
const agreed = ref(false);
const agreementShow = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const brandPickerShow = ref(false);
const brandSearch = ref("");
const brandSearchInput = ref<{ focus: () => void }>();
const brandOptions = ref<{ name: string; keywordText: string }[]>([]);
const brandOptionsLoading = ref(false);
const brandOptionsFailed = ref(false);
const filteredBrandOptions = computed(() => {
  const search = brandSearch.value.trim().toLowerCase();
  if (!search) return brandOptions.value;
  return brandOptions.value.filter(({ name, keywordText }) =>
    name.toLowerCase().includes(search) || keywordText.toLowerCase().includes(search),
  );
});
const brandKeywordsText = ref("");
const activeModuleId = ref("");
const pickerShow = ref(false);
const pickerModuleId = ref("");
const pickerModule = computed(() => form.modules.find((module) => module.id === pickerModuleId.value));
const emptyForm = () => ({
  name: "", company_name: "", brand_name: "", brand_keywords: [] as string[],
  creation_directions: [] as string[], copywriting_types: [] as string[], modules: [] as KnowledgeModuleDetail[],
});
const form = reactive(emptyForm());
const writingPreferencesShow = ref(false);
const writingPreferencesDraft = reactive({ creation_directions: [] as string[], copywriting_types: [] as string[] });

const openWritingPreferences = () => {
  writingPreferencesDraft.creation_directions = [...form.creation_directions];
  writingPreferencesDraft.copywriting_types = [...form.copywriting_types];
  writingPreferencesShow.value = true;
};
const applyWritingPreferences = () => {
  form.creation_directions = [...writingPreferencesDraft.creation_directions];
  form.copywriting_types = [...writingPreferencesDraft.copywriting_types];
  writingPreferencesShow.value = false;
};

const rules: FormRules = {
  name: [{ required: true, whitespace: true, max: 64, message: "请输入知识库名称（最多 64 字）", trigger: "blur" }],
  brand_keywords: [
    { type: "array", max: 8, message: "最多填写 8 个品牌命中词", trigger: "change" },
    { validator: (_rule, value: string[], callback) => callback(value.some((word) => Array.from(word).length > 30) ? new Error("每个命中词最多 30 字") : undefined), trigger: "change" },
  ],
};

const activeSection = computed(() => sections.value.find((section) => section.id === activeSectionId.value));
const activeCategory = computed(() => categories.find((category) => category.kind === activeSection.value?.kind));
const cardsFor = (id: string) => form.modules.filter((card) => card.section?.id === id);
const activeCards = computed(() => cardsFor(activeSectionId.value));
const childModuleLimitReached = computed(() => form.modules.length >= MAX_MODULES);
const countImages = (cards: KnowledgeModuleDetail[]) => cards.reduce((total, card) => total + card.images.length, 0);
const remainingImageSlots = computed(() => Math.max(0, MAX_IMAGES - countImages(form.modules)));

const cardTitleKey = (title: string) => title.trim().toLowerCase();
const hasCardTitle = (cards: KnowledgeModuleDetail[], title: string) => {
  const key = cardTitleKey(title);
  return Boolean(key) && cards.some((card) => cardTitleKey(card.title) === key);
};

const splitList = (value?: string) => (value || "").split(/[,，]/).map((part) => part.trim()).filter(Boolean);
const syncBrandKeywords = () => { form.brand_keywords = splitList(brandKeywordsText.value); };
const onPickKeyword = (label: string) => {
  brandKeywordsText.value = label;
  syncBrandKeywords();
  brandPickerShow.value = false;
};
const moduleLabel = (module: KnowledgeModuleDetail) => module.title.trim() || knowledgeModuleTypeLabel(module.type);
let moduleSequence = 0;
const createModuleId = () => globalThis.crypto?.randomUUID?.() ?? `m-${Date.now().toString(36)}-${(++moduleSequence).toString(36)}-${Math.random().toString(36).slice(2)}`;

const measureSectionTitle = (event: Event, sectionId: string) => {
  const viewport = (event.currentTarget as HTMLElement).querySelector<HTMLElement>(".kb-section-name");
  const text = viewport?.querySelector<HTMLElement>(".kb-section-text");
  overflowingSectionId.value = viewport && text && text.scrollWidth > viewport.clientWidth ? sectionId : "";
};

const selectSection = (section?: KnowledgeSection) => {
  activeSectionId.value = section?.id || "";
  activeModuleId.value = cardsFor(activeSectionId.value)[0]?.id || "";
};
const nextSectionTitle = (prefix: string) => {
  const base = Array.from(prefix).slice(0, 54).join("");
  let next = 1;
  for (const section of sections.value) {
    if (!section.title.startsWith(base)) continue;
    const suffix = section.title.slice(base.length);
    if (!/^\d{1,9}$/.test(suffix)) continue;
    next = Math.max(next, Number(suffix) + 1);
  }
  return base + next;
};

const addSection = (kind: KnowledgeSection["kind"]) => {
  const category = categories.find((item) => item.kind === kind);
  if (!category || sections.value.length >= MAX_MODULES || submitLoading.value) return;
  if (!category.multiple && sections.value.some((section) => section.kind === kind)) return;
  const title = category.multiple ? nextSectionTitle(category.label) : category.label;
  const section = { id: category.multiple ? createModuleId() : kind, kind, title };
  sections.value.push(section);
  selectSection(section);
};
const canCopySection = (section: KnowledgeSection) => {
  const cards = cardsFor(section.id);
  return sections.value.length < MAX_MODULES &&
    form.modules.length + cards.length <= MAX_MODULES &&
    countImages(form.modules) + countImages(cards) <= MAX_IMAGES;
};

const copySection = (source: KnowledgeSection) => {
  if (submitLoading.value || !canCopySection(source) ||
      !categories.some((category) => category.kind === source.kind && category.multiple)) return;
  const prefix = source.title.trim().replace(/\d+$/, "").trimEnd() || "资料模块";
  const title = nextSectionTitle(prefix);
  const section = { ...source, id: createModuleId(), title };
  const copiedCards = cardsFor(source.id).map((card) => ({
    ...card,
    id: createModuleId(),
    images: card.images.map((image) => ({ ...image })),
    section,
  }));
  sections.value.splice(sections.value.indexOf(source) + 1, 0, section);
  form.modules.push(...copiedCards);
  selectSection(section);
};

const addModule = (preset?: string) => {
  const section = activeSection.value;
  if (!section || childModuleLimitReached.value || (preset && hasCardTitle(activeCards.value, preset))) return;
  const title = preset ?? "";
  const id = createModuleId();
  const type = section.kind === "company" ? "custom" : section.kind;
  form.modules.push({ id, type, title, content: "", images: [], section });
  activeModuleId.value = id;
};
const moveModule = (index: number, direction: number) => {
  const current = activeCards.value[index];
  const target = activeCards.value[index + direction];
  if (!current || !target) return;
  const from = form.modules.indexOf(current);
  const to = form.modules.indexOf(target);
  [form.modules[from], form.modules[to]] = [form.modules[to], form.modules[from]];
};
const removeSection = async (section: KnowledgeSection) => {
  const request = editorRequest;
  try {
    await ElMessageBox.confirm(`删除「${section.title}」及其所有子模块？`, "删除资料模块", { type: "warning" });
  } catch { return; }
  if (request !== editorRequest || submitLoading.value) return;
  form.modules = form.modules.filter((card) => card.section?.id !== section.id);
  sections.value = sections.value.filter((item) => item.id !== section.id);
  selectSection(sections.value[0]);
};
const removeModule = async (module: KnowledgeModuleDetail) => {
  const request = editorRequest;
  if (module.content.trim() || module.images.length) {
    try {
      await ElMessageBox.confirm(`确认移除子模块「${moduleLabel(module)}」？`, "移除子模块", { type: "warning" });
    } catch { return; }
  }
  if (request !== editorRequest || submitLoading.value) return;
  const index = form.modules.findIndex((item) => item.id === module.id);
  if (index === -1) return;
  const tabIndex = activeCards.value.indexOf(module);
  form.modules.splice(index, 1);
  if (activeModuleId.value === module.id) activeModuleId.value = (activeCards.value[tabIndex] || activeCards.value[tabIndex - 1])?.id || "";
};
const openImagePicker = (module: KnowledgeModuleDetail) => {
  if (remainingImageSlots.value === 0) return;
  pickerModuleId.value = module.id;
  pickerShow.value = true;
};
const addPickedImages = (files: SelectedMedia[]) => {
  const module = pickerModule.value;
  if (!module) return;
  for (const file of files) {
    if (remainingImageSlots.value === 0) break;
    const key = file.key;
    if (!key || module.images.some((image) => image.key === key)) continue;
    module.images.push({ key, name: "", url: file.url });
  }
};
const removeImage = (module: KnowledgeModuleDetail, index: number) => {
  module.images.splice(index, 1);
};

const restoreModules = (modules: KnowledgeModuleDetail[]) => {
  const groups: KnowledgeSection[] = [];
  form.modules = modules.map((module) => {
    const existing = module.section;
    const kind = existing?.kind || (module.type === "product" || module.type === "case" || module.type === "brand" ? module.type : "company");
    let id = existing?.id || kind;
    if (!existing && (kind === "product" || kind === "case")) {
      id = module.id === "company" || module.id === "brand" ? createModuleId() : module.id;
    }
    let section = groups.find((item) => item.id === id);
    if (!section) {
      section = { id, kind, title: existing?.title || (kind === "company" || kind === "brand" ? categories.find((category) => category.kind === kind)!.label : module.title) };
      groups.push(section);
    }
    return { ...module, section };
  });
  sections.value = groups.length ? groups : createStarterSections();
  selectSection(sections.value[0]);
};

const goBack = () => router.push("/biz/material/knowledgeBase");
const loadEditor = async () => {
  const request = ++editorRequest;
  Object.assign(form, emptyForm());
  sections.value = editingId.value === undefined ? createStarterSections() : [];
  selectSection(sections.value[0]);
  agreed.value = false;
  pickerShow.value = false;
  pickerModuleId.value = "";
  agreementShow.value = false;
  brandPickerShow.value = false;
  writingPreferencesShow.value = false;
  brandKeywordsText.value = "";
  detailError.value = "";
  const id = editingId.value;
  detailLoading.value = id !== undefined;
  if (id === undefined) return;
  try {
    const { data } = await getKnowledgeBaseDetail(id);
    if (request !== editorRequest) return;
    const detail = data?.result;
    if (!Array.isArray(detail?.modules)) throw new Error();
    form.name = detail.name || "";
    form.company_name = detail.company_name || "";
    form.brand_name = detail.brand_name || "";
    form.brand_keywords = splitList(detail.brand_keywords);
    form.creation_directions = parseWritingOptions(detail.creation_directions);
    form.copywriting_types = parseWritingOptions(detail.copywriting_types);
    brandKeywordsText.value = form.brand_keywords.join(", ");
    restoreModules(detail.modules);
  } catch {
    if (request === editorRequest) detailError.value = "无法加载知识库详情，请重试。";
  } finally {
    if (request === editorRequest) detailLoading.value = false;
  }
};

const handlePaste = async () => {
  const request = editorRequest;
  try {
    const data = JSON.parse(await navigator.clipboard.readText());
    if (request !== editorRequest || editingId.value !== undefined || submitLoading.value) return;
    if (!data || ![data.name, data.company_name, data.brand_name].every((value) => typeof value === "string") ||
        !Array.isArray(data.brand_keywords) || !data.brand_keywords.every((value: unknown) => typeof value === "string") ||
        !Array.isArray(data.modules) || data.modules.length > MAX_MODULES || !data.modules.every((module: any) =>
          module && typeof module.type === "string" && Object.prototype.hasOwnProperty.call(knowledgeModuleTypes, module.type) &&
          typeof module.title === "string" && typeof module.content === "string" && (!module.section ||
            typeof module.section.id === "string" && typeof module.section.title === "string" &&
            categories.some((category) => category.kind === module.section.kind)))) throw new Error();
    Object.assign(form, {
      name: data.name, company_name: data.company_name, brand_name: data.brand_name, brand_keywords: data.brand_keywords,
      creation_directions: parseWritingOptions(data.creation_directions),
      copywriting_types: parseWritingOptions(data.copywriting_types),

    });
    brandKeywordsText.value = form.brand_keywords.join(", ");
    restoreModules(data.modules.map(({ type, title, content, section }: KnowledgeModuleDetail) => ({ id: createModuleId(), type, title, content, section, images: [] })));
    formRef.value?.clearValidate();
    showToastOk("粘贴成功，请检查并完善后保存");
  } catch {
    if (request === editorRequest) showToastFail("无法读取有效的模块化知识库文本，请重新复制");
  }
};

const cardsToSave = computed(() => form.modules.filter((card) => card.title.trim() || card.content.trim() || card.images.length));
const savedCardsFor = (sectionId: string) => cardsToSave.value.filter((card) => card.section?.id === sectionId);
const sectionsToSave = computed(() => sections.value.filter((section) => savedCardsFor(section.id).length));
const saveBlockedReason = computed(() => {
  const name = form.name.trim();
  if (!name) return "请填写知识库名称";
  if (Array.from(name).length > 64) return "知识库名称最多 64 字";
  if (Array.from(form.company_name.trim()).length > 100) return "公司名称最多 100 字";
  if (Array.from(form.brand_name.trim()).length > 100) return "品牌简称最多 100 字";

  const keywords = splitList(brandKeywordsText.value);
  if (keywords.length > 8) return "最多填写 8 个品牌命中词";
  if (keywords.some((word) => Array.from(word).length > 30)) return "每个品牌命中词最多 30 字";

  if (cardsToSave.value.length > MAX_MODULES) return `每个知识库最多 ${MAX_MODULES} 个子模块`;
  if (countImages(cardsToSave.value) > MAX_IMAGES) return `每个知识库最多 ${MAX_IMAGES} 张图片，请移除超出的图片`;

  for (const section of sectionsToSave.value) {
    const sectionName = section.title.trim();
    if (!sectionName) return "请填写资料模块名称";
    if (Array.from(sectionName).length > 64) return "资料模块名称最多 64 字";

    const cards = savedCardsFor(section.id);
    if (cards.some((card) => !card.title.trim())) return `请填写「${sectionName}」中未命名的子模块标题`;
    if (cards.some((card) => Array.from(card.title.trim()).length > 64)) return `「${sectionName}」的子模块标题最多 64 字`;
    const duplicate = cards.find((card, index) => hasCardTitle(cards.slice(0, index), card.title));
    if (duplicate) return `「${sectionName}」中的子模块「${duplicate.title.trim()}」重名`;
  }

  return agreed.value ? "" : "请勾选同意使用协议";
});

const submitForm = async () => {
  if (!formRef.value || submitLoading.value || saveBlockedReason.value || detailLoading.value || detailError.value) return;
  const request = editorRequest;
  syncBrandKeywords();
  try { await formRef.value.validate(); } catch { return; }
  if (request !== editorRequest || submitLoading.value || saveBlockedReason.value) return;
  const payload = {
    name: form.name.trim(),
    company_name: form.company_name.trim(),
    brand_name: form.brand_name.trim(),
    brand_keywords: form.brand_keywords,
    creation_directions: form.creation_directions,
    copywriting_types: form.copywriting_types,
    modules: sectionsToSave.value.flatMap((section) => savedCardsFor(section.id)).map(({ id, type, title, content, images, section }) => ({
      id, type, title: title.trim(), content, images: images.map(({ key, name }) => ({ key, name })),
      section: section && { ...section, title: section.title.trim() },
    })),
  };
  submitLoading.value = true;
  try {
    if (editingId.value === undefined) {
      await createKnowledgeBase(payload);
      showToastOk("新增成功");
    } else {
      await updateKnowledgeBase(editingId.value, payload);
      showToastOk("编辑成功");
    }
    if (request === editorRequest) await goBack();
  } catch (error: any) {
    showToastFail(error?.err_msg || "保存知识库失败");
  } finally {
    submitLoading.value = false;
  }
};

const loadBrandOptions = async () => {
  if (brandOptionsLoading.value) return;
  brandOptionsLoading.value = true;
  brandOptionsFailed.value = false;
  brandOptions.value = [];
  try {
    const { data } = await queryKeywordOptions();
    const brands = new Map<string, Set<string>>();
    for (const option of Array.isArray(data?.result) ? data.result : []) {
      const name = typeof option?.brand_name === "string" ? option.brand_name.trim() : "";
      if (!name) continue;
      const keywords = brands.get(name) ?? new Set<string>();
      const keyword = typeof option?.label === "string" ? option.label.trim() : "";
      if (keyword) keywords.add(keyword);
      brands.set(name, keywords);
    }
    brandOptions.value = Array.from(brands, ([name, keywords]) => ({ name, keywordText: [...keywords].join("、") || "—" }));
  } catch {
    brandOptionsFailed.value = true;
  } finally {
    brandOptionsLoading.value = false;
  }
};

const openBrandPicker = () => {
  brandSearch.value = "";
  brandPickerShow.value = true;
  void loadBrandOptions();
};

watch(() => route.query.id, loadEditor, { immediate: true });
</script>

<style lang="scss" scoped>
.kb-brand-search { margin-bottom: 12px; }
.kb-brand-line :deep(.el-button + .el-button) { margin-left: 0; }
.kb-writing-dialog-hint { margin: 0 0 14px; color: var(--el-text-color-secondary); }
.kb-page {
  --kb-radius: 10px;
  --kb-ink: var(--el-text-color-primary);
  --kb-muted: var(--el-text-color-secondary);
  --kb-surface: var(--el-bg-color);
  --kb-accent: #075cf0;
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  box-sizing: border-box;
  padding: 16px;
  color: var(--kb-ink);

  [data-kind="brand"] { --kb-accent: #9024de; }
  [data-kind="product"] { --kb-accent: #007f69; }
  [data-kind="case"] { --kb-accent: #bf4c00; }
  [data-kind="custom"] { --kb-accent: #bd246a; }

  h1, h2, h3 { margin: 0; line-height: 1.4; }
  h1 { font-size: 19px; font-weight: 700; }
  h2 { font-size: 16px; font-weight: 650; }
  h3 { font-size: 14px; font-weight: 650; }
  .kb-mark {
    display: inline-grid;
    flex: none;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: 8px;
    background: var(--kb-accent);
    color: #fff;
    font-size: 17px;
  }
  .kb-heading, .kb-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 12px;
  }
  .kb-heading {
    flex-shrink: 0;
    padding: 8px 16px;
    border-radius: var(--kb-radius);
    background: var(--kb-surface);
    margin-bottom: 12px;
    justify-content: flex-start;
    gap: 8px 16px;
    .kb-heading-actions { display: flex; align-items: center; gap: 8px; flex-shrink: 0; }
    .kb-heading-actions :deep(.el-button + .el-button) { margin-left: 0; }
    .kb-heading-main { display: flex; flex-shrink: 0; align-items: center; gap: 6px; }
    .kb-back { width: 24px; min-width: 24px; padding-inline: 0; }
    .kb-heading-name { display: block; color: var(--kb-muted); font-size: 12px; max-width: 110px; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .kb-basics {
      container-type: inline-size;
      flex: 1 1 690px;
      min-width: 0;
      max-width: 950px;
      .kb-fields {
        display: grid;
        grid-template-columns: minmax(0, min(22%, 210px)) minmax(0, min(22%, 210px)) minmax(0, min(19%, 170px)) minmax(0, 290px);
        gap: 8px 12px;

        :deep(.el-form-item) { margin-bottom: 0; min-width: 0; }
        :deep(.el-form-item.is-error) { margin-bottom: 16px; }
        :deep(.el-input) { font-size: 13px; }
        :deep(.el-input__count) { font-size: 11px; }
        :deep(.el-form-item__label) {
          margin-bottom: 4px;
          font-size: 13px;
          font-weight: 600;

          &::after {
            content: "";
            align-self: center;
            flex: none;
            width: 6px;
            height: 6px;
            margin-inline-start: 6px;
            border-radius: 2px;
            background: var(--kb-accent);
          }
        }
      }
    }
  }
  .kb-editor {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: auto;

    &, .kb-outline-list, .kb-section-panel {
      scrollbar-width: none;

      &::-webkit-scrollbar { display: none; }
    }

    .kb-form {
      display: grid;
      flex: 1;
      grid-template-rows: minmax(0, 1fr);
      gap: 12px;
      min-height: 0;
    }
    .kb-outline, .kb-section-panel, .kb-agreement {
      min-width: 0;
      padding: 12px 16px;
      background: var(--kb-surface);
      border-radius: var(--kb-radius);
    }
    .kb-workspace {
      display: grid;
      grid-template-columns: minmax(200px, 236px) minmax(0, 1fr);
      min-height: 0;
      gap: 12px;

      .kb-outline, .kb-section-panel { min-height: 0; }
      .kb-section-panel { overflow: auto; }

      .kb-outline {
        display: flex;
        flex-direction: column;
        gap: 6px;

        .kb-outline-heading {
          flex-shrink: 0;
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 8px;
          margin-bottom: 4px;
        }
        .kb-outline-list {
          display: grid;
          align-content: start;
          gap: 6px;
          min-height: 0;
          overflow: auto;
        }
        .kb-section-row {
          display: flex;
          min-width: 0;
          align-items: center;
          border-radius: 8px;

          &:hover { background: var(--el-fill-color-light); }
          &.is-active {
            background: color-mix(in srgb, var(--kb-accent) 8%, var(--kb-surface));
            color: color-mix(in srgb, var(--kb-accent) 72%, var(--kb-ink));
          }
          .kb-count {
            flex: none;
            box-sizing: border-box;
            min-width: 26px;
            margin-inline-end: 8px;
            padding: 2px 5px;
            border-radius: 6px;
            background: var(--el-fill-color-light);
            color: var(--kb-muted);
            font-size: 12px;
            font-variant-numeric: tabular-nums;
            text-align: center;
          }
          .kb-copy-module {
            flex: none;
            margin: 0 4px 0 0;
            :deep(.el-icon) { font-size: 12px; }
          }
        }
        .kb-section-button {
            display: flex;
            min-height: 44px;
            align-items: center;
            gap: 8px;
            padding: 4px 8px;
            flex: 1;
            min-width: 0;
            border: 0;
            border-radius: 8px;
            background: transparent;
            color: inherit;
            text-align: left;
            cursor: pointer;

            &:focus-visible { outline: 2px solid var(--kb-accent); outline-offset: 2px; }
            .kb-mark { width: 28px; height: 28px; font-size: 15px; }
            .kb-section-name {
              min-width: 0;
              flex: 1;
              container-type: inline-size;
              overflow: hidden;
              font-size: 13px;
              font-weight: 600;

              .kb-section-text {
                display: block;
                overflow: hidden;
                white-space: nowrap;
                text-overflow: ellipsis;
              }
            }

            @media (prefers-reduced-motion: no-preference) {
              &:hover .kb-section-name.is-overflowing, &:focus-visible .kb-section-name.is-overflowing {
                mask-image: linear-gradient(to right, transparent, #000 8px, #000 calc(100% - 8px), transparent);

                .kb-section-text {
                  width: max-content;
                  padding-inline-end: 8px;
                  box-sizing: content-box;
                  overflow: visible;
                  animation: kb-reveal-module-title 4.8s cubic-bezier(0.25, 0.55, 0.35, 1) infinite;
                }
              }
            }
        }
      }
      .kb-workspace-empty { display: grid; place-items: center; color: var(--kb-muted); }
      .kb-section-panel {
        padding: 12px 20px;
        --el-color-primary: color-mix(in srgb, var(--kb-accent) 76%, var(--kb-ink));

        .kb-panel-heading {
          margin-bottom: 14px;
          padding: 10px 0;
          border-bottom: 1px solid color-mix(in srgb, var(--el-border-color-light) 40%, transparent);
          color: var(--kb-ink);
          h2 { display: flex; align-items: center; min-width: 0; gap: 10px; overflow-wrap: anywhere; }
        }
        .kb-section-title-field {
          width: min(100%, 440px);
          :deep(.el-form-item__content) { min-width: 0; }
          :deep(.el-input) { width: min(100%, 320px); }
        }
        .kb-tab-heading {
          margin-bottom: 10px;
          padding-top: 8px;
          border-top: 1px solid color-mix(in srgb, var(--el-border-color-light) 40%, transparent);

          .kb-tab-label, .kb-presets { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; }
          .kb-presets .el-button { margin: 0; }
          .kb-module-limit { color: var(--el-color-warning); font-size: 12px; }
          .kb-add-card:not(:disabled) { color: #075cf0; }
          .kb-preset-action:not(:disabled):not(.is-disabled) {
            color: color-mix(in srgb, var(--kb-accent) 80%, var(--kb-ink));

            &:hover, &:focus-visible {
              background: color-mix(in srgb, var(--kb-accent) 10%, var(--kb-surface));
            }
          }
        }
        :deep(.el-textarea__inner) { min-height: clamp(168px, 28vh, 360px) !important; }
        .kb-card-heading {
          margin-bottom: 12px;

          .kb-section-title-field { flex: 1 1 320px; max-width: 440px; margin-bottom: 0; }
          .kb-card-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 4px; }
          .kb-card-actions .el-button { margin: 0; }
        }
        .kb-image-heading, .kb-image-notice { display: flex; align-items: center; gap: 6px; }
        .kb-image-heading { flex-wrap: wrap; gap: 4px 10px; }
        .kb-image-empty-hint { color: var(--kb-muted); font-size: 12px; }
        .kb-image-notice {
          color: var(--el-color-danger);
          font-size: 12px;

          .el-icon { flex: none; }
        }
        .kb-gallery {
          display: flex;
          flex-wrap: wrap;
          gap: 12px;
          margin-top: 12px;

          .kb-image-card {
            display: grid;
            width: 140px;
            gap: 6px;

            .el-image, .kb-image-fallback { height: 92px; border-radius: 6px; background: var(--el-fill-color-light); }
            .kb-image-fallback { display: grid; place-items: center; padding: 8px; color: var(--kb-muted); text-align: center; overflow-wrap: anywhere; overflow: auto; }
            .kb-image-name :deep(.el-input__inner) { text-align: center; }
          }
        }
      }
    }
    .kb-agreement { flex-shrink: 0; margin-top: 12px; }
    .kb-agreement {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 8px 20px;
      padding-block: 8px;

      .kb-agreement-copy { flex: 1 1 440px; min-width: 0; }
      .kb-save-actions {
        display: flex;
        align-items: center;
        gap: 10px;
        min-width: 0;
        margin-inline-start: auto;

        .kb-save-reason {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          color: var(--el-color-warning);
          font-size: 12px;
          text-align: end;
          overflow-wrap: anywhere;

          .el-icon { flex: none; }
        }
        .el-button { flex-shrink: 0; }
      }
      .kb-agreement-tip { color: var(--kb-muted); font-size: 13px; line-height: 1.6; }
    }
  }
}
@keyframes kb-reveal-module-title {
  0%, 100% { transform: translateX(0); }
  29.1667%, 70.8333% { transform: translateX(min(0px, calc(100cqw - 100%))); }
}

@media (max-width: 760px), (max-height: 720px) {
  .kb-page {
    padding: 12px;

    .kb-editor {
      .kb-form { flex: none; grid-template-rows: auto; }
      .kb-workspace {
        min-height: 360px;
        .kb-section-panel { overflow: visible; }
        .kb-outline {
          .kb-outline-heading {
            position: sticky;
            top: 0;
            z-index: 1;
            background: var(--kb-surface);
          }
          .kb-outline-list { max-height: 240px; }
        }
      }
    }
  }
}
@container (max-width: 670px) {
  .kb-page .kb-heading .kb-basics .kb-fields {
    grid-template-columns: minmax(0, 236px) minmax(0, 300px);
  }
}
@container (max-width: 410px) {
  .kb-page .kb-heading .kb-basics .kb-fields { grid-template-columns: minmax(0, 300px); }
}
@media (max-width: 760px) {
  .kb-page .kb-editor .kb-workspace { grid-template-columns: minmax(0, 1fr); }
}
</style>
