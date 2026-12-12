<template>
  <div class="refinement-workspace" v-loading="loading">
    <header class="refinement-bar">
      <div class="bar-title">
        <el-button
          aria-label="返回项目列表"
          icon="ArrowLeft"
          circle
          @click="goProjects"
        />
        <h2>AI 站点优化</h2>
        <span class="bar-sub">{{ project?.name || "站点项目" }}</span>
        <el-tag v-if="detail" :type="statusTag" effect="plain" size="small">{{
          statusLabel
        }}</el-tag>
      </div>
      <div class="bar-ops">
        <el-button
          v-if="project?.current_revision_id"
          @click="historyVisible = true"
          >会话记录<span v-if="historyTotal"
            >（{{ historyTotal }}）</span
          ></el-button
        >
        <span v-if="detail" class="bar-usage"
          >合计 {{ detail.session.total_tokens || 0 }} Token · 已结算
          {{ formatAmount(detail.session.deduct_amount) }} 算力</span
        >
        <el-button
          v-if="detail?.session.status === 'billing_pending'"
          :loading="acting"
          @click="settle"
          >重试结算</el-button
        >
        <el-button
          v-if="editable"
          :disabled="pending"
          :loading="acting"
          @click="discard"
          >放弃候选</el-button
        >
        <el-button
          v-if="editable || detail?.session.status === 'confirming'"
          type="primary"
          :disabled="!canConfirm"
          :loading="acting"
          @click="confirm"
        >
          {{
            detail?.session.status === "confirming"
              ? "继续保存新版本"
              : "确认并保存新版本"
          }}
        </el-button>
        <el-button
          v-if="terminal"
          type="primary"
          :loading="acting"
          @click="startSession"
          >基于最新版本新建会话</el-button
        >
        <el-button
          v-if="!detail && project?.current_revision_id"
          type="primary"
          icon="Plus"
          :loading="acting"
          @click="startSession"
          >开始新会话</el-button
        >
      </div>
    </header>

    <main class="refinement-stage">
      <div v-if="!project?.current_revision_id && !loading" class="stage-empty">
        <el-empty
          description="请先在编辑器完成站点构建，生成已确认版本后再优化。"
          :image-size="80"
        />
      </div>

      <template v-else-if="detail">
        <div v-if="noticeList.length" class="stage-notices">
          <el-alert
            v-for="notice in noticeList"
            :key="notice.title"
            :title="notice.title"
            :type="notice.type"
            show-icon
            :closable="false"
          />
        </div>

        <div class="stage-columns">
          <section class="chat-pane" aria-label="优化对话">
            <div
              ref="turnListRef"
              class="turn-list"
              aria-live="polite"
              @scroll="onTurnListScroll"
            >
              <el-empty
                v-if="!detail.turns.length"
                description="描述想调整的页面和内容，Agent 会读取当前网页并在候选区修改。"
                :image-size="72"
              />
              <article v-for="turn in detail.turns" :key="turn.id" class="turn">
                <time
                  v-if="turn.created_at"
                  class="turn-time"
                  :datetime="turn.created_at"
                  >{{ formatDate(turn.created_at) }}</time
                >
                <div class="msg user"
                  ><span class="who">你</span>{{ turn.prompt }}</div
                >
                <div class="msg agent">
                  <span class="who">
                    优化助手
                    <span
                      v-if="
                        turn.status === 'queued' || turn.status === 'running'
                      "
                      class="processing-tag"
                      >处理中</span
                    >
                    <el-tag
                      v-else-if="turn.status === 'failed'"
                      size="small"
                      type="danger"
                      effect="plain"
                      >失败</el-tag
                    >
                  </span>
                  <div
                    class="msg-body"
                    :class="{
                      collapsed:
                        isLongTurn(turn) && !expandedTurns.has(turn.id),
                    }"
                  >
                    <MdPreview
                      :id="`refinement-turn-${turn.id}`"
                      :model-value="turnRawText(turn)"
                      :sanitize="sanitizeReplyHtml"
                      language="zh-CN"
                      preview-theme="default"
                      :no-mermaid="true"
                      :no-katex="true"
                      :no-highlight="true"
                    />
                  </div>
                  <button
                    v-if="isLongTurn(turn)"
                    type="button"
                    class="msg-toggle"
                    @click="toggleTurn(turn.id)"
                    >{{
                      expandedTurns.has(turn.id) ? "收起" : "展开全部"
                    }}</button
                  >
                </div>
              </article>
            </div>
            <div class="composer">
              <el-input
                v-model="prompt"
                type="textarea"
                :rows="3"
                :maxlength="4000"
                show-word-limit
                placeholder="例如：把首页产品优势区改成三栏，并优化文案"
                :disabled="!editable || pending"
                @keydown.ctrl.enter.prevent="sendTurn"
              />
              <div class="composer-bottom">
                <span>Ctrl + Enter 发送 · 每次模型调用按实际 Token 结算</span>
                <el-button
                  type="primary"
                  :loading="acting"
                  :disabled="!canSend"
                  @click="sendTurn"
                  >发送指令</el-button
                >
              </div>
            </div>
          </section>

          <section class="preview-pane" aria-label="候选预览">
            <div class="page-tabs">
              <button
                v-for="page in detail.pages"
                :key="page.page_id"
                type="button"
                class="page-tab"
                :class="{ active: page.page_id === activePageId }"
                @click="activePageId = page.page_id"
              >
                {{ page.storage_path
                }}<i
                  v-if="page.modified"
                  class="change-dot"
                  aria-label="已修改"
                ></i>
              </button>
            </div>
            <div class="preview-content" v-loading="previewLoading">
              <SitePreviewFrame
                v-if="previewHTML && previewChannel"
                :document="previewHTML"
                :channel="previewChannel"
                :module-ids="previewModuleIds"
                :request-module="requestPreviewModule"
              />
              <el-empty
                v-else
                :description="previewError || '请选择要预览的页面'"
                :image-size="72"
              />
            </div>
            <p class="preview-note"
              >动态脚本在隔离环境运行，仅能读取当前版本的模块内容；预览链接不跳转。确认后仍需单独发布，不会覆盖编辑器草稿。</p
            >
          </section>
        </div>
      </template>

      <div
        v-else-if="!loading && project?.current_revision_id"
        class="history-home"
      >
        <div class="history-heading">
          <div
            ><span class="section-kicker">历史会话</span
            ><h3>继续优化你的站点</h3
            ><p
              >选择已有会话继续修改；新会话将基于项目的最新已确认版本。</p
            ></div
          >
          <span class="history-count">{{ historyTotal }} 个会话</span>
        </div>
        <div v-loading="historyLoading" class="history-list">
          <button
            v-for="item in history"
            :key="item.id"
            type="button"
            class="history-item"
            @click="openSession(item.id)"
          >
            <span class="history-item-top"
              ><span class="history-item-title"
                >会话 <strong>#{{ item.id }}</strong></span
              ><el-tag
                :type="historyTagType(item.status)"
                size="small"
                effect="plain"
                >{{ sessionStatus(item.status) }}</el-tag
              ></span
            >
            <span class="history-item-date"
              >创建于 {{ formatDate(item.created_at) }}</span
            >
            <span class="history-item-bottom"
              ><span
                >基线版本 <b>#{{ item.base_revision_id }}</b></span
              ><span
                ><b>{{ item.total_tokens }}</b> Token</span
              ><span
                >已结算 <b>{{ formatAmount(item.deduct_amount) }}</b> 算力</span
              ></span
            >
            <span class="history-item-action"
              >查看会话 <span aria-hidden="true">→</span></span
            >
          </button>
          <el-empty
            v-if="!historyLoading && !history.length"
            description="还没有优化会话，点击右上角开始新会话"
            :image-size="72"
          />
        </div>
        <el-pagination
          v-if="historyTotal > historyPageSize"
          v-model:current-page="historyPage"
          :total="historyTotal"
          :page-size="historyPageSize"
          layout="prev, pager, next"
          @current-change="loadHistory"
        />
      </div>
    </main>
    <el-drawer
      v-model="historyVisible"
      title="优化会话记录"
      size="min(480px, 90vw)"
      @open="loadHistory"
    >
      <div v-loading="historyLoading" class="history-list">
        <button
          v-for="item in history"
          :key="item.id"
          type="button"
          class="history-item"
          @click="openSession(item.id)"
        >
          <span class="history-item-top"
            ><span class="history-item-title"
              >会话 <strong>#{{ item.id }}</strong></span
            ><el-tag
              :type="historyTagType(item.status)"
              size="small"
              effect="plain"
              >{{ sessionStatus(item.status) }}</el-tag
            ></span
          >
          <span class="history-item-date"
            >创建于 {{ formatDate(item.created_at) }}</span
          >
          <span class="history-item-bottom"
            ><span
              >基线版本 <b>#{{ item.base_revision_id }}</b></span
            ><span
              ><b>{{ item.total_tokens }}</b> Token</span
            ><span
              >已结算 <b>{{ formatAmount(item.deduct_amount) }}</b> 算力</span
            ></span
          >
          <span class="history-item-action"
            >查看会话 <span aria-hidden="true">→</span></span
          >
        </button>
        <el-empty
          v-if="!historyLoading && !history.length"
          description="还没有优化会话"
          :image-size="72"
        />
      </div>
      <el-pagination
        v-if="historyTotal > historyPageSize"
        v-model:current-page="historyPage"
        :total="historyTotal"
        :page-size="historyPageSize"
        layout="prev, pager, next"
        @current-change="loadHistory"
      />
    </el-drawer>
  </div>
</template>

<script setup lang="ts" name="sitebuilderRefinement">
import { v4 as uuidv4 } from "uuid";
import dayjs from "dayjs";
import { MdPreview } from "md-editor-v3";
import "md-editor-v3/lib/style.css";
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessageBox } from "element-plus";
import { useMenuStore } from "@/store/menu";
import {
  confirmSiteRefinement,
  createSiteRefinementSession,
  createSiteRefinementTurn,
  discardSiteRefinement,
  getSiteProjectDetail,
  getSiteRefinementPage,
  getSiteRefinementSession,
  listSiteRefinementSessions,
  settleSiteRefinement,
  type SiteProject,
  type SiteRefinementDetail,
  type SiteRefinementHistoryItem,
  type SiteRefinementSession,
  type SiteRefinementTurn,
} from "@/api/biz/siteBuilder";

import { getSiteRefinementPreviewModule } from "@/api/biz/sitePreview";
import SitePreviewFrame from "../components/SitePreviewFrame.vue";

const route = useRoute();
const router = useRouter();
const menuStore = useMenuStore();

function goProjects() {
  const menus = [...menuStore.menus];
  while (menus.length) {
    const menu = menus.pop();
    if (Array.isArray(menu.children)) menus.push(...menu.children);
    if (
      /\/sitebuilder\/projects\/index\.vue$/.test(String(menu.path || "")) &&
      router.hasRoute(menu.id)
    ) {
      void router.push({ name: menu.id });
      return;
    }
  }
  showToastFail("未找到可访问的项目列表，请检查菜单配置或访问权限");
}

const projectId = computed(() => Number(route.params.projectId));
const project = ref<SiteProject | null>(null);
const detail = ref<SiteRefinementDetail | null>(null);
const history = ref<SiteRefinementHistoryItem[]>([]);
const historyTotal = ref(0);
const historyPage = ref(1);
const historyPageSize = 20;
const historyLoading = ref(false);
const historyVisible = ref(false);
const loading = ref(false);
const acting = ref(false);
const pending = computed(
  () =>
    detail.value?.session.status === "running" ||
    detail.value?.turns.some(
      (turn) => turn.status === "queued" || turn.status === "running",
    ) ||
    false,
);
const stale = computed(
  () =>
    !!detail.value &&
    detail.value.session.status !== "confirmed" &&
    (detail.value.session.status === "stale" ||
      !detail.value.session.base_is_current),
);
const terminal = computed(
  () =>
    stale.value ||
    ["confirmed", "discarded"].includes(detail.value?.session.status || ""),
);
const editable = computed(
  () => detail.value?.session.status === "active" && !stale.value,
);
const canSend = computed(
  () =>
    editable.value && !pending.value && !!prompt.value.trim() && !acting.value,
);
const canConfirm = computed(
  () =>
    !stale.value &&
    !pending.value &&
    !acting.value &&
    (detail.value?.session.status === "confirming" ||
      (editable.value && detail.value?.pages.some((page) => page.modified))),
);
const statusLabel = computed(
  () =>
    ({
      active: "可继续修改",
      running: "优化中",
      billing_pending: "账务待恢复",
      stale: "基线已过期",
      confirmed: "已保存新版本",
      confirming: "保存失败，可重试",
      confirming_running: "正在保存新版本",
      cleanup_pending: "清理中断的临时构建",
      discarded: "已放弃",
    })[detail.value?.session.status || ""] ||
    detail.value?.session.status ||
    "",
);
const statusTag = computed<"success" | "warning" | "info">(() =>
  detail.value?.session.status === "confirmed"
    ? "success"
    : stale.value || detail.value?.session.status === "billing_pending"
      ? "warning"
      : "info",
);
const noticeList = computed(() => {
  const list: { title: string; type: "warning" | "error" }[] = [];
  if (detail.value?.session.status === "billing_pending")
    list.push({
      title: "模型调用的账务尚未结清，请等待恢复；在此期间不能继续修改或确认。",
      type: "warning",
    });
  if (stale.value)
    list.push({
      title: "该会话的基线已不是项目最新版，请基于最新版本新建会话。",
      type: "warning",
    });
  if (!pending.value && detail.value?.session.error_message)
    list.push({
      title: truncateText(detail.value.session.error_message, 160),
      type: "error",
    });
  return list;
});
const prompt = ref("");
const activePageId = ref("");
const previewHTML = ref("");
const previewChannel = ref("");
const previewModuleIds = ref<string[]>([]);
const requestPreviewModule = ref<
  (moduleId: string, page: number) => Promise<unknown>
>(async () => {
  throw new Error("预览未加载");
});
const previewError = ref("");
const previewLoading = ref(false);
let timer: ReturnType<typeof setInterval> | undefined;
let previewSequence = 0;
let refreshing = false;
const turnListRef = ref<HTMLDivElement | null>(null);
const followLatest = ref(true);

function onTurnListScroll() {
  const list = turnListRef.value;
  if (!list) return;
  followLatest.value =
    list.scrollHeight - list.scrollTop - list.clientHeight <= 80;
}

async function scrollToLatestTurn() {
  await nextTick();
  const list = turnListRef.value;
  if (list && followLatest.value) list.scrollTop = list.scrollHeight;
}

watch(
  () => ({
    sessionId: detail.value?.session.id,
    turns: detail.value?.turns.map((turn) => [
      turn.id,
      turn.status,
      turn.response,
      turn.error_message,
    ]),
  }),
  (current, previous) => {
    const currentLastId = current.turns?.[current.turns.length - 1]?.[0];
    const previousLastId = previous?.turns?.[previous.turns.length - 1]?.[0];
    if (
      current.sessionId !== previous?.sessionId ||
      currentLastId !== previousLastId
    ) {
      followLatest.value = true;
    }
    void scrollToLatestTurn();
  },
  { flush: "post" },
);

function formatAmount(amount: number) {
  return Number(amount || 0).toFixed(2);
}

function truncateText(value: string, limit: number) {
  return value.length > limit ? `${value.slice(0, limit)}…` : value;
}

const expandedTurns = ref(new Set<number>());

function turnRawText(turn: SiteRefinementTurn) {
  if (turn.status === "failed") {
    const error = turn.error_message || "本轮执行失败";
    if (!turn.response) return error;
    return turn.response.includes(error)
      ? turn.response
      : `${error}\n\n${turn.response}`;
  }
  if (turn.response) return turn.response;
  if (turn.status === "completed")
    return "本轮执行已结束；是否可以确认新版本，以已修改候选页面为准。";
  return "正在检查页面与知识库…";
}

function sanitizeReplyHtml(value: string): string {
  const doc = new DOMParser().parseFromString(value, "text/html");
  const allowed = new Set([
    "p",
    "br",
    "hr",
    "h1",
    "h2",
    "h3",
    "h4",
    "h5",
    "h6",
    "strong",
    "b",
    "em",
    "i",
    "del",
    "s",
    "blockquote",
    "ul",
    "ol",
    "li",
    "pre",
    "code",
    "span",
    "div",
    "table",
    "thead",
    "tbody",
    "tfoot",
    "tr",
    "th",
    "td",
    "a",
  ]);
  const clean = (parent: Element) => {
    for (const node of Array.from(parent.children)) {
      const tag = node.tagName.toLowerCase();
      if (!allowed.has(tag)) {
        node.remove();
        continue;
      }
      const href = (node.getAttribute("href") || "").trim();
      const start = node.getAttribute("start");
      for (const attribute of Array.from(node.attributes))
        node.removeAttribute(attribute.name);
      if (tag === "a" && /^(https?:\/\/|mailto:|tel:)/i.test(href)) {
        node.setAttribute("href", href);
        node.setAttribute("target", "_blank");
        node.setAttribute("rel", "noopener noreferrer");
      }
      if (tag === "ol" && start && /^\d+$/.test(start))
        node.setAttribute("start", start);
      clean(node);
    }
  };
  clean(doc.body);
  return doc.body.innerHTML;
}

function isLongTurn(turn: SiteRefinementTurn) {
  return turnRawText(turn).length > 600;
}

function toggleTurn(id: number) {
  const next = new Set(expandedTurns.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  expandedTurns.value = next;
}

function formatDate(value: string) {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "";
}

function sessionStatus(status: SiteRefinementSession["status"]) {
  return (
    {
      active: "可继续",
      running: "优化中",
      billing_pending: "账务待处理",
      confirming: "保存可重试",
      confirming_running: "保存中",
      cleanup_pending: "清理中",
      stale: "基线过期",
      confirmed: "已确认",
      discarded: "已放弃",
    }[status] || status
  );
}

function historyTagType(
  status: SiteRefinementSession["status"],
): "success" | "warning" | "info" {
  if (status === "active" || status === "confirmed") return "success";
  if (
    ["billing_pending", "stale", "confirming", "cleanup_pending"].includes(
      status,
    )
  )
    return "warning";
  return "info";
}

async function loadHistory() {
  if (
    !Number.isSafeInteger(projectId.value) ||
    projectId.value <= 0 ||
    historyLoading.value
  )
    return;
  historyLoading.value = true;
  try {
    const { data } = await listSiteRefinementSessions(
      projectId.value,
      historyPage.value,
      historyPageSize,
    );
    if (data.code !== 0) throw data;
    history.value = (data.result?.rows as SiteRefinementHistoryItem[]) || [];
    historyTotal.value = Number(data.result?.total || 0);
  } catch (error: any) {
    showToastFail(error?.err_msg || "读取优化会话记录失败");
  } finally {
    historyLoading.value = false;
  }
}

async function openSession(id: number) {
  historyVisible.value = false;
  await router.replace({ query: { session: String(id) } });
}

async function refresh(silent = false) {
  const id = Number(route.query.session);
  if (!id || refreshing) return;
  refreshing = true;
  try {
    const { data } = await getSiteRefinementSession(id);
    if (data.code !== 0) throw data;
    const previous = detail.value;
    const lastTurn = previous?.turns[previous.turns.length - 1];
    if (Number(data.result?.session?.project_id) !== projectId.value)
      throw new Error("会话不属于当前站点项目");
    detail.value = data.result as SiteRefinementDetail;
    if (!detail.value.pages.some((page) => page.page_id === activePageId.value))
      activePageId.value = detail.value.pages[0]?.page_id || "";
    const previousChecksum = previous?.pages.find(
      (page) => page.page_id === activePageId.value,
    )?.content_checksum;
    const currentChecksum = detail.value.pages.find(
      (page) => page.page_id === activePageId.value,
    )?.content_checksum;
    if (
      lastTurn &&
      ["queued", "running"].includes(lastTurn.status) &&
      !pending.value &&
      activePageId.value &&
      previousChecksum === currentChecksum
    ) {
      void loadPreview(activePageId.value, detail.value.session.id);
    }
    if (!silent) {
      const projectResponse = await getSiteProjectDetail(projectId.value);
      if (projectResponse.data.code === 0)
        project.value = projectResponse.data.result as SiteProject;
    }
  } catch (error: any) {
    if (!silent) showToastFail(error?.err_msg || "读取优化会话失败");
  } finally {
    refreshing = false;
  }
}

async function loadProject() {
  if (!Number.isSafeInteger(projectId.value) || projectId.value <= 0) return;
  loading.value = true;
  try {
    const { data } = await getSiteProjectDetail(projectId.value);
    if (data.code !== 0) throw data;
    project.value = data.result as SiteProject;
    await loadHistory();
    await refresh();
  } catch (error: any) {
    showToastFail(error?.err_msg || "读取站点失败");
  } finally {
    loading.value = false;
  }
}

async function startSession() {
  if (!project.value?.current_revision_id || acting.value) return;
  acting.value = true;
  try {
    const { data } = await createSiteRefinementSession(projectId.value);
    if (data.code !== 0) throw data;
    const id = Number(data.result?.session_id);
    if (!id) throw new Error("会话 ID 缺失");
    detail.value = null;
    activePageId.value = "";
    await router.replace({ query: { session: String(id) } });
    await refresh();
  } catch (error: any) {
    showToastFail(error?.err_msg || error?.message || "创建会话失败");
  } finally {
    acting.value = false;
  }
}

async function sendTurn() {
  if (!canSend.value || !detail.value) return;
  acting.value = true;
  const text = prompt.value.trim();
  try {
    const { data } = await createSiteRefinementTurn(
      detail.value.session.id,
      text,
      uuidv4(),
    );
    if (data.code !== 0) throw data;
    prompt.value = "";
    if (detail.value) detail.value.session.error_message = "";
    await refresh();
  } catch (error: any) {
    showToastFail(error?.err_msg || "提交优化指令失败");
  } finally {
    acting.value = false;
  }
}

async function loadPreview(pageId: string, sessionId: number) {
  const sequence = ++previewSequence;
  previewHTML.value = "";
  previewChannel.value = "";
  previewModuleIds.value = [];
  previewError.value = "";
  if (!pageId || !sessionId) return;
  previewLoading.value = true;
  try {
    const { data } = await getSiteRefinementPage(sessionId, pageId);
    if (data.code !== 0) throw data;
    if (sequence === previewSequence) {
      if (!data.result?.channel) throw new Error("预览通道缺失");
      requestPreviewModule.value = async (moduleId, page) => {
        if (
          sequence !== previewSequence ||
          detail.value?.session.id !== sessionId
        )
          throw new Error("预览已切换");
        const { data: response } = await getSiteRefinementPreviewModule(
          sessionId,
          moduleId,
          page,
        );
        if (response.code !== 0 || sequence !== previewSequence)
          throw new Error("读取预览内容失败");
        return response.result;
      };
      previewChannel.value = data.result.channel;
      previewModuleIds.value = data.result.module_ids || [];
      previewHTML.value = data.result.html || "";
    }
  } catch (error: any) {
    if (sequence === previewSequence)
      previewError.value = error?.err_msg || "加载候选页面失败";
  } finally {
    if (sequence === previewSequence) previewLoading.value = false;
  }
}

async function confirm() {
  if (!canConfirm.value || !detail.value) return;
  try {
    await ElMessageBox.confirm(
      "确认后将保存为项目的新版本，但不会自动发布，也不会覆盖编辑器草稿。",
      "确认使用优化结果",
      { type: "warning" },
    );
  } catch {
    return;
  }
  acting.value = true;
  try {
    const { data } = await confirmSiteRefinement(detail.value.session.id);
    if (data.code !== 0) throw data;
    await refresh();
    showToastSuccess("已保存新版本，发布仍需单独操作");
  } catch (error: any) {
    showToastFail(error?.err_msg || "确认优化结果失败，请检查版本和账务状态");
    await refresh();
  } finally {
    acting.value = false;
  }
}

async function settle() {
  if (
    !detail.value ||
    detail.value.session.status !== "billing_pending" ||
    acting.value
  )
    return;
  acting.value = true;
  try {
    const { data } = await settleSiteRefinement(detail.value.session.id);
    if (data.code !== 0) throw data;
    await refresh();
    showToastSuccess("账务状态已更新");
  } catch (error: any) {
    showToastFail(error?.err_msg || "账务恢复失败，请联系管理员核对流水");
  } finally {
    acting.value = false;
  }
}

async function discard() {
  if (!editable.value || pending.value || !detail.value) return;
  try {
    await ElMessageBox.confirm(
      "确认放弃当前会话的所有候选修改？已结算的模型费用不会退回。",
      "放弃候选",
      { type: "warning" },
    );
  } catch {
    return;
  }
  acting.value = true;
  try {
    const { data } = await discardSiteRefinement(detail.value.session.id);
    if (data.code !== 0) throw data;
    await refresh();
    showToastSuccess("已放弃候选修改");
  } catch (error: any) {
    showToastFail(error?.err_msg || "放弃会话失败");
  } finally {
    acting.value = false;
  }
}

watch([activePageId, () => detail.value?.session.id], ([pageId, sessionId]) => {
  if (pageId && sessionId) loadPreview(String(pageId), Number(sessionId));
  else {
    previewSequence++;
    previewHTML.value = "";
    previewChannel.value = "";
  }
});
watch(
  () =>
    detail.value?.pages.find((page) => page.page_id === activePageId.value)
      ?.content_checksum,
  (checksum, previous) => {
    if (
      previous !== undefined &&
      checksum !== previous &&
      activePageId.value &&
      detail.value?.session.id
    ) {
      void loadPreview(activePageId.value, detail.value.session.id);
    }
  },
);
watch(
  () => route.query.session,
  () => {
    detail.value = null;
    loadProject();
  },
);
onMounted(() => {
  loadProject();
  timer = setInterval(() => {
    if (
      detail.value &&
      (pending.value ||
        [
          "billing_pending",
          "confirming",
          "confirming_running",
          "cleanup_pending",
        ].includes(detail.value.session.status))
    )
      refresh(true);
  }, 2500);
});
onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
  previewSequence++;
});
</script>

<style lang="scss" scoped>
.refinement-workspace {
  display: flex;
  height: 100%;
  flex-direction: column;
  padding: 14px 16px 20px;
  overflow: hidden;

  .refinement-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
    padding: 9px 14px;
    border-radius: 14px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);

    .bar-title {
      display: flex;
      min-width: 0;
      align-items: center;
      gap: 10px;

      h2 {
        margin: 0;
        color: var(--el-text-color-primary);
        font-size: 16px;
        font-weight: 700;
        white-space: nowrap;
      }

      .bar-sub {
        overflow: hidden;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }

    .bar-ops {
      display: flex;
      min-width: 0;
      flex-wrap: wrap;
      align-items: center;
      justify-content: flex-end;
      gap: 8px;

      .bar-usage {
        color: var(--el-text-color-secondary);
        font-size: 12px;
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
      }
    }
  }

  .refinement-stage {
    display: flex;
    min-height: 0;
    flex: 1;
    flex-direction: column;
    margin-top: 14px;
    padding: 16px;
    border-radius: 16px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04);

    .stage-notices {
      display: flex;
      flex-direction: column;
      gap: 8px;
      margin-bottom: 12px;

      :deep(.el-alert) {
        border-radius: 10px;
      }
    }

    .stage-columns {
      display: grid;
      min-height: 0;
      flex: 1;
      grid-template-columns: minmax(320px, 0.92fr) minmax(360px, 1.08fr);
      grid-template-rows: minmax(0, 1fr);
      gap: 18px;
    }

    .stage-empty {
      display: flex;
      flex: 1;
      align-items: center;
      justify-content: center;
    }
  }

  .chat-pane {
    display: flex;
    min-height: 0;
    flex-direction: column;

    .turn-list {
      flex: 1;
      min-height: 0;
      overflow-y: auto;
      padding: 4px 6px;

      .turn {
        display: flex;
        flex-direction: column;
        gap: 9px;
        margin-bottom: 18px;
      }

      .turn-time {
        align-self: center;
        margin: 4px 0 6px;
        color: var(--el-text-color-placeholder);
        font-size: 12px;
        line-height: 1.5;
        font-variant-numeric: tabular-nums;
      }

      .msg {
        max-width: 88%;
        padding: 10px 14px;
        border-radius: 12px;
        font-size: 13px;
        line-height: 1.65;
        overflow-wrap: anywhere;
        white-space: pre-wrap;

        .who {
          display: flex;
          align-items: center;
          gap: 6px;
          margin-bottom: 4px;
          color: var(--el-text-color-secondary);
          font-size: 11px;
        }

        .processing-tag {
          display: inline-flex;
          align-items: center;
          padding: 2px 8px;
          border-radius: 4px;
          background: var(--el-color-primary-light-9);
          color: var(--el-color-primary);
          font-size: 11px;
          line-height: 1.5;
          white-space: nowrap;
        }

        .msg-body {
          display: block;
          min-width: 0;
          white-space: normal;

          &.collapsed {
            max-height: 18em;
            overflow: hidden;
          }

          :deep(.md-editor) {
            background: transparent;
            color: var(--el-text-color-primary);
            --md-bk-color: transparent;
            --md-color: var(--el-text-color-primary);
            --md-border-color: var(--el-border-color-lighter);
          }
          :deep(.md-editor-preview-wrapper) {
            padding: 0;
          }
          :deep(.md-editor-preview) {
            color: inherit;
            font-size: 13px;
            line-height: 1.65;
            overflow-wrap: anywhere;
          }
          :deep(.md-editor-preview p) {
            margin: 0.6em 0;
            white-space: pre-line;
          }
          :deep(.md-editor-preview > :first-child) {
            margin-top: 0;
          }
          :deep(.md-editor-preview > :last-child) {
            margin-bottom: 0;
          }
          :deep(.md-editor-preview ul),
          :deep(.md-editor-preview ol) {
            padding-left: 1.8em;
          }
          :deep(.md-editor-preview li) {
            margin: 0.3em 0;
          }
          :deep(.md-editor-preview pre) {
            max-width: 100%;
            overflow-x: auto;
            background: var(--el-fill-color);
          }
          :deep(.md-editor-preview code) {
            background: var(--el-fill-color);
            color: inherit;
          }
          :deep(.md-editor-preview pre code) {
            white-space: pre;
          }
          :deep(.md-editor-preview table) {
            display: block;
            max-width: 100%;
            overflow-x: auto;
          }
          :deep(.md-editor-preview a) {
            color: var(--el-color-primary);
          }
        }

        .msg-toggle {
          margin-top: 6px;
          padding: 0;
          border: none;
          background: none;
          color: var(--el-color-primary);
          font-size: 12px;
          line-height: 1.4;
          cursor: pointer;
        }

        &.user {
          align-self: flex-end;
          background: var(--el-color-primary-light-9);
        }

        &.agent {
          align-self: flex-start;
          background: var(--el-fill-color-light);
        }
      }
    }

    .composer {
      padding: 12px 6px 0;
      border-top: 1px solid var(--el-border-color-lighter);

      .composer-bottom {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 8px;
        margin-top: 10px;

        span {
          color: var(--el-text-color-placeholder);
          font-size: 11px;
        }
      }
    }
  }

  .preview-pane {
    display: flex;
    min-height: 0;
    flex-direction: column;

    .page-tabs {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
      padding-bottom: 12px;

      .page-tab {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        padding: 5px 12px;
        border: none;
        border-radius: 999px;
        background: var(--el-fill-color-light);
        color: var(--el-text-color-regular);
        font-size: 12px;
        cursor: pointer;
        transition:
          background-color 0.2s,
          color 0.2s;

        &:hover {
          background: var(--el-fill-color);
        }

        &.active {
          background: var(--el-color-primary);
          color: #fff;
        }

        .change-dot {
          width: 6px;
          height: 6px;
          border-radius: 50%;
          background: currentColor;
          opacity: 0.85;
        }
      }
    }

    .preview-content {
      display: flex;
      min-height: 320px;
      flex: 1;
      flex-direction: column;
      overflow: hidden;
      border: 1px solid var(--el-border-color-lighter);
      border-radius: 12px;

      iframe {
        display: block;
        width: 100%;
        flex: 1;
        min-height: 320px;
        border: 0;
        background: #fff;
      }

      :deep(.el-empty) {
        margin: auto;
      }
    }

    .preview-note {
      margin: 0;
      padding: 10px 2px 0;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      line-height: 1.6;
    }
  }
}

.history-home {
  width: min(1120px, 100%);
  flex: 1;
  min-height: 0;
  margin: 0 auto;
  padding: 14px 8px 24px;
  overflow-y: auto;
}
.history-heading {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  .section-kicker {
    color: var(--el-color-primary);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.12em;
  }
  h3 {
    margin: 5px 0 7px;
    color: var(--el-text-color-primary);
    font-size: 22px;
    font-weight: 700;
  }
  p {
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    line-height: 1.5;
  }
  .history-count {
    color: var(--el-text-color-placeholder);
    font-size: 12px;
    white-space: nowrap;
  }
}
.history-list {
  display: grid;
  align-content: start;
  gap: 14px;
  min-height: 80px;
  margin-bottom: 20px;
}
.history-home .history-list {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.history-list :deep(.el-empty) {
  grid-column: 1 / -1;
}
.history-item {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 10px;
  width: 100%;
  padding: 19px 20px 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.2s,
    box-shadow 0.2s;
  &:hover {
    border-color: var(--el-color-primary-light-5);
    box-shadow: var(--el-box-shadow-light);
  }
  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
  .history-item-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .history-item-title {
    color: var(--el-text-color-primary);
    font-size: 15px;
    font-weight: 600;
  }
  .history-item-title strong {
    color: var(--el-color-primary);
    font-weight: 700;
  }
  .history-item-date {
    color: var(--el-text-color-placeholder);
    font-size: 12px;
  }
  .history-item-bottom {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 16px;
    padding-top: 13px;
    border-top: 1px solid var(--el-border-color-extra-light);
  }
  .history-item-bottom b {
    color: var(--el-text-color-regular);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .history-item-action {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 600;
  }
}
@media (max-width: 760px) {
  .history-home .history-list {
    grid-template-columns: 1fr;
  }
  .history-heading {
    align-items: start;
    flex-direction: column;
  }
}

@media (max-width: 980px) {
  .refinement-stage .stage-columns {
    grid-template-columns: 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
  }

  .chat-pane .turn-list {
    max-height: none;
  }
}
</style>
