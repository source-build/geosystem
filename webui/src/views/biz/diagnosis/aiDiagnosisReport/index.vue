<template>
  <div class="report-page">
    <div class="report-bar">
      <div class="report-bar-left">
        <el-input
          size="small"
          v-model="queryParams.name"
          placeholder="搜索品牌"
          clearable
          style="width: 180px"
          @clear="queryListData()"
          @keyup.enter="queryListData()"
        >
          <template #prefix
            ><el-icon><Search /></el-icon
          ></template>
        </el-input>
        <el-select
          size="small"
          v-model="queryParams.status"
          placeholder="状态"
          clearable
          style="width: 130px"
          @change="queryListData()"
        >
          <el-option label="已提交" :value="1" />
          <el-option label="服务端排队中" :value="2" />
          <el-option label="客户端排队中" :value="3" />
          <el-option label="任务处理中" :value="4" />
          <el-option label="已取消" :value="5" />
          <el-option label="服务异常" :value="6" />
          <el-option label="处理完成" :value="7" />
          <el-option label="生成诊断报告中" :value="9" />
        </el-select>
        <el-button size="small" type="primary" @click="queryListData()"
          >查询</el-button
        >
        <div
          v-if="isTenantAdmin"
          class="report-scope"
          role="group"
          aria-label="报告查看范围"
        >
          <button
            type="button"
            :class="{ active: !ownOnly }"
            :aria-pressed="!ownOnly"
            @click="setReportScope(false)"
            >全部诊断</button
          >
          <button
            type="button"
            :class="{ active: ownOnly }"
            :aria-pressed="ownOnly"
            @click="setReportScope(true)"
            >只看自己发起的</button
          >
        </div>
      </div>
      <span class="report-bar-count" v-if="dataListTotal"
        >共 {{ dataListTotal }} 条</span
      >
    </div>

    <div class="report-main">
      <el-table
        :data="dataList"
        v-loading="loading"
        height="100%"
        row-key="id"
        :expand-row-keys="validExpandedIds"
        @expand-change="handleExpandChange"
        :row-class-name="tableRowClass"
        style="width: 100%"
        :cell-style="{ padding: '8px 0' }"
        :header-cell-style="{ padding: '6px 0' }"
        size="small"
      >
        <el-table-column type="expand" label="洞察" width="60" fixed="left">
          <template #default="{ row }">
            <div class="expand-wrap" v-if="row.report?.executive_summary">
              <div
                class="expand-section"
                v-if="row.report.executive_summary.overall_position"
              >
                <span class="expand-label">总评</span>
                <span class="expand-text">{{
                  row.report.executive_summary.overall_position
                }}</span>
              </div>
              <div
                class="expand-section"
                v-if="row.report.executive_summary.key_findings?.length"
              >
                <span class="expand-label">关键发现</span>
                <div class="expand-tags">
                  <span
                    class="expand-tag"
                    v-for="(f, i) in row.report.executive_summary.key_findings"
                    :key="i"
                    >{{ f }}</span
                  >
                </div>
              </div>
              <div
                class="expand-section"
                v-if="row.report.executive_summary.priority_focus?.length"
              >
                <span class="expand-label">优先方向</span>
                <div
                  class="expand-tags"
                  :class="{
                    'expand-tags--locked': row.diagnose_result_options == 1,
                  }"
                >
                  <span
                    class="expand-tag expand-tag--primary"
                    v-for="(f, i) in row.report.executive_summary
                      .priority_focus"
                    :key="i"
                    >{{ f }}</span
                  >
                </div>
              </div>
              <div
                class="expand-section"
                v-if="hasDirectQuestionSummary(row.report)"
              >
                <span class="expand-label">品牌直问</span>
                <div class="expand-tags">
                  <span
                    class="expand-tag expand-tag--success"
                    v-if="row.report.direct_question_analysis.positive_count"
                    >正面 x{{
                      row.report.direct_question_analysis.positive_count
                    }}</span
                  >
                  <span
                    class="expand-tag expand-tag--warning"
                    v-if="row.report.direct_question_analysis.neutral_count"
                    >中性 x{{
                      row.report.direct_question_analysis.neutral_count
                    }}</span
                  >
                  <span
                    class="expand-tag expand-tag--danger"
                    v-if="row.report.direct_question_analysis.negative_count"
                    >负面 x{{
                      row.report.direct_question_analysis.negative_count
                    }}</span
                  >
                </div>
              </div>
            </div>
            <div class="expand-wrap" v-else>
              <span class="expand-empty">暂无AI洞察数据</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="品牌与任务" min-width="260">
          <template #default="{ row }">
            <div class="cell-brand">
              <div class="brand-title-row"
                ><button
                  type="button"
                  class="brand-report-link"
                  :aria-label="`查看${row.name}的诊断详情`"
                  @click.stop="handleViewReport(row)"
                  >{{ row.name }}</button
                >
                <span class="brand-status" :class="getStatusClass(row)">
                  <i v-if="isInProgress(row)" class="status-pulse"></i>
                  {{ getStatusText(row) }}
                </span>
              </div>
              <span v-if="row.city_name" class="brand-city"
                >诊断城市：{{ row.city_name }}</span
              >
              <div
                v-if="row.status === 6 && row.exception_reason"
                class="brand-error"
                >失败原因：{{ row.exception_reason }}</div
              >
              <div
                class="brand-progress"
                v-if="[4, 9].includes(row.status) && getProgressTotal(row)"
              >
                <span class="brand-progress-track"
                  ><span
                    class="brand-progress-fill"
                    :style="{ width: getDisplayPercent(row) + '%' }"
                  ></span
                ></span>
                <span class="brand-progress-text"
                  >{{ getDisplayPercent(row) }}%</span
                >
              </div>
              <div
                class="brand-keywords"
                v-if="row.report?.industry_keywords?.length"
              >
                <span
                  class="brand-keyword"
                  v-for="(kw, i) in row.report.industry_keywords"
                  :key="i"
                  >{{ kw }}</span
                >
              </div>
              <div class="list-task-time"
                ><span>发起 {{ formatTime(row.submit_time) }}</span
                ><span v-if="getTaskDuration(row)"
                  >耗时 {{ getTaskDuration(row) }}</span
                ></div
              >
              <el-tooltip
                v-if="row.task_start_time || row.finish_time"
                placement="top"
                ><template #content
                  ><div v-if="row.task_start_time"
                    >开始：{{ formatTime(row.task_start_time) }}</div
                  ><div v-if="row.finish_time"
                    >结束：{{ formatTime(row.finish_time) }}</div
                  ></template
                ><span class="list-time-detail" tabindex="0"
                  >查看执行时间</span
                ></el-tooltip
              >
            </div>
          </template>
        </el-table-column>

        <el-table-column
          v-if="isTenantAdmin"
          label="发起人"
          width="140"
          align="center"
        >
          <template #default="{ row }">
            <span v-if="isOwnReport(row)" class="initiator-self">我</span>
            <el-tooltip
              v-else-if="row.initiator?.platform_id?.startsWith('3')"
              :content="`用户 ID：${row.user_id}`"
              placement="top"
              :show-after="300"
            >
              <button
                type="button"
                class="initiator-link"
                @click.stop="openInitiator(row)"
              >
                <span>{{
                  row.initiator?.nick_name || `用户 ${row.user_id}`
                }}</span>
              </button>
            </el-tooltip>
            <span v-else class="initiator-fallback">{{
              row.initiator?.nick_name || `用户 ${row.user_id}`
            }}</span>
          </template>
        </el-table-column>

        <el-table-column label="诊断结果" width="310">
          <template #default="{ row }">
            <div v-if="row.report" class="list-result">
              <div class="list-mention"
                ><span>品牌提及率</span
                ><strong
                  :class="
                    'result-' + mentionLevel(row.report.brand_mention_rate || 0)
                  "
                  >{{ row.report.brand_mention_rate ?? "—"
                  }}<small v-if="row.report.brand_mention_rate != null"
                    >%</small
                  ></strong
                ></div
              >
              <div class="list-result-grid">
                <div
                  ><span>有效回答</span
                  ><b
                    >{{ row.report.total_answers ?? "—" }}<small> 条</small></b
                  ></div
                >
                <div
                  ><span>平均排位</span
                  ><b
                    :class="{
                      'rank-unavailable': !(row.report.brand_avg_position > 0),
                    }"
                    >{{
                      row.report.brand_avg_position > 0
                        ? row.report.brand_avg_position
                        : "暂无排位"
                    }}</b
                  ></div
                >
                <div
                  ><span>排位第一</span
                  ><b
                    >{{ row.report.brand_first_count ?? 0
                    }}<small> 次</small></b
                  ></div
                >
                <div
                  ><span>排位前三</span
                  ><b
                    >{{ row.report.brand_top3_count ?? 0 }}<small> 次</small></b
                  ></div
                >
              </div>
              <div v-if="row.report.context_distribution" class="list-context"
                ><span
                  >重点 {{ row.report.context_distribution.focus || 0 }}</span
                ><span
                  >一般 {{ row.report.context_distribution.normal || 0 }}</span
                ><span
                  >顺带 {{ row.report.context_distribution.brief || 0 }}</span
                ><span class="context-negative"
                  >负面
                  {{ row.report.context_distribution.negative || 0 }}</span
                ><span
                  >未提及
                  {{ row.report.context_distribution.not_mentioned || 0 }}</span
                ></div
              >
            </div>
            <span v-else class="value-empty">{{
              isInProgress(row) ? "诊断进行中" : "暂无结果"
            }}</span>
          </template>
        </el-table-column>

        <el-table-column label="各平台表现" min-width="550">
          <template #default="{ row }">
            <div
              v-if="!row.report && isInProgress(row)"
              class="platform-loading"
            >
              <i class="platform-spin"></i>
              <span>{{ getProcessingTitle(row) }}</span>
            </div>
            <span
              v-else-if="!row.report && row.status === 6"
              class="other-reason"
              >失败</span
            >
            <span v-else-if="!row.report" class="value-empty">--</span>
            <div v-else-if="row.report.answers?.length" class="platform-list">
              <div
                class="platform-row"
                v-for="pf in row.report.platform_summary"
                :key="pf.platform"
              >
                <img
                  v-if="getPlatformIcon(pf.platform)"
                  :src="getPlatformIcon(pf.platform)"
                  class="platform-icon"
                />
                <span class="platform-letter" v-else>{{
                  pf.platform.charAt(0).toUpperCase()
                }}</span>
                <span class="platform-name">{{
                  getPlatformLabel(pf.platform)
                }}</span>
                <span class="platform-answers">
                  <template
                    v-for="a in getPlatformAnswers(
                      row.report.answers,
                      pf.platform,
                    )"
                    :key="a.sequence"
                  >
                    <el-tooltip
                      v-if="a.mentioned"
                      :content="
                        a.angle +
                        ' · ' +
                        getContextLabel(a.mention_context_type)
                      "
                      placement="top"
                      :show-after="300"
                    >
                      <el-icon class="answer-icon answer-yes"
                        ><CircleCheckFilled
                      /></el-icon>
                    </el-tooltip>
                    <el-tooltip
                      v-else
                      :content="a.angle + '：未提及'"
                      placement="top"
                      :show-after="300"
                    >
                      <el-icon class="answer-icon answer-no"
                        ><CircleCloseFilled
                      /></el-icon>
                    </el-tooltip>
                  </template>
                </span>
                <span
                  class="platform-search-tag"
                  v-if="hasPlatformSearch(row.report.answers, pf.platform)"
                  >联网</span
                >
                <span
                  class="platform-percent"
                  :class="rateClass(pf.mention_rate)"
                  >{{ pf.mention_rate }}%</span
                >
                <span class="platform-bar"
                  ><span
                    class="platform-bar-fill"
                    :class="rateBarClass(pf.mention_rate)"
                    :style="{ width: Math.min(pf.mention_rate, 100) + '%' }"
                  ></span
                ></span>
                <span class="platform-meta"
                  >位<strong>{{ pf.avg_position || 0 }}</strong> 提<strong>{{
                    pf.mentioned_count || 0
                  }}</strong
                  >/<strong>{{ pf.total || 0 }}</strong></span
                >
                <span
                  class="platform-compete"
                  v-if="pf.top_competitors?.length"
                >
                  <span>竟:</span>
                  <span
                    class="platform-compete-tag"
                    v-for="c in pf.top_competitors.slice(0, 2)"
                    :key="c"
                    >{{ c }}</span
                  >
                </span>
              </div>
              <div
                class="platform-row platform-row--failed"
                v-for="fp in row.report.failedPlatforms"
                :key="'fail-' + fp.name"
              >
                <img
                  v-if="getPlatformIcon(fp.name)"
                  :src="getPlatformIcon(fp.name)"
                  class="platform-icon platform-icon--failed"
                />
                <span class="platform-letter platform-icon--failed" v-else>{{
                  fp.name.charAt(0).toUpperCase()
                }}</span>
                <span class="platform-name platform-name--failed">{{
                  getPlatformLabel(fp.name)
                }}</span>
                <span class="platform-error">分析失败：{{ fp.reason }}</span>
              </div>
            </div>
            <div v-else class="platform-list">
              <div
                class="platform-row"
                v-for="pf in row.report.platform_summary"
                :key="pf.platform"
              >
                <img
                  v-if="getPlatformIcon(pf.platform)"
                  :src="getPlatformIcon(pf.platform)"
                  class="platform-icon"
                />
                <span class="platform-letter" v-else>{{
                  pf.platform.charAt(0).toUpperCase()
                }}</span>
                <span class="platform-name">{{
                  getPlatformLabel(pf.platform)
                }}</span>
                <span
                  class="platform-percent"
                  :class="rateClass(pf.mention_rate)"
                  >{{ pf.mention_rate }}%</span
                >
                <span class="platform-bar"
                  ><span
                    class="platform-bar-fill"
                    :class="rateBarClass(pf.mention_rate)"
                    :style="{ width: Math.min(pf.mention_rate, 100) + '%' }"
                  ></span
                ></span>
                <span class="platform-meta"
                  >位<strong>{{ pf.avg_position }}</strong> 提<strong>{{
                    pf.mentioned_count
                  }}</strong
                  >/<strong>{{ pf.total }}</strong></span
                >
                <span
                  class="platform-compete"
                  v-if="pf.top_competitors?.length"
                >
                  <span
                    class="platform-compete-tag"
                    v-for="c in pf.top_competitors.slice(0, 2)"
                    :key="c"
                    >{{ c }}</span
                  >
                </span>
              </div>
              <div
                class="platform-row platform-row--failed"
                v-for="fp in row.report.failedPlatforms"
                :key="'fail-' + fp.name"
              >
                <img
                  v-if="getPlatformIcon(fp.name)"
                  :src="getPlatformIcon(fp.name)"
                  class="platform-icon platform-icon--failed"
                />
                <span class="platform-letter platform-icon--failed" v-else>{{
                  fp.name.charAt(0).toUpperCase()
                }}</span>
                <span class="platform-name platform-name--failed">{{
                  getPlatformLabel(fp.name)
                }}</span>
                <span class="platform-error">分析失败：{{ fp.reason }}</span>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="AI 总评" min-width="270">
          <template #default="{ row }">
            <div
              class="summary-card"
              v-if="row.report?.executive_summary?.overall_position"
            >
              <span class="summary-badge">AI</span>
              <div class="summary-body">
                <span class="summary-text">{{
                  row.report.executive_summary.overall_position
                }}</span>
                <div
                  class="summary-extras"
                  v-if="row.report.executive_summary.key_findings?.length"
                >
                  <el-tooltip
                    v-for="(
                      f, i
                    ) in row.report.executive_summary.key_findings.slice(0, 2)"
                    :key="i"
                    :content="f"
                    placement="top"
                    effect="dark"
                    :show-after="300"
                  >
                    <span class="summary-extra">{{ f }}</span>
                  </el-tooltip>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="170" align="center" fixed="right">
          <template #default="{ row }">
            <div class="list-opt-state"
              ><span
                v-if="row.latest_optimize_report"
                :class="['opt-status', `opt-status--${optimizeStatusKey(row)}`]"
                >{{ optimizeStatusText(row) }}</span
              ><span v-else class="value-hint">优化方案未生成</span></div
            >
            <div class="action-col">
              <el-button
                v-if="canViewReport(row)"
                type="primary"
                link
                size="small"
                @click.stop="handleViewReport(row)"
                >详情</el-button
              >
              <el-button
                v-if="row.latest_optimize_report"
                type="warning"
                link
                size="small"
                @click.stop="handleViewOptimizeReport(row)"
              >
                优化方案
              </el-button>
              <el-button
                v-if="canRediagnose(row) && isOwnReport(row)"
                type="info"
                link
                size="small"
                :loading="rediagnoseLoadingId === row.id"
                :disabled="
                  rediagnoseLoadingId !== null && rediagnoseLoadingId !== row.id
                "
                @click.stop="openRediagnoseDialog(row)"
              >
                重新诊断
              </el-button>
              <el-button
                v-if="isInProgress(row)"
                v-permission="'adminCancel'"
                type="danger"
                link
                size="small"
                @click.stop="openAdminCancelDialog(row)"
              >
                取消任务
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <div class="report-pagination">
      <el-pagination
        v-model:current-page="queryParams.page"
        v-model:page-size="queryParams.page_size"
        :page-sizes="[10, 20, 30, 50]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="dataListTotal"
        @size-change="queryListData(false)"
        @current-change="queryListData(false)"
        size="small"
      />
    </div>

    <DiagnosisConfirmDialog
      v-model="rediagnoseShow"
      :data="rediagnoseConfirmData"
      :loading="rediagnoseSubmitLoading"
      notice="将按原任务参数和当前定价创建新的诊断任务，原报告不会被覆盖。"
      @confirm="submitRediagnose"
    />

    <el-dialog v-model="adminCancelVisible" width="440px" append-to-body>
      <template #header>
        <div class="admin-cancel-head">
          <h4>取消诊断任务</h4>
          <p
            >取消后任务不可恢复{{
              adminCancelRow ? `：${adminCancelRow.name}` : ""
            }}</p
          >
        </div>
      </template>
      <div class="admin-cancel-body">
        <div class="admin-cancel-field">
          <span class="admin-cancel-label">算力处理</span>
          <el-radio-group v-model="adminCancelRefund">
            <el-radio :value="false">不退还算力</el-radio>
            <el-radio :value="true">退还预扣算力</el-radio>
          </el-radio-group>
        </div>
        <div class="admin-cancel-field">
          <span class="admin-cancel-label">取消原因</span>
          <el-input
            v-model="adminCancelReason"
            size="small"
            maxlength="100"
            show-word-limit
            placeholder="选填，如：采集超时作废"
          />
        </div>
      </div>
      <template #footer>
        <el-button size="small" @click="adminCancelVisible = false"
          >再想想</el-button
        >
        <el-button
          size="small"
          type="danger"
          :loading="adminCancelLoading"
          @click="submitAdminCancel"
          >确认取消</el-button
        >
      </template>
    </el-dialog>

    <el-dialog
      v-model="optimizeSelectVisible"
      width="560px"
      append-to-body
      class="opt-select-dialog"
    >
      <template #header>
        <div class="opt-select-head">
          <h4>选择优化方案</h4>
          <p
            >该诊断共有
            {{ optimizeSelectList.length }} 份方案，选择要查看的一份</p
          >
        </div>
      </template>
      <div class="opt-select-list">
        <div
          v-for="item in optimizeSelectList"
          :key="item.id"
          :class="[
            'opt-select-item',
            { 'is-active': optimizeSelectedId === item.id },
          ]"
          @click="optimizeSelectedId = item.id"
        >
          <span class="opt-select-radio"><i></i></span>
          <div class="opt-select-main">
            <div class="opt-select-title">
              <b>方案 #{{ item.id }}</b>
              <span
                v-if="item.id === optimizeLatestId"
                class="opt-select-latest"
                >最新</span
              >
              <span
                :class="[
                  'opt-status',
                  `opt-status--${optimizeStatusKey({ latest_optimize_report: item })}`,
                ]"
              >
                <i
                  v-if="[1, 2].includes(Number(item.status))"
                  class="status-pulse"
                ></i>
                {{ optimizeStatusText({ latest_optimize_report: item }) }}
              </span>
              <span class="opt-select-power" v-if="item.power != null"
                >{{ item.power }} 算力</span
              >
            </div>
            <p v-if="optimizeItemSummary(item)" class="opt-select-summary">{{
              optimizeItemSummary(item)
            }}</p>
            <div
              v-if="Number(item.status) === 4 && item.failure_reason"
              class="opt-select-fail"
            >
              <el-icon><CircleCloseFilled /></el-icon>{{ item.failure_reason }}
            </div>
            <div
              v-else-if="[1, 2].includes(Number(item.status))"
              class="opt-select-progress"
            >
              <el-progress
                :percentage="Number(item.generation_progress) || 0"
                :show-text="false"
                :stroke-width="5"
              />
              <span>{{ Number(item.generation_progress) || 0 }}%</span>
            </div>
            <div class="opt-select-time">
              <span>创建 {{ formatOptimizeTime(item.created_at) }}</span>
              <span v-if="item.generated_at"
                >生成于 {{ formatOptimizeTime(item.generated_at) }}</span
              >
              <span v-else-if="item.failed_at"
                >失败于 {{ formatOptimizeTime(item.failed_at) }}</span
              >
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button size="small" @click="optimizeSelectVisible = false"
          >取消</el-button
        >
        <el-button
          size="small"
          type="primary"
          :disabled="!optimizeSelectedId"
          @click="confirmOptimizeSelect"
          >查看方案</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="aiDiagnosisReport">
import dayjs from "dayjs";
import { ElMessageBox } from "element-plus";
import {
  showToastOk,
  showToastFail,
  showLoading,
  hideLoading,
} from "@/components/f-toast";
import {
  adminCancelDiagnoseTask,
  createAIDiagnoseTask,
  getDiagnoseReportDetail,
  getDiagnoseReportList,
  getDiagnoseOptimizeReportList,
  queryTenantPricingInfo,
  unlockDiagnoseOptimizeReport,
} from "@/api/biz/diagnosis";
import bus from "@/utils/bus";
import { getLocalStoreUserInfo } from "@/utils/auth";
import DiagnosisConfirmDialog from "../components/DiagnosisConfirmDialog.vue";

interface DiagnosisTaskParams {
  name: string;
  industry_keywords: string[];
  ai_platforms: string[];
  diagnose_result_options: 1 | 2;
  city_code?: number;
  city_name?: string;
}

const router = useRouter();
const currentUserInfo = getLocalStoreUserInfo();
const isTenantAdmin = String(currentUserInfo?.roles || "")
  .split(",")
  .some((role) => ["tenant", "superTenant"].includes(role.trim()));
const isOwnReport = (row: any) =>
  Number(row.user_id) === Number(currentUserInfo?.id);
const ownOnly = ref(false);

function setReportScope(value: boolean) {
  if (ownOnly.value === value) return;
  ownOnly.value = value;
  queryListData();
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const expandedReportIds = ref<Array<string | number>>([]);
const canExpandReport = (row: any) => Number(row.status) === 7;
const validExpandedIds = computed(() =>
  dataList.value
    .filter(
      (row) => canExpandReport(row) && expandedReportIds.value.includes(row.id),
    )
    .map((row) => row.id),
);
function handleExpandChange(_row: any, expandedRows: any[]) {
  expandedReportIds.value = expandedRows
    .filter(canExpandReport)
    .map((row) => row.id);
}

const dataListTotal = ref(0);
const queryParams = ref({
  page: 1,
  page_size: 10,
  name: "",
  status: "" as number | "",
});
const rediagnoseShow = ref(false);
const rediagnoseLoadingId = ref<number | null>(null);
const rediagnoseSubmitLoading = ref(false);
const rediagnoseParams = ref<DiagnosisTaskParams | null>(null);
const rediagnoseConfirmData = ref({
  brandName: "",
  cityName: null as string | null,
  industryKeywords: [] as string[],
  platformLabels: [] as string[],
  reportOptionLabel: "",
  price: 0,
});

const platformMap: Record<string, { label: string; icon: string }> = {
  deepseek: {
    label: "DeepSeek",
    icon: new URL("@/assets/imgs/ai/deepseek.png", import.meta.url).href,
  },
  doubao: {
    label: "豆包",
    icon: new URL("@/assets/imgs/ai/doubao.png", import.meta.url).href,
  },
  glm: {
    label: "智谱清言",
    icon: new URL("@/assets/imgs/ai/glm.png", import.meta.url).href,
  },
  kimi: {
    label: "KIMI",
    icon: new URL("@/assets/imgs/ai/kimi.png", import.meta.url).href,
  },
  qianwen: {
    label: "通义千问",
    icon: new URL("@/assets/imgs/ai/qianwen.png", import.meta.url).href,
  },
  yiyan: {
    label: "文心一言",
    icon: new URL("@/assets/imgs/ai/yiyan.png", import.meta.url).href,
  },
  yuanbao: {
    label: "腾讯元宝",
    icon: new URL("@/assets/imgs/ai/yuanbao.png", import.meta.url).href,
  },
  nano: {
    label: "纳米AI",
    icon: new URL("@/assets/imgs/ai/nano.png", import.meta.url).href,
  },
  chatgpt: { label: "ChatGPT", icon: "" },
  gemini: { label: "Gemini", icon: "" },
  perplexity: { label: "Perplexity", icon: "" },
};

const IN_PROGRESS = [1, 2, 3, 4, 9];
const TERMINAL_STATUSES = [5, 6, 7];

const statusTextMap: Record<string, string> = {
  "7_completed": "完成",
  "7_failed": "失败",
  "9": "诊断报告生成中",
  "4": "分析中",
  "5": "已取消",
  "6": "失败",
};

const statusClassMap: Record<string, string> = {
  "7_completed": "status-success",
  "7_failed": "status-error",
  "4": "status-running",
  "9": "status-running",
  "5": "status-dim",
  "6": "status-dim",
};

const processingTitleMap: Record<number, string> = {
  1: "等待处理",
  2: "排队中",
  3: "排队中",
  4: "AI问答中",
  9: "生成报告",
};

const getPlatformIcon = computed(
  () => (n: string) => platformMap[n]?.icon || "",
);

const getPlatformLabel = computed(
  () => (n: string) => platformMap[n]?.label || n,
);

const isInProgress = computed(
  () => (item: any) => IN_PROGRESS.includes(item.status),
);

const canViewReport = computed(
  () => (item: any) => ["completed", "failed"].includes(item.report?.status),
);

const canRediagnose = computed(
  () => (item: any) => TERMINAL_STATUSES.includes(item.status),
);

const formatTime = computed(
  () => (t: string) => (t ? dayjs(t).format("YYYY-MM-DD HH:mm") : "--"),
);

const formatDuration = (seconds: number) => {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainingSeconds = seconds % 60;
  if (hours) return `${hours}小时${minutes}分`;
  if (minutes)
    return remainingSeconds
      ? `${minutes}分${remainingSeconds}秒`
      : `${minutes}分钟`;
  return `${remainingSeconds}秒`;
};

const getTaskDuration = (row: any) => {
  if (!row.submit_time || !row.finish_time) return "";
  const seconds = dayjs(row.finish_time).diff(dayjs(row.submit_time), "second");
  return Number.isFinite(seconds) && seconds >= 0
    ? formatDuration(seconds)
    : "";
};

const getStatusText = computed(() => (item: any) => {
  if (item.status === 7)
    return statusTextMap[`7_${item.report?.status}`] || "完成";
  return statusTextMap[String(item.status)] || "排队中";
});

const getStatusClass = computed(() => (item: any) => {
  if (item.status === 7)
    return statusClassMap[`7_${item.report?.status}`] || "status-success";
  return statusClassMap[String(item.status)] || "status-wait";
});

const getProcessingTitle = computed(
  () => (item: any) => processingTitleMap[item.status] || "处理中",
);

const rateClass = computed(
  () => (r: number) =>
    r >= 80 ? "rate-high" : r >= 50 ? "rate-medium" : "rate-low",
);

const rateBarClass = computed(
  () => (r: number) =>
    r >= 80 ? "bar-high" : r >= 50 ? "bar-medium" : "bar-low",
);

const mentionLevel = computed(() => (rate: number) => {
  if (rate >= 50) return "high";
  if (rate >= 10) return "medium";
  return "low";
});

const getDistPercent = computed(() => (dist: any, key: string) => {
  if (!dist) return 0;
  const t =
    (dist.focus || 0) +
    (dist.normal || 0) +
    (dist.brief || 0) +
    (dist.negative || 0) +
    (dist.not_mentioned || 0);
  return t ? ((dist[key] || 0) / t) * 100 : 0;
});

const contextTypeMap: Record<string, string> = {
  focus: "重点推荐",
  normal: "一般推荐",
  brief: "顺带提及",
  negative: "负面评价",
};

const getContextLabel = (type: string) => contextTypeMap[type] || type;

const getPlatformAnswers = (answers: any[], platform: string) => {
  return answers
    .filter((a) => a.platform === platform)
    .sort((a, b) => a.sequence - b.sequence);
};

const hasPlatformSearch = (answers: any[], platform: string) => {
  return answers.some((a) => a.platform === platform && a.ai_has_search);
};

const tableRowClass = ({ row }: any) =>
  [
    canViewReport.value(row) ? "report-row-clickable" : "",
    canExpandReport(row) ? "" : "report-row-no-expand",
  ]
    .filter(Boolean)
    .join(" ");

const getProgressTotal = (row: any) =>
  String(row.ai_platforms || "")
    .split(",")
    .filter(Boolean).length;

const hasDirectQuestionSummary = (report: any) => {
  const dqa = report?.direct_question_analysis;
  if (!dqa) return false;
  return Boolean(dqa.positive_count || dqa.neutral_count || dqa.negative_count);
};

const getProgressPercent = (row: any) => {
  const total = getProgressTotal(row);
  return total
    ? Math.round(
        Math.min(((row.current_progress || 0) / total) * 100, 100) * 0.95,
      )
    : 0;
};

const zeroSince = reactive(new Map<number, number>());

const getDisplayPercent = (row: any) => {
  const real = getProgressPercent(row);
  if (real > 0) return real;
  const since = zeroSince.get(row.id);
  return since && Date.now() - since >= 5000 ? 5 : 0;
};

const handleViewReport = (item: any) => {
  router.push({
    path: "/biz/diagnosis/aiDiagnosisReportDetail",
    query: { id: item.id },
  });
};

const openInitiator = (item: any) => {
  const platformId = item.initiator?.platform_id;
  if (!platformId) return;
  router.push({ path: "/user/userManage", query: { platform_id: platformId } });
};

const openRediagnoseDialog = async (item: any) => {
  if (!canRediagnose.value(item) || rediagnoseLoadingId.value !== null) return;
  rediagnoseLoadingId.value = item.id;
  try {
    const [{ data: detailResponse }, { data: pricingResponse }] =
      await Promise.all([
        getDiagnoseReportDetail(item.id),
        queryTenantPricingInfo(),
      ]);
    const task = detailResponse.result?.task;
    if (
      !task?.name ||
      typeof task.industry_keywords !== "string" ||
      !task.industry_keywords ||
      typeof task.ai_platforms !== "string" ||
      !task.ai_platforms
    ) {
      showToastFail("原诊断任务参数不完整，无法重新诊断");
      return;
    }

    const industryKeywords = task.industry_keywords.split(",");
    const platformNames = task.ai_platforms.split(",");
    if (
      industryKeywords.some((keyword: string) => !keyword) ||
      platformNames.some((platform: string) => !platform)
    ) {
      showToastFail("原诊断任务参数不完整，无法重新诊断");
      return;
    }
    if (
      task.diagnose_result_options !== 1 &&
      task.diagnose_result_options !== 2
    ) {
      showToastFail("原诊断任务选项无效，无法重新诊断");
      return;
    }
    if (
      task.city_code < 0 ||
      task.city_code > 0 !==
        (typeof task.city_name === "string" && task.city_name !== "")
    ) {
      showToastFail("原诊断任务城市参数不完整，无法重新诊断");
      return;
    }

    const unsupportedPlatform = platformNames.find(
      (platform: string) => !platformMap[platform],
    );
    if (unsupportedPlatform) {
      showToastFail(`原任务包含当前不支持的检测平台：${unsupportedPlatform}`);
      return;
    }

    const taskPriceValue = pricingResponse.result?.ai_diagnose_task_price;
    const optimizePriceValue =
      pricingResponse.result?.ai_diagnose_task_optimize_price;
    if (
      taskPriceValue === undefined ||
      taskPriceValue === null ||
      (task.diagnose_result_options === 2 &&
        (optimizePriceValue === undefined || optimizePriceValue === null))
    ) {
      showToastFail("当前诊断定价不可用，请稍后重试");
      return;
    }
    const taskPrice = Number(taskPriceValue);
    const optimizePrice = Number(optimizePriceValue);
    if (
      !Number.isFinite(taskPrice) ||
      (task.diagnose_result_options === 2 && !Number.isFinite(optimizePrice))
    ) {
      showToastFail("当前诊断定价不可用，请稍后重试");
      return;
    }

    const diagnoseResultOptions: 1 | 2 = task.diagnose_result_options;
    const cityName = task.city_code > 0 ? task.city_name : null;
    rediagnoseParams.value = {
      name: task.name,
      industry_keywords: industryKeywords,
      ai_platforms: platformNames,
      diagnose_result_options: diagnoseResultOptions,
      ...(cityName ? { city_code: task.city_code, city_name: cityName } : {}),
    };
    rediagnoseConfirmData.value = {
      brandName: task.name,
      cityName,
      industryKeywords,
      platformLabels: platformNames.map(
        (platform: string) => platformMap[platform].label,
      ),
      reportOptionLabel:
        diagnoseResultOptions === 2 ? "生成建议报告" : "仅查看结果",
      price: taskPrice + (diagnoseResultOptions === 2 ? optimizePrice : 0),
    };
    rediagnoseShow.value = true;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取重新诊断信息失败");
  } finally {
    rediagnoseLoadingId.value = null;
  }
};

const submitRediagnose = async () => {
  if (!rediagnoseParams.value) {
    showToastFail("重新诊断参数不存在，请重新打开弹窗");
    return;
  }
  rediagnoseSubmitLoading.value = true;
  try {
    await createAIDiagnoseTask(rediagnoseParams.value);
    showToastOk("重新诊断任务创建成功");
    rediagnoseShow.value = false;
    rediagnoseParams.value = null;
    queryListData();
    bus.emit("refresh-account-balance");
  } catch (error: any) {
    showToastFail(error?.err_msg || "重新诊断任务创建失败");
  } finally {
    rediagnoseSubmitLoading.value = false;
  }
};

const adminCancelVisible = ref(false);
const adminCancelRow = ref<any>(null);
const adminCancelRefund = ref(false);
const adminCancelReason = ref("");
const adminCancelLoading = ref(false);

function openAdminCancelDialog(row: any) {
  adminCancelRow.value = row;
  adminCancelRefund.value = false;
  adminCancelReason.value = "";
  adminCancelVisible.value = true;
}

async function submitAdminCancel() {
  if (!adminCancelRow.value) return;
  adminCancelLoading.value = true;
  try {
    const reason = adminCancelReason.value.trim();
    await adminCancelDiagnoseTask({
      task_id: adminCancelRow.value.id,
      refund: adminCancelRefund.value,
      ...(reason ? { reason } : {}),
    });
    showToastOk(
      adminCancelRefund.value ? "任务已取消，算力已退回" : "任务已取消",
    );
    adminCancelVisible.value = false;
    queryListData(false);
  } catch (error: any) {
    showToastFail(error?.err_msg || "取消失败");
  } finally {
    adminCancelLoading.value = false;
  }
}

const optimizeStatusTextMap: Record<number, string> = {
  1: "待生成",
  2: "生成中",
  3: "已生成",
  4: "生成失败",
};

const optimizeStatusText = (item: any) =>
  optimizeStatusTextMap[Number(item.latest_optimize_report?.status)] ||
  "已创建";

const optimizeStatusKey = (item: any) => {
  const status = Number(item.latest_optimize_report?.status);
  return [1, 2, 3, 4].includes(status) ? status : 1;
};

const optimizeJumping = ref(false);
const optimizeSelectVisible = ref(false);
const optimizeSelectList = ref<any[]>([]);
const optimizeSelectedId = ref<number | string>();
const optimizeSelectTaskId = ref<number | string>();
const optimizeLatestId = ref<number | string>();

const handleViewOptimizeReport = async (item: any) => {
  if (!item.latest_optimize_report || optimizeJumping.value) return;

  optimizeJumping.value = true;
  let rows: any[] = [];
  showLoading("正在查询优化方案...");
  try {
    const { data: res } = await getDiagnoseOptimizeReportList({
      diagnose_task_id: item.id,
      page: 1,
      page_size: 100,
    });
    rows = res.result?.rows || [];
    if (!rows.length) {
      showToastFail("该诊断暂无优化方案");
      return;
    }
  } catch (e: any) {
    showToastFail(e?.err_msg || "优化方案查询失败");
    return;
  } finally {
    hideLoading();
    optimizeJumping.value = false;
  }

  if (rows.length === 1) {
    const only = rows[0];
    if (Number(only.status) === 4) {
      const choice = await askFailedReportAction(only);
      if (choice === "regenerate") {
        await regenerateOptimizeReport(item.id);
        return;
      }
      if (choice === "view") {
        jumpToOptimizeReport(only.id, item.id);
      }
      return;
    }
    jumpToOptimizeReport(only.id, item.id);
    return;
  }

  optimizeSelectTaskId.value = item.id;
  optimizeSelectList.value = rows;
  optimizeLatestId.value = item.latest_optimize_report?.id;
  optimizeSelectedId.value =
    rows.find((row: any) => row.id === item.latest_optimize_report?.id)?.id ??
    rows[0].id;
  optimizeSelectVisible.value = true;
};

const confirmOptimizeSelect = () => {
  if (!optimizeSelectedId.value) return;
  optimizeSelectVisible.value = false;
  jumpToOptimizeReport(optimizeSelectedId.value, optimizeSelectTaskId.value!);
};

async function askFailedReportAction(
  report: any,
): Promise<"regenerate" | "view" | "close"> {
  const reason = report.failure_reason
    ? `失败原因：${report.failure_reason}`
    : "方案生成过程中出现异常。";
  try {
    await ElMessageBox.confirm(
      `${reason}失败的算力已退回。「重新生成」将创建新的优化报告并再次消耗算力。`,
      "优化方案生成失败",
      {
        confirmButtonText: "重新生成",
        cancelButtonText: "查看失败方案",
        distinguishCancelAndClose: true,
        type: "warning",
      },
    );
    return "regenerate";
  } catch (action) {
    return action === "cancel" ? "view" : "close";
  }
}

async function regenerateOptimizeReport(taskId: number | string) {
  showLoading("正在创建新版方案...");
  try {
    const { data: res } = await unlockDiagnoseOptimizeReport({
      diagnose_task_id: taskId,
    });
    showToastOk(`方案已创建，消耗 ${res.result?.amount ?? "--"} 算力`);
    bus.emit("refresh-account-balance");
    queryListData(false);
  } catch (e: any) {
    showToastFail(e?.err_msg || "方案创建失败");
  } finally {
    hideLoading();
  }
}

const jumpToOptimizeReport = (
  reportId: number | string,
  taskId: number | string,
) => {
  router.push({
    path: "/biz/diagnosis/aiDiagnosisOptimizeReportDetail",
    query: { id: reportId, diagnose_task_id: taskId },
  });
};

const formatOptimizeTime = (time?: string) =>
  time ? dayjs(time).format("YYYY-MM-DD HH:mm") : "--";

const optimizeItemSummary = (item: any) => {
  if (typeof item?.summary !== "string" || !item.summary) return "";
  try {
    const parsed = JSON.parse(item.summary);
    return parsed?.core_strategy || parsed?.current_assessment || "";
  } catch {
    return "";
  }
};

let listRequestSequence = 0;
async function queryListData(resetPage = true, silent = false) {
  const requestSequence = ++listRequestSequence;
  if (resetPage) queryParams.value.page = 1;
  if (!silent) {
    window.clearInterval(progressTimer);
    loading.value = true;
  }
  try {
    const p: any = {
      page: queryParams.value.page,
      page_size: queryParams.value.page_size,
    };
    if (queryParams.value.name) p.name = queryParams.value.name;
    if (queryParams.value.status) p.status = queryParams.value.status;
    if (isTenantAdmin && ownOnly.value) p.own_only = true;
    const { data: res } = await getDiagnoseReportList(p);
    if (requestSequence !== listRequestSequence) return;
    const rows = res.result?.rows || [];
    rows.forEach((row: any) => {
      if (row.report?.handle_fail_ais?.length) {
        const seen = new Set<string>();
        const failed: { name: string; reason: string }[] = [];
        for (const item of row.report.handle_fail_ais) {
          try {
            const parsed = JSON.parse(item);
            if (parsed.name && !seen.has(parsed.name)) {
              seen.add(parsed.name);
              failed.push({
                name: parsed.name,
                reason: parsed.reason || "分析失败",
              });
            }
          } catch {}
        }
        row.report.failedPlatforms = failed;
      }
    });
    dataList.value = rows;
    dataListTotal.value = res.result?.total || 0;
  } catch (e: any) {
    if (requestSequence !== listRequestSequence) return;
    if (!silent) {
      showToastFail(e?.err_msg || "获取失败");
      dataList.value = [];
      dataListTotal.value = 0;
    }
  } finally {
    if (requestSequence === listRequestSequence) {
      if (!silent) loading.value = false;
      trackZeroProgress();
      scheduleProgressPolling();
    }
  }
}

function trackZeroProgress() {
  const now = Date.now();
  dataList.value.forEach((row: any) => {
    if (
      [4, 9].includes(row.status) &&
      getProgressTotal(row) &&
      getProgressPercent(row) === 0
    ) {
      if (!zeroSince.has(row.id)) zeroSince.set(row.id, now);
    } else {
      zeroSince.delete(row.id);
    }
  });
}

let progressTimer: number | undefined;
function scheduleProgressPolling() {
  window.clearInterval(progressTimer);
  if (dataList.value.some((row) => IN_PROGRESS.includes(row.status))) {
    progressTimer = window.setInterval(() => queryListData(false, true), 13000);
  }
}

let pollSuspended = false;
onActivated(() => {
  if (!pollSuspended) return;
  pollSuspended = false;
  queryListData(false, true);
});
onDeactivated(() => {
  pollSuspended = true;
  window.clearInterval(progressTimer);
});

onUnmounted(() => window.clearInterval(progressTimer));

onMounted(() => queryListData());
</script>

<style lang="scss" scoped>
$orange: #f97316;
$orange-bg: #fff7ed;

.report-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  background: #fff;

  .report-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    flex-shrink: 0;

    .report-bar-left {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 10px;
    }

    .report-scope {
      display: inline-flex;
      gap: 2px;
      padding: 3px;
      margin-left: 8px;
      border-radius: 7px;
      background: var(--el-fill-color-light);
      white-space: nowrap;

      button {
        padding: 5px 11px;
        border: 0;
        border-radius: 5px;
        background: transparent;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        line-height: 18px;
        cursor: pointer;
        transition:
          background 0.15s,
          color 0.15s;

        &.active {
          background: var(--el-bg-color);
          color: var(--el-color-primary);
          font-weight: 600;
          box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
        }

        &:focus-visible {
          outline: 2px solid var(--el-color-primary);
          outline-offset: -2px;
        }
      }
    }

    .report-bar-count {
      font-size: 12px;
      color: var(--el-color-text-placeholder);
    }
  }

  .report-main {
    flex: 1;
    overflow: hidden;
  }

  .report-pagination {
    padding: 10px 16px;
    display: flex;
    justify-content: flex-end;
    border-top: 1px solid var(--el-border-color-lighter);
    flex-shrink: 0;
  }
}

:deep(.el-table__body-wrapper) {
  &::-webkit-scrollbar {
    height: 0;
    display: none;
  }
  scrollbar-width: none;
}
:deep(.el-table__body tr:hover > td.el-table__cell) {
  background-color: #fff !important;
}
:deep(.el-table__cell) {
  padding: 8px 0;
}
:deep(.el-table th.el-table__cell) {
  padding: 6px 0;
}
:deep(.el-table .el-table__expand-icon) {
  margin-right: 0;
}
:deep(.report-row-clickable) {
  cursor: pointer;
}

.report-times {
  display: flex;
  flex-direction: column;
  gap: 4px;
  color: var(--el-text-color-regular);
  font-size: 11px;
  line-height: 18px;
  white-space: nowrap;

  > div {
    display: flex;
    align-items: baseline;
    gap: 8px;
  }

  .time-label {
    flex: 0 0 52px;
    color: var(--el-text-color-placeholder);
  }

  .report-duration {
    margin-top: 2px;
    color: var(--el-text-color-secondary);
  }
}

.initiator-self {
  display: inline-block;
  padding: 2px 9px;
  border-radius: 4px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.initiator-link {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 3px 0;
  border: 0;
  background: transparent;
  color: var(--el-color-primary);
  font-size: 12px;
  cursor: pointer;

  span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &::after {
    content: "↗";
    flex-shrink: 0;
    margin-left: 3px;
    font-size: 11px;
  }

  &:hover span {
    text-decoration: underline;
  }
  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
}

.initiator-fallback {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.cell-brand {
  display: flex;
  flex-direction: column;
  gap: 4px;
  line-height: 1.3;

  .brand-name {
    font-size: 14px;
    font-weight: 600;
    color: #303133;
    white-space: normal;
    word-break: break-all;
    line-height: 1.4;
  }

  .brand-city {
    font-size: 11px;
    line-height: 17px;
    color: var(--el-text-color-secondary);
    overflow-wrap: anywhere;
  }

  .brand-meta {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .brand-status {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    width: fit-content;
    font-size: 10px;
    font-weight: 500;
    padding: 1px 8px;
    border-radius: 10px;
    line-height: 17px;
    white-space: nowrap;

    &.status-success {
      color: var(--el-color-success);
      background: var(--el-color-success-light-9);
    }
    &.status-error {
      color: var(--el-color-danger);
      background: var(--el-color-danger-light-9);
    }
    &.status-running {
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
    }
    &.status-dim {
      color: var(--el-color-danger);
      background: var(--el-color-danger-light-9);
    }
    &.status-wait {
      color: $orange;
      background: $orange-bg;
    }
  }

  .status-pulse {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: currentColor;
    animation: dpulse 1.4s ease-in-out infinite;
  }

  .brand-error {
    color: var(--el-color-danger);
    font-size: 11px;
    line-height: 1.5;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .brand-progress {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 2px;
  }

  .brand-progress-track {
    width: 120px;
    height: 4px;
    border-radius: 2px;
    background: var(--el-fill-color-light);
    overflow: hidden;
  }

  .brand-progress-fill {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: linear-gradient(
      90deg,
      var(--el-color-primary-light-5),
      var(--el-color-primary)
    );
    transition: width 0.4s ease;
  }

  .brand-progress-text {
    font-size: 10px;
    font-weight: 600;
    color: var(--el-color-primary);
    line-height: 14px;
    white-space: nowrap;
  }

  .brand-keywords {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
    margin-top: 2px;

    .brand-keyword {
      font-size: 10px;
      color: var(--el-color-text-secondary);
      background: var(--el-fill-color-light);
      padding: 0 5px;
      border-radius: 3px;
      line-height: 16px;
    }
  }
}

@keyframes dpulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.2;
  }
}

.mention-cell {
  display: inline-flex;
  align-items: center;

  .mention-value {
    position: relative;
    display: inline-flex;
    align-items: baseline;
    font-size: 20px;
    font-weight: 700;
    line-height: 28px;

    small {
      font-size: 12px;
      font-weight: 500;
      margin-left: 1px;
    }
  }

  .mention-arrow {
    position: absolute;
    top: 0;
    left: -10px;
    font-size: 10px;
    line-height: 1;
  }

  &.mention-high {
    .mention-value {
      color: var(--el-color-primary);
    }
    .mention-arrow {
      color: var(--el-color-primary);
    }
  }

  &.mention-medium {
    .mention-value {
      color: var(--el-color-warning);
    }
    .mention-arrow {
      color: var(--el-color-warning);
    }
  }

  &.mention-low {
    .mention-value {
      color: var(--el-color-danger);
    }
    .mention-arrow {
      color: var(--el-color-danger);
    }
  }
}

.value-big {
  font-size: 20px;
  font-weight: 700;
  color: var(--el-color-primary);
  line-height: 28px;

  small {
    font-size: 12px;
    font-weight: 500;
    margin-left: 1px;
  }
}

.value-text {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  line-height: 18px;

  .value-unit {
    font-size: 10px;
    font-weight: 400;
    color: var(--el-color-text-placeholder);
    margin-left: 1px;
    vertical-align: baseline;
  }
}

.value-empty {
  font-size: 12px;
  color: var(--el-color-text-placeholder);
  line-height: 28px;
}

.value-hint {
  font-size: 9px;
  color: var(--el-color-text-placeholder);
  line-height: 1;
}

.rank-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;

  .rank-tag {
    display: inline-block;
    font-size: 10px;
    font-weight: 600;
    padding: 2px 6px;
    border-radius: 4px;
    line-height: 15px;

    &--gold {
      color: var(--el-color-warning);
      background: var(--el-color-warning-light-9);
    }
    &--primary {
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
    }
  }
}

.other-reason {
  font-size: 11px;
  color: var(--el-color-danger);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.opt-status {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 10px;
  font-weight: 500;
  line-height: 17px;
  white-space: nowrap;

  &--1 {
    color: $orange;
    background: $orange-bg;
  }
  &--2 {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }
  &--3 {
    color: var(--el-color-success);
    background: var(--el-color-success-light-9);
  }
  &--4 {
    color: var(--el-color-danger);
    background: var(--el-color-danger-light-9);
  }
}

.action-col {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2px;

  :deep(.el-button + .el-button) {
    margin-left: 0;
  }
}

.admin-cancel-head {
  h4 {
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 16px;
    font-weight: 600;
  }

  p {
    margin: 4px 0 0;
    color: var(--el-color-danger);
    font-size: 12px;
  }
}

.admin-cancel-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 4px 2px 0;

  .admin-cancel-field {
    display: flex;
    align-items: flex-start;
    gap: 12px;

    .admin-cancel-label {
      flex-shrink: 0;
      padding-top: 3px;
      color: var(--el-text-color-secondary);
      font-size: 13px;
      line-height: 22px;
    }

    .el-radio-group {
      padding-top: 1px;
    }

    .el-input {
      flex: 1;
    }
  }
}

.opt-select-head {
  h4 {
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 16px;
    font-weight: 600;
  }

  p {
    margin: 4px 0 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}

.opt-select-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 360px;
  overflow-y: auto;
  padding-right: 2px;

  .opt-select-item {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 13px 14px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
    background: #fafbfd;
    cursor: pointer;
    transition:
      border-color 0.2s,
      background-color 0.2s,
      box-shadow 0.2s;

    &:hover {
      border-color: var(--el-color-primary-light-5);
    }

    &.is-active {
      border-color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      box-shadow: 0 2px 8px rgba(64, 158, 255, 0.12);

      .opt-select-radio i {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary);
        box-shadow: inset 0 0 0 3px #fff;
      }
    }
  }

  .opt-select-radio {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    padding-top: 2px;

    i {
      box-sizing: border-box;
      width: 16px;
      height: 16px;
      border: 1px solid var(--el-border-color);
      border-radius: 50%;
      background: #fff;
      transition: all 0.2s;
    }
  }

  .opt-select-main {
    flex: 1;
    min-width: 0;
  }

  .opt-select-title {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 7px;

    b {
      color: var(--el-text-color-primary);
      font-size: 13.5px;
      font-weight: 600;
    }
  }

  .opt-select-latest {
    padding: 0 6px;
    border-radius: 4px;
    background: var(--el-color-warning-light-8);
    color: var(--el-color-warning-dark-2);
    font-size: 10px;
    font-weight: 600;
    line-height: 17px;
  }

  .opt-select-power {
    margin-left: auto;
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }

  .opt-select-summary {
    display: -webkit-box;
    margin: 7px 0 0;
    overflow: hidden;
    color: var(--el-text-color-regular);
    font-size: 12px;
    line-height: 1.6;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .opt-select-fail {
    display: flex;
    align-items: center;
    gap: 5px;
    margin-top: 7px;
    color: var(--el-color-danger);
    font-size: 12px;

    .el-icon {
      flex-shrink: 0;
      font-size: 13px;
    }

    span,
    & {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .opt-select-progress {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 9px;

    .el-progress {
      flex: 1;
    }

    span {
      flex-shrink: 0;
      color: var(--el-color-primary);
      font-size: 11px;
      font-weight: 600;
    }
  }

  .opt-select-time {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 14px;
    margin-top: 8px;
    color: var(--el-text-color-placeholder);
    font-size: 11px;
  }
}

.platform-loading {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--el-color-primary);
  padding: 2px 0;

  .platform-spin {
    display: inline-block;
    width: 14px;
    height: 14px;
    border: 2px solid var(--el-color-primary-light-9);
    border-top-color: var(--el-color-primary);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
    flex-shrink: 0;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.platform-list {
  display: flex;
  flex-direction: column;
  gap: 5px;

  .platform-row {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 11px;
    color: var(--el-color-text-regular);
    white-space: nowrap;
    line-height: 22px;
  }

  .platform-icon {
    width: 18px;
    height: 18px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .platform-letter {
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--el-color-primary);
    color: #fff;
    font-size: 9px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .platform-name {
    font-weight: 500;
    color: var(--el-color-text-primary);
    min-width: 56px;
    max-width: 70px;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .platform-percent {
    font-weight: 700;
    font-size: 12px;
    min-width: 38px;

    &.rate-high {
      color: var(--el-color-success);
    }
    &.rate-medium {
      color: var(--el-color-primary);
    }
    &.rate-low {
      color: $orange;
    }
  }

  .platform-bar {
    width: 50px;
    height: 4px;
    background: var(--el-fill-color);
    border-radius: 2px;
    overflow: hidden;
    flex-shrink: 0;

    .platform-bar-fill {
      display: block;
      height: 100%;
      border-radius: 2px;

      &.bar-high {
        background: var(--el-color-success);
      }
      &.bar-medium {
        background: var(--el-color-primary);
      }
      &.bar-low {
        background: $orange;
      }
    }
  }

  .platform-meta {
    font-size: 10px;
    color: var(--el-color-text-placeholder);
    white-space: nowrap;

    strong {
      font-size: 11px;
      font-weight: 600;
      color: var(--el-color-text-regular);
    }
  }

  .platform-compete {
    display: flex;
    align-items: center;
    gap: 4px;
    line-height: 1;

    .platform-compete-tag {
      font-size: 10px;
      color: var(--el-color-text-regular);
      background: var(--el-fill-color-light);
      padding: 0 5px;
      border-radius: 3px;
      line-height: 16px;
    }
  }

  .platform-answers {
    display: inline-flex;
    align-items: center;
    gap: 1px;

    .answer-icon {
      font-size: 13px;
      cursor: pointer;
    }

    .answer-yes {
      color: var(--el-color-success);
    }

    .answer-no {
      color: var(--el-color-text-placeholder);
      opacity: 0.45;
    }
  }

  .platform-search-tag {
    font-size: 9px;
    font-weight: 500;
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
    padding: 0 4px;
    border-radius: 3px;
    line-height: 14px;
    white-space: nowrap;
  }

  .platform-row--failed {
    .platform-icon--failed {
      opacity: 0.4;
    }

    .platform-name--failed {
      opacity: 0.5;
    }

    .platform-error {
      font-size: 10px;
      color: var(--el-color-danger);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      max-width: 200px;
    }
  }
}

.context-wrap {
  padding: 2px 0;

  .context-bar {
    display: flex;
    height: 6px;
    border-radius: 3px;
    overflow: hidden;
    background: var(--el-fill-color);
    margin-bottom: 6px;

    .context-segment {
      display: block;
      height: 100%;
      cursor: pointer;
      transition: opacity 0.2s;

      &:hover {
        opacity: 0.7;
      }

      &--focus {
        background: var(--el-color-success);
      }
      &--normal {
        background: var(--el-color-primary);
      }
      &--brief {
        background: var(--el-color-warning);
      }
      &--negative {
        background: var(--el-color-danger);
      }
      &--unmentioned {
        background: var(--el-color-info);
      }
    }
  }

  .context-legend {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;

    .context-legend-item {
      display: inline-flex;
      align-items: center;
      gap: 2px;
      font-size: 10px;
      color: var(--el-color-text-regular);
      line-height: 16px;
      cursor: pointer;
    }

    .context-dot {
      display: inline-block;
      width: 7px;
      height: 7px;
      border-radius: 2px;
      flex-shrink: 0;

      &--focus {
        background: var(--el-color-success);
      }
      &--normal {
        background: var(--el-color-primary);
      }
      &--brief {
        background: var(--el-color-warning);
      }
      &--negative {
        background: var(--el-color-danger);
      }
      &--unmentioned {
        background: var(--el-color-info);
      }
    }
  }
}

.summary-card {
  display: flex;
  gap: 8px;
  padding: 6px 0;

  .summary-badge {
    flex-shrink: 0;
    width: 24px;
    height: 24px;
    border-radius: 6px;
    background: var(--el-color-primary);
    color: #fff;
    font-size: 11px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
    align-self: flex-start;
    margin-top: 3px;
  }

  .summary-body {
    flex: 1;
    min-width: 0;
  }

  .summary-text {
    display: -webkit-box;
    -webkit-line-clamp: 4;
    -webkit-box-orient: vertical;
    overflow: hidden;
    font-size: 12px;
    color: var(--el-color-text-regular);
    line-height: 1.6;
  }

  .summary-extras {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
    margin-top: 4px;

    .summary-extra {
      font-size: 10px;
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      padding: 0 5px;
      border-radius: 3px;
      line-height: 16px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
}

.expand-wrap {
  padding: 14px 20px 14px 52px;
  display: flex;
  flex-direction: column;
  gap: 10px;

  .expand-section {
    display: flex;
    align-items: flex-start;
    gap: 8px;
  }

  .expand-label {
    flex-shrink: 0;
    font-size: 11px;
    font-weight: 600;
    color: var(--el-color-text-placeholder);
    background: var(--el-fill-color-light);
    padding: 2px 8px;
    border-radius: 4px;
    line-height: 18px;
  }

  .expand-text {
    font-size: 12px;
    color: var(--el-color-text-regular);
    line-height: 1.6;
  }

  .expand-tags {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;

    &--locked {
      position: relative;
      overflow: hidden;
      max-height: 26px;
      filter: blur(4px);
      user-select: none;
      cursor: default;
      mask-image: linear-gradient(to right, black 40%, transparent 100%);
      -webkit-mask-image: linear-gradient(
        to right,
        black 40%,
        transparent 100%
      );
    }

    .expand-tag {
      font-size: 11px;
      color: var(--el-color-text-regular);
      background: var(--el-fill-color-light);
      padding: 2px 8px;
      border-radius: 4px;
      line-height: 18px;

      &--primary {
        color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
      }

      &--success {
        color: var(--el-color-success);
        background: var(--el-color-success-light-9);
      }

      &--warning {
        color: var(--el-color-warning);
        background: var(--el-color-warning-light-9);
      }

      &--danger {
        color: var(--el-color-danger);
        background: var(--el-color-danger-light-9);
      }
    }
  }

  .expand-empty {
    font-size: 12px;
    color: var(--el-color-text-placeholder);
  }
}

.brand-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
  .brand-status {
    flex: none;
  }
}
.brand-report-link {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--el-text-color-primary);
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  text-align: left;
  &:hover {
    color: var(--el-color-primary);
  }
}
.list-task-time {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 10px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}
.list-time-detail {
  display: inline-block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  cursor: help;
}
.list-result {
  padding: 4px 14px 4px 0;
}
.list-mention {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 10px;
  margin-bottom: 12px;
  border-bottom: 1px solid #edf0f4;
  > span {
    font-size: 12px;
    font-weight: 500;
    color: var(--el-text-color-regular);
  }
  strong {
    font-size: 27px;
    line-height: 1.3;
    color: #005eec;
  }
  small {
    font-size: 13px;
    margin-left: 2px;
  }
  .result-high {
    color: #21ba45;
  }
  .result-low {
    color: #ff2442;
  }
}
.list-result-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px 22px;
  > div {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
  }
  span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  b {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  small {
    font-size: 10px;
    font-weight: 400;
    color: var(--el-text-color-secondary);
  }
  > div:nth-child(3) b {
    color: #c66a00;
  }
  > div:nth-child(4) b {
    color: #8000ff;
  }
}
.list-context {
  display: flex;
  flex-wrap: wrap;
  gap: 5px 10px;
  padding-top: 10px;
  margin-top: 12px;
  border-top: 1px solid #edf0f4;
  font-size: 11px;
  color: var(--el-text-color-secondary);
  .context-negative {
    color: var(--el-color-danger);
  }
}
.list-opt-state {
  margin-bottom: 10px;
  text-align: center;
}
.report-main :deep(.el-table__cell) {
  vertical-align: middle;
}
.report-main :deep(.el-table__body .cell) {
  padding-top: 6px;
  padding-bottom: 6px;
}
.action-col {
  flex-wrap: wrap;
  gap: 8px;
}
.summary-card .summary-text {
  -webkit-line-clamp: 5;
  line-height: 1.8;
}
.summary-card .summary-extras {
  gap: 6px;
  margin-top: 10px;
}
.summary-card .summary-extra {
  max-width: 100%;
}
.report-main :deep(.report-row-no-expand .el-table__expand-icon) {
  display: none;
}
.list-result-grid b.rank-unavailable {
  font-size: 11px;
  font-weight: 400;
  color: var(--el-text-color-secondary);
}
</style>
