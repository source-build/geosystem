<template>
  <div class="seo-page">
    <div class="seo-page-inner">
      <SeoLaunchpad
        v-model:website="form.website"
        :config-error="optionsError"
        @configure="handleConfigure"
        @history="handleShowHistory"
      />
      <el-dialog
        v-model="createShow"
        class="seo-create-dialog"
        width="min(1040px, calc(100% - 32px))"
        top="6vh"
        title="配置 SEO 检测"
        :append-to-body="false"
        :close-on-click-modal="!submitting"
        :close-on-press-escape="!submitting"
        :show-close="!submitting"
        aria-label="配置 SEO 检测"
      >
        <section class="seo-setup" aria-labelledby="seo-setup-title">
          <header class="seo-setup-header">
            <div class="seo-heading-group">
              <div class="seo-dialog-eyebrow"
                ><ScanLine :size="18" :stroke-width="1.5" /><span
                  >SEO / 新建搜索档案</span
                ></div
              >
              <h2 id="seo-setup-title">定义你的<span>搜索坐标</span></h2>
              <p>从官网、品牌和关键词出发，看清你在搜索结果中的位置</p>
            </div>
            <div class="seo-dialog-context"
              ><span class="seo-dialog-domain"
                ><Globe2 :size="14" :stroke-width="1.5" /><span>{{
                  form.website.trim() || "等待输入官网域名"
                }}</span></span
              ><span class="seo-dialog-scope"
                ><span>{{
                  form.engines.map(engineLabel).join("、") || "请选择搜索引擎"
                }}</span
                ><i></i><span>{{ keywordCount }} 个关键词</span><i></i
                ><span>{{ trackedCount }} 个跟踪链接</span></span
              ></div
            >
          </header>
          <el-alert
            v-if="optionsError"
            class="seo-config-error"
            :title="optionsError"
            type="warning"
            :closable="false"
            show-icon
          />
          <el-form
            ref="formRef"
            :model="form"
            :rules="rules"
            label-position="top"
            :disabled="submitting"
            class="seo-setup-form"
            @submit.prevent="handleSubmit"
          >
            <div class="seo-input-workspace">
              <div class="seo-primary-fields">
                <div class="seo-field-section-title"
                  ><span><em>01</em> 品牌坐标</span
                  ><small>告诉我们，用户要寻找谁</small></div
                >
                <div class="seo-identity-fields">
                  <el-form-item label="官网地址" prop="website"
                    ><el-input
                      v-model="form.website"
                      placeholder="https://example.cn"
                      maxlength="2048"
                      ><template #prefix
                        ><Globe2
                          :size="16"
                          :stroke-width="1.5" /></template></el-input
                  ></el-form-item>
                  <el-form-item label="品牌名称" prop="brand_name"
                    ><el-input
                      v-model="form.brand_name"
                      placeholder="输入品牌全称或简称"
                      maxlength="100"
                  /></el-form-item>
                </div>
                <div class="seo-field-section-title seo-keyword-section-title"
                  ><span><em>02</em> 搜索线索</span
                  ><small>用户可能用哪些词找到你</small></div
                >
                <el-form-item prop="keywordText" class="seo-keyword-field">
                  <template #label
                    ><div class="seo-input-label"
                      ><span>检测关键词</span
                      ><small
                        :class="{
                          'is-over-limit':
                            keywordCount > (options?.max_keywords || 20),
                        }"
                        >{{ keywordCount }} /
                        {{ options?.max_keywords || 20 }}</small
                      ></div
                    ></template
                  >
                  <el-input
                    v-model="form.keywordText"
                    type="textarea"
                    resize="none"
                    :rows="4"
                    maxlength="6000"
                    placeholder="每行一个，输入与你的业务相关的关键词&#10;例如：工业设备维修&#10;设备维保服务"
                  />
                </el-form-item>
                <div class="seo-keyword-help"
                  ><span>重复关键词自动合并</span
                  ><span>品牌词将额外独立查询</span></div
                >
              </div>
              <aside class="seo-secondary-fields">
                <div class="seo-field-section-title"
                  ><span><em>03</em> 探索范围</span></div
                >
                <p class="seo-settings-caption"
                  >选择本次查看的搜索范围，也可以带上你想追踪的文章。</p
                >
                <div class="seo-search-settings">
                  <el-form-item label="搜索引擎" prop="engines">
                    <div
                      class="seo-engine-options"
                      role="group"
                      aria-label="搜索引擎"
                    >
                      <label
                        v-for="engine in options?.engines || []"
                        :key="engine.value"
                        class="seo-engine-option"
                      >
                        <SeoEngineName
                          :engine="engine.value"
                          :label="engine.label"
                        />
                        <input
                          v-model="form.engines"
                          type="checkbox"
                          :value="engine.value"
                          :disabled="!engine.enabled || submitting"
                          @change="formRef?.clearValidate('engines')"
                        />
                        <span class="seo-engine-check" aria-hidden="true"
                          ><Check :size="12" :stroke-width="2.5"
                        /></span>
                      </label>
                    </div>
                  </el-form-item>
                  <el-form-item label="查询深度" prop="result_limit"
                    ><el-select
                      v-model="form.result_limit"
                      popper-class="seo-create-select"
                      ><el-option
                        v-for="limit in resultLimits"
                        :key="limit"
                        :label="`前 ${limit} 条搜索结果`"
                        :value="limit" /></el-select
                  ></el-form-item>
                </div>
                <el-form-item prop="trackedText" class="seo-tracked-field"
                  ><template #label
                    ><div class="seo-input-label"
                      ><span>跟踪文章 URL <em>可选</em></span
                      ><small
                        :class="{
                          'is-over-limit':
                            trackedCount > (options?.max_tracked_urls || 20),
                        }"
                        >{{ trackedCount }} /
                        {{ options?.max_tracked_urls || 20 }}</small
                      ></div
                    ></template
                  ><el-input
                    v-model="form.trackedText"
                    type="textarea"
                    resize="none"
                    :rows="3"
                    maxlength="42000"
                    placeholder="每行一个完整文章链接&#10;检查内容是否出现在搜索结果中"
                /></el-form-item>
              </aside>
            </div>
            <footer class="seo-setup-footer">
              <div class="seo-data-note"
                ><ShieldCheck :size="16" :stroke-width="1.5" /><span>
                  <template v-if="options?.power_per_engine === 0"
                    >本次<strong class="seo-price-emphasis">免费</strong> ·
                    提交后后台执行</template
                  >
                  <template v-else-if="options"
                    >预计预扣
                    <strong class="seo-price-emphasis">{{
                      selectedPower
                    }}</strong>
                    算力（每个平台
                    <strong class="seo-price-emphasis">{{
                      options.power_per_engine
                    }}</strong>
                    算力）</template
                  >
                  <template v-else>等待获取算力定价</template>
                  <small
                    v-if="(options?.power_per_engine ?? 0) > 0"
                    :class="{ 'seo-balance-short': balanceInsufficient }"
                    >可用算力 {{ options?.available_power ?? "—"
                    }}{{ balanceInsufficient ? " · 余额不足" : "" }}</small
                  ><small>每个平台单独计费，检测未完整完成退回算力</small></span
                ></div
              >
              <div class="seo-submit-group"
                ><el-button
                  class="seo-cancel-button"
                  :disabled="submitting"
                  @click="createShow = false"
                  >稍后再说</el-button
                ><el-button
                  class="seo-start-button"
                  type="primary"
                  :loading="submitting"
                  :disabled="!canAffordDetection"
                  @click="handleSubmit"
                  ><span>{{ submitting ? "正在提交" : "开始 SEO 检测" }}</span
                  ><ArrowUpRight
                    v-if="!submitting"
                    :size="18"
                    :stroke-width="1.5" /></el-button
              ></div>
            </footer>
          </el-form>
          <div class="seo-measurement-scope"
            ><Info :size="14" :stroke-width="1.5" /><span
              >结果仅代表本次查询范围，未发现不等于未收录；不提供搜索量、百度指数或精确收录总量</span
            ></div
          >
        </section>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  onActivated,
  onDeactivated,
  onMounted,
  onUnmounted,
  reactive,
  ref,
  watch,
} from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";
import {
  ArrowUpRight,
  Check,
  Globe2,
  Info,
  ScanLine,
  ShieldCheck,
} from "lucide-vue-next";
import { createSeoTask, getSeoOptions } from "@/api/biz/seoDiagnose";
import type { SeoOptions } from "@/api/biz/seoDiagnose";
import SeoLaunchpad from "./components/SeoLaunchpad.vue";
import SeoEngineName from "./components/SeoEngineName.vue";

interface SeoForm {
  website: string;
  brand_name: string;
  keywordText: string;
  trackedText: string;
  engines: string[];
  result_limit: number;
}

defineOptions({ name: "seoDiagnose" });

const route = useRoute();
const router = useRouter();
const reportPath = "/biz/diagnosis/seoDiagnoseReport";
let entryPath = "";
const createShow = ref(false);
const options = ref<SeoOptions | null>(null);
const optionsError = ref("");
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<SeoForm>({
  website: "",
  brand_name: "",
  keywordText: "",
  trackedText: "",
  engines: ["baidu"],
  result_limit: 20,
});
let pageActive = false;
let disposed = false;
let refreshVersion = 0;
let requestController: AbortController | undefined;
const rules: FormRules<SeoForm> = {
  engines: [
    {
      validator: (_rule, value: string[], callback) => {
        const valid =
          value.length > 0 &&
          value.every((engine) =>
            options.value?.engines.some(
              (item) => item.value === engine && item.enabled,
            ),
          );
        callback(valid ? undefined : new Error("请选择至少一个可用的搜索引擎"));
      },
      trigger: "change",
    },
  ],
  website: [
    { required: true, message: "请输入官网地址", trigger: "blur" },
    {
      validator: (_rule, value, callback) => {
        callback(
          isPublicWebsite(value)
            ? undefined
            : new Error(
                "请输入有效的公网域名，不支持 IP、localhost 或带账号的地址",
              ),
        );
      },
      trigger: "blur",
    },
  ],
  brand_name: [
    {
      required: true,
      whitespace: true,
      message: "请输入品牌名称",
      trigger: "blur",
    },
  ],
  keywordText: [
    {
      validator: (_rule, value, callback) => {
        const keywords = splitLines(value);
        callback(
          !keywords.length
            ? new Error("请至少输入一个关键词")
            : keywords.length > (options.value?.max_keywords || 20)
              ? new Error("关键词数量超过限制")
              : keywords.some((item) => item.length > 100)
                ? new Error("每个关键词最多 100 个字符")
                : undefined,
        );
      },
      trigger: "blur",
    },
  ],
  trackedText: [
    {
      validator: (_rule, value, callback) => {
        const urls = splitLines(value);
        callback(
          urls.length > (options.value?.max_tracked_urls || 20)
            ? new Error("跟踪 URL 数量超过限制")
            : urls.some((item) => !isPublicWebsite(item, true))
              ? new Error("请填写有效的完整公网 HTTP(S) URL")
              : undefined,
        );
      },
      trigger: "blur",
    },
  ],
};

function engineLabel(engine: string): string {
  return (
    options.value?.engines.find((item) => item.value === engine)?.label ??
    engine
  );
}

const selectedPower = computed(
  () =>
    Math.round(
      (options.value?.power_per_engine ?? 0) * form.engines.length * 100,
    ) / 100,
);
const balanceInsufficient = computed(() => {
  const balance = options.value?.available_power;
  return balance != null && selectedPower.value > balance;
});
const canAffordDetection = computed(() => {
  const config = options.value;
  return (
    !!config &&
    (config.power_per_engine === 0 ||
      (config.power_per_engine > 0 &&
        config.available_power != null &&
        !balanceInsufficient.value))
  );
});
const keywordCount = computed(() => splitLines(form.keywordText).length);
const trackedCount = computed(() => splitLines(form.trackedText).length);
const resultLimits = computed(() =>
  [10, 20, 30, 50].filter(
    (limit) => limit <= (options.value?.max_result_limit || 50),
  ),
);

const handleShowHistory = async () => {
  if (!router.getRoutes().some((item) => item.path === reportPath)) {
    ElMessage.warning("请先配置 SEO 检测报告菜单并授权");
    return;
  }
  try {
    await router.push({ path: reportPath });
  } catch (error) {
    ElMessage.error(`打开报告失败：${getErrorMessage(error)}`);
  }
};
const handleConfigure = () => {
  createShow.value = true;
  options.value = null;
  void loadOptions();
};
const handleSubmit = async () => {
  if (
    submitting.value ||
    !pageActive ||
    !canAffordDetection.value ||
    !formRef.value
  )
    return;
  submitting.value = true;
  try {
    const valid = await formRef.value.validate().catch(() => false);
    if (!valid || !pageActive || disposed || !canAffordDetection.value) return;
    const payload = {
      website: form.website.trim(),
      brand_name: form.brand_name.trim(),
      keywords: splitLines(form.keywordText),
      tracked_urls: splitLines(form.trackedText),
      result_limit: form.result_limit,
    };
    let createdCount = 0;
    const failures: { engine: string; reason: string }[] = [];

    for (const engine of form.engines) {
      try {
        const { data } = await createSeoTask({ ...payload, engine });
        if (data.code !== 0) throw data;
        createdCount++;
      } catch (error) {
        failures.push({ engine, reason: getErrorMessage(error) });
      }
    }

    if (disposed || !pageActive) return;
    if (failures.length > 0) {
      form.engines = failures.map(({ engine }) => engine);
      const details = failures
        .map(({ engine, reason }) => `${engineLabel(engine)}（${reason}）`)
        .join("、");
      if (createdCount > 0) {
        ElMessage.warning(
          `已提交 ${createdCount} 条检测，以下平台提交失败：${details}`,
        );
      } else {
        ElMessage.error(`检测提交失败：${details}`);
      }
      if ((options.value?.power_per_engine ?? 0) > 0) {
        options.value = null;
        await loadOptions();
      }
      return;
    }

    createShow.value = false;
    ElMessage.success(`已提交 ${createdCount} 条检测任务`);
    await handleShowHistory();
  } catch (error) {
    if (!disposed && pageActive) ElMessage.error(getErrorMessage(error));
  } finally {
    submitting.value = false;
  }
};
const handleVisibility = () => {
  if (document.hidden) stopOptions();
  else if (pageActive && !options.value) void loadOptions();
};

function splitLines(value: string): string[] {
  return [
    ...new Set(
      value
        .split(/\r?\n/)
        .map((item) => item.trim())
        .filter(Boolean),
    ),
  ];
}
function isPublicWebsite(value: string, requireProtocol = false): boolean {
  try {
    const input = value.trim();
    if (requireProtocol && !/^https?:\/\//i.test(input)) return false;
    const url = new URL(
      /^[a-z][a-z0-9+.-]*:\/\//i.test(input) ? input : `https://${input}`,
    );
    const host = url.hostname.toLowerCase();
    return (
      ["http:", "https:"].includes(url.protocol) &&
      !url.username &&
      !url.password &&
      host.includes(".") &&
      !host.endsWith(".localhost") &&
      !host.endsWith(".local") &&
      !/^[\d.]+$/.test(host) &&
      !host.includes(":") &&
      !host.includes("[")
    );
  } catch {
    return false;
  }
}
function getErrorMessage(error: unknown): string {
  const value = error as { err_msg?: string; message?: string };
  return value?.err_msg || value?.message || "请求失败，请稍后刷新重试";
}
function stopOptions() {
  refreshVersion++;
  requestController?.abort();
  requestController = undefined;
}
async function loadOptions() {
  stopOptions();
  if (!pageActive || document.hidden || disposed) return;
  const version = refreshVersion;
  const controller = new AbortController();
  requestController = controller;
  try {
    const { data } = await getSeoOptions(controller.signal);
    if (version !== refreshVersion) return;
    if (data.code !== 0) throw data;
    options.value = data.result;
    form.engines = form.engines.filter((engine) =>
      options.value?.engines.some(
        (item) => item.value === engine && item.enabled,
      ),
    );
    if (!resultLimits.value.includes(form.result_limit))
      form.result_limit = resultLimits.value.at(-1) ?? 20;
    optionsError.value = "";
  } catch (error) {
    if (version === refreshVersion)
      optionsError.value = `检测配置加载失败，暂不能新建任务：${getErrorMessage(error)}`;
  } finally {
    if (version === refreshVersion) requestController = undefined;
  }
}
function consumeCreateQuery() {
  if (!pageActive || route.path !== entryPath || route.query.create !== "1")
    return;
  handleConfigure();
  const query = { ...route.query };
  delete query.create;
  void router.replace({ path: route.path, query }).catch((error) => {
    if (pageActive) ElMessage.error(getErrorMessage(error));
  });
}
function activatePage() {
  if (pageActive || disposed) return;
  pageActive = true;
  entryPath = route.path;
  if (!options.value) void loadOptions();
  consumeCreateQuery();
}

watch(() => route.query.create, consumeCreateQuery);
onMounted(() => {
  document.addEventListener("visibilitychange", handleVisibility);
  activatePage();
});
onActivated(activatePage);
onDeactivated(() => {
  pageActive = false;
  createShow.value = false;
  stopOptions();
});
onUnmounted(() => {
  disposed = true;
  pageActive = false;
  stopOptions();
  document.removeEventListener("visibilitychange", handleVisibility);
});
</script>

<style scoped lang="scss">
.seo-page {
  width: 100%;
  height: 100%;
  min-height: 0;
  min-width: 0;
  overflow-y: auto;
  overflow-x: hidden;
  box-sizing: border-box;
  scrollbar-gutter: stable;
  color: var(--el-text-color-primary);
  .seo-page-inner {
    box-sizing: border-box;
    width: 100%;
    padding: 12px;
    :deep(.seo-create-dialog) {
      border-radius: 20px;
      padding: 0;
      overflow: hidden;
      .el-dialog__header {
        padding: 0;
        margin: 0;
        height: 0;
      }
      .el-dialog__title {
        position: absolute;
        width: 1px;
        height: 1px;
        overflow: hidden;
        clip-path: inset(50%);
        white-space: nowrap;
      }
      .el-dialog__headerbtn {
        top: 16px;
        right: 16px;
        z-index: 2;
        width: 32px;
        height: 32px;
        border: 1px solid #ffffff24;
        border-radius: 8px;
        background: #ffffff08;
        transition: background-color 180ms ease;
        .el-dialog__close {
          color: #d5dcd2;
        }
        &:hover {
          background: #ffffff18;
          .el-dialog__close {
            color: #e2edcc;
          }
        }
        &:focus-visible {
          outline: 2px solid #d6eea5;
          outline-offset: 3px;
        }
      }
      .el-dialog__body {
        max-height: 84dvh;
        overflow-y: auto;
        overscroll-behavior: contain;
      }
    }
    .seo-setup {
      --el-color-primary: #516830;
      --el-color-primary-light-9: #f1f6e9;
      background: var(--el-bg-color-overlay);
      border-radius: 16px;
      overflow: hidden;
      margin-bottom: 0;
      .seo-setup-header {
        padding: 28px 32px 0;
        margin-bottom: 24px;
        background: #111412;
        color: #f4f6f2;
        .seo-heading-group {
          .seo-dialog-eyebrow {
            display: flex;
            align-items: center;
            gap: 8px;
            padding-right: 32px;
            color: #bac4b6;
            font-size: 11px;
            > svg {
              color: #d6eea5;
            }
          }
          h2 {
            margin: 20px 0 12px;
            font-size: 30px;
            font-weight: 500;
            line-height: 1.3;
            > span {
              color: #d6eea5;
            }
          }
          p {
            margin: 0;
            color: #a8b0a8;
            font-size: 12px;
            line-height: 1.8;
          }
        }
        .seo-dialog-context {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          justify-content: space-between;
          gap: 12px 24px;
          padding: 16px 0;
          margin-top: 24px;
          border-top: 1px solid #ffffff14;
          font-size: 11px;
          color: #bac4b6;
        }
        .seo-dialog-domain {
          display: flex;
          align-items: center;
          gap: 8px;
          min-width: 0;
          flex: 1 1 240px;
          > svg {
            flex-shrink: 0;
          }
          > span {
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
          }
        }
        .seo-dialog-scope {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          gap: 12px;
          font-variant-numeric: tabular-nums;
          > span:first-child {
            color: #d6eea5;
          }
          i {
            width: 3px;
            height: 3px;
            border-radius: 50%;
            background: #657065;
          }
        }
      }
      .seo-price-emphasis {
        color: var(--el-color-danger);
        font-weight: 700;
      }
      .seo-config-error {
        width: auto;
        margin: 0 32px 20px;
      }
      .seo-setup-form {
        .seo-input-workspace {
          display: grid;
          grid-template-columns: minmax(0, 1.5fr) minmax(260px, 1fr);
          gap: 24px;
          padding: 0 32px 24px;
          .seo-field-section-title {
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            gap: 8px 16px;
            margin-bottom: 16px;
            > span {
              display: flex;
              align-items: center;
              gap: 8px;
              font-size: 13px;
              font-weight: 500;
              em {
                display: inline-grid;
                place-items: center;
                width: 24px;
                height: 24px;
                border-radius: 6px;
                background: var(--el-fill-color);
                color: var(--el-text-color-secondary);
                font-style: normal;
                font-size: 10px;
                font-variant-numeric: tabular-nums;
              }
            }
            small {
              font-size: 11px;
              color: var(--el-text-color-secondary);
            }
          }
          .seo-keyword-section-title {
            margin-top: 4px;
          }
          .seo-primary-fields {
            min-width: 0;
            .seo-identity-fields {
              display: grid;
              grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
              gap: 20px;
            }
            .seo-keyword-field {
              margin-bottom: 12px;
            }
            .seo-keyword-help {
              display: flex;
              flex-wrap: wrap;
              gap: 8px 20px;
              font-size: 12px;
              line-height: 1.6;
              color: var(--el-text-color-secondary);
            }
          }
          .seo-engine-options {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            width: 100%;
          }
          .seo-engine-option {
            position: relative;
            display: inline-flex;
            align-items: center;
            justify-content: space-between;
            gap: 10px;
            flex: 1 1 86px;
            box-sizing: border-box;
            min-height: 44px;
            padding: 0 10px;
            border: 1px solid var(--el-border-color);
            border-radius: 10px;
            background: var(--el-bg-color);
            color: var(--el-text-color-primary);
            cursor: pointer;
            transition:
              background-color 160ms ease,
              border-color 160ms ease,
              transform 120ms ease;

            input {
              position: absolute;
              width: 1px;
              height: 1px;
              margin: 0;
              clip-path: inset(50%);
            }
            .seo-engine-check {
              display: grid;
              place-items: center;
              flex: none;
              width: 17px;
              height: 17px;
              box-sizing: border-box;
              border: 1px solid var(--el-border-color-darker);
              border-radius: 5px;
              color: #fff;
              transition:
                background-color 160ms ease,
                border-color 160ms ease;

              svg {
                opacity: 0;
                transform: scale(0.55);
                transition:
                  opacity 120ms ease,
                  transform 180ms ease-out;
              }
            }
            &:hover:not(:has(input:disabled)) {
              border-color: var(--el-color-primary);
            }
            &:active:not(:has(input:disabled)) {
              transform: scale(0.97);
            }
            &:has(input:checked) {
              border-color: var(--el-color-primary);
              background: var(--el-color-primary-light-9);

              .seo-engine-check {
                border-color: var(--el-color-primary);
                background: var(--el-color-primary);
                svg {
                  opacity: 1;
                  transform: scale(1);
                }
              }
            }
            &:has(input:focus-visible) {
              outline: 2px solid var(--el-color-primary);
              outline-offset: 2px;
            }
            &:has(input:disabled) {
              opacity: 0.65;
              cursor: not-allowed;
            }
            @media (prefers-reduced-motion: reduce) {
              &,
              .seo-engine-check,
              .seo-engine-check svg {
                transition: none;
              }
              &:active:not(:has(input:disabled)) {
                transform: none;
              }
            }
          }
          .seo-secondary-fields {
            min-width: 0;
            padding: 20px;
            border-radius: 12px;
            background: var(--el-fill-color-lighter);
            .seo-settings-caption {
              margin: -4px 0 20px;
              font-size: 11px;
              line-height: 1.8;
              color: var(--el-text-color-secondary);
            }
            .seo-tracked-field {
              margin-bottom: 0;
            }
          }
        }
        .seo-setup-footer {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          justify-content: space-between;
          gap: 16px;
          position: sticky;
          bottom: 0;
          z-index: 1;
          padding: 16px 32px;
          background: var(--el-bg-color-overlay);
          border-top: 1px solid var(--el-border-color-extra-light);
          .seo-data-note {
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 12px;
            color: var(--el-text-color-primary);
            > svg {
              flex-shrink: 0;
              color: var(--el-text-color-secondary);
            }
            small {
              display: block;
              margin-top: 4px;
              color: var(--el-text-color-secondary);
              font-size: 11px;
              &.seo-balance-short {
                color: var(--el-color-danger);
              }
            }
          }
          .seo-submit-group {
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            gap: 8px;
            .el-button {
              height: 44px;
              margin-left: 0;
              border-radius: 8px;
              padding: 0 20px;
              font-size: 12px;
              :deep(> span) {
                gap: 16px;
              }
            }
            .seo-cancel-button {
              border-color: transparent;
              background: transparent;
              color: var(--el-text-color-secondary);
              &:hover {
                background: var(--el-fill-color-lighter);
                color: var(--el-text-color-primary);
              }
            }
            .seo-start-button {
              --el-button-bg-color: #d6eea5;
              --el-button-border-color: #d6eea5;
              --el-button-text-color: #28321f;
              --el-button-hover-bg-color: #c3df89;
              --el-button-hover-border-color: #c3df89;
              --el-button-hover-text-color: #28321f;
              --el-button-active-bg-color: #b5d275;
              --el-button-active-border-color: #b5d275;
              --el-button-active-text-color: #28321f;
              --el-button-disabled-bg-color: var(--el-fill-color);
              --el-button-disabled-border-color: var(
                --el-border-color-extra-light
              );
              --el-button-disabled-text-color: var(--el-text-color-placeholder);
              font-weight: 500;
              &:focus-visible {
                outline: 2px solid #829d52;
                outline-offset: 3px;
              }
            }
          }
        }
        :deep(.el-form-item) {
          margin-bottom: 20px;
          .el-form-item__label {
            display: flex;
            font-size: 12px;
            line-height: 20px;
            padding: 0;
            margin-bottom: 8px;
            width: 100%;
          }
        }
        :deep(.el-input__wrapper),
        :deep(.el-select__wrapper) {
          border-radius: 8px;
          min-height: 44px;
          box-sizing: border-box;
          background: var(--el-bg-color-overlay);
          box-shadow: 0 0 0 1px var(--el-border-color-lighter) inset;
          transition:
            background-color 180ms cubic-bezier(0.22, 1, 0.36, 1),
            box-shadow 180ms cubic-bezier(0.22, 1, 0.36, 1);
          &.is-focus,
          &.is-focused {
            background: var(--el-bg-color-overlay);
            box-shadow: 0 0 0 1px var(--el-color-primary) inset;
          }
        }
        :deep(.el-textarea__inner) {
          border-radius: 8px;
          background: var(--el-bg-color-overlay);
          padding: 12px 16px;
          font-size: 12px;
          line-height: 1.9;
          resize: vertical;
          box-shadow: 0 0 0 1px var(--el-border-color-lighter) inset;
          transition:
            background-color 180ms cubic-bezier(0.22, 1, 0.36, 1),
            box-shadow 180ms cubic-bezier(0.22, 1, 0.36, 1);
          &:focus {
            background: var(--el-bg-color-overlay);
            box-shadow: 0 0 0 1px var(--el-color-primary) inset;
          }
        }
        .el-select {
          width: 100%;
        }
        .seo-input-label {
          display: flex;
          align-items: baseline;
          justify-content: space-between;
          gap: 12px;
          flex: 1;
          min-width: 0;
          small {
            font-size: 12px;
            font-variant-numeric: tabular-nums;
            color: var(--el-text-color-secondary);
            &.is-over-limit {
              color: var(--el-color-danger);
            }
          }
          em {
            font-size: 12px;
            font-style: normal;
            font-weight: 400;
            color: var(--el-text-color-secondary);
            margin-left: 4px;
          }
        }
      }
      .seo-measurement-scope {
        display: flex;
        align-items: flex-start;
        gap: 8px;
        padding: 12px 32px;
        font-size: 11px;
        line-height: 1.8;
        color: var(--el-text-color-secondary);
        background: var(--el-fill-color-lighter);
        > svg {
          flex-shrink: 0;
          margin-top: 3px;
        }
      }
    }
  }
}
:global(.seo-create-select) {
  --el-color-primary: #516830;
}
@media (max-width: 1000px) {
  .seo-page .seo-page-inner .seo-setup .seo-setup-form .seo-input-workspace {
    grid-template-columns: minmax(0, 1fr);
    gap: 24px;
    .seo-secondary-fields {
      padding: 20px;
      .seo-search-settings {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 20px;
      }
    }
  }
}
@media (max-width: 640px) {
  .seo-page .seo-page-inner {
    padding: 8px;
    .seo-setup {
      .seo-setup-header {
        padding: 24px 20px 0;
        .seo-heading-group h2 {
          font-size: 26px;
        }
        .seo-dialog-context {
          gap: 12px;
          margin-top: 20px;
        }
      }
      .seo-config-error {
        margin-right: 20px;
        margin-left: 20px;
      }
      .seo-setup-form {
        .seo-input-workspace {
          padding: 0 20px 24px;
          .seo-primary-fields .seo-identity-fields {
            grid-template-columns: minmax(0, 1fr);
            gap: 0;
          }
        }
        .seo-setup-footer {
          padding: 16px 20px;
          .seo-submit-group {
            width: 100%;
            display: grid;
            grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
            gap: 8px;
            .el-button {
              width: 100%;
              padding: 0 12px;
            }
          }
        }
      }
      .seo-measurement-scope {
        padding: 12px 20px;
      }
    }
  }
}
</style>
