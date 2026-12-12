<template>
  <div class="smart-publish-task vertical-layout page-table-layout">
    <transition name="fade-transform" mode="out-in">
      <div :key="viewMode" class="view-wrap">
        <template v-if="viewMode === 'list'">
          <div class="inline-form mb-10 flex">
            <el-form :inline="true" size="small">
              <el-form-item label="状态">
                <el-select
                  v-model="queryParams.status"
                  placeholder="全部状态"
                  clearable
                  style="width: 130px"
                  @change="handleSearch"
                >
                  <el-option
                    v-for="s in statusOptions"
                    :key="s.value"
                    :label="s.label"
                    :value="s.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" icon="Search" @click="handleSearch"
                  >搜索</el-button
                >
                <el-button icon="Refresh" @click="handleReset">重置</el-button>
              </el-form-item>
            </el-form>
          </div>

          <div class="main">
            <div class="content">
              <div class="container-head justify-between mb-[10px]">
                <div class="container-head-column">
                  <h5 class="container-label !mb-0">智能发布任务</h5>
                </div>
                <div class="container-head-actions flex items-center">
                  <el-button
                    type="primary"
                    icon="Plus"
                    size="small"
                    @click="openCreateView"
                    >新建任务</el-button
                  >
                  <el-button
                    icon="RefreshRight"
                    circle
                    size="small"
                    @click="queryListData"
                  />
                </div>
              </div>

              <el-table
                v-loading="loading"
                :data="dataList"
                :cell-style="{ padding: '6px 0' }"
                size="small"
                row-key="id"
              >
                <el-table-column
                  label="任务名称"
                  min-width="170"
                  show-overflow-tooltip
                >
                  <template #default="{ row }">
                    <el-link
                      type="primary"
                      underline="never"
                      @click="openDetailView(row)"
                      style="font-size: 12px"
                      >{{ row.name || `任务#${row.id}` }}</el-link
                    >
                    <div v-if="row.remark" class="row-remark">{{
                      row.remark
                    }}</div>
                  </template>
                </el-table-column>
                <el-table-column label="状态" width="90" align="center">
                  <template #default="{ row }">
                    <span
                      class="status-text"
                      :class="statusBoxClass(row.status)"
                      >{{ statusLabel(row.status) }}</span
                    >
                  </template>
                </el-table-column>
                <el-table-column
                  label="媒体池 / 文章池"
                  min-width="160"
                  show-overflow-tooltip
                >
                  <template #default="{ row }">
                    <div class="pool-cell">
                      <span>媒体：{{ groupName(row.group_id) }}</span>
                      <span>文章：{{ className(row.article_class_id) }}</span>
                    </div>
                  </template>
                </el-table-column>
                <el-table-column label="周期" width="200" align="center">
                  <template #default="{ row }"
                    >{{ formatDate(row.start_time) }} ~
                    {{ formatDate(row.end_time) }}</template
                  >
                </el-table-column>
                <el-table-column
                  label="每日篇数"
                  prop="daily_count"
                  width="80"
                  align="center"
                />
                <el-table-column label="发稿进度" width="90" align="center">
                  <template #default="{ row }">
                    <strong>{{ row.published_count ?? 0 }}</strong>
                    <span class="row-unit"> 篇</span>
                  </template>
                </el-table-column>
                <el-table-column label="算力预算" width="180" align="center">
                  <template #default="{ row }">
                    <div class="budget-cell">
                      <span
                        >已划扣 <strong>{{ row.spent_power ?? 0 }}</strong> /
                        {{ row.total_budget ?? 0 }}</span
                      >
                      <span class="row-unit"
                        >剩余 <em>{{ remainingBudget(row) }}</em></span
                      >
                    </div>
                  </template>
                </el-table-column>
                <el-table-column label="认领时间" width="150" align="center">
                  <template #default="{ row }">{{
                    row.claim_at ? formatDateTime(row.claim_at) : "-"
                  }}</template>
                </el-table-column>
                <el-table-column
                  label="操作"
                  width="130"
                  align="center"
                  fixed="right"
                >
                  <template #default="{ row }">
                    <el-button
                      link
                      type="primary"
                      class="link-sm"
                      @click="openDetailView(row)"
                      >详情</el-button
                    >
                    <el-button
                      v-if="canCancel(row.status)"
                      link
                      type="danger"
                      class="link-sm"
                      @click="handleCancelTask(row)"
                      >终止</el-button
                    >
                  </template>
                </el-table-column>
              </el-table>

              <div class="footer-pagination-container">
                <el-pagination
                  size="small"
                  v-model:current-page="queryParams.page"
                  v-model:page-size="queryParams.page_size"
                  :page-sizes="[10, 20, 30, 50]"
                  layout="total, sizes, prev, pager, next, jumper"
                  :total="dataListTotal"
                  @size-change="() => queryListData()"
                  @current-change="() => queryListData()"
                />
              </div>
            </div>
          </div>
        </template>

        <template v-else-if="viewMode === 'create'">
          <div class="main">
            <div class="content form-content">
              <div class="view-head">
                <el-button icon="ArrowLeft" link @click="backToList"
                  >返回列表</el-button
                >
                <h5 class="view-title">新建智能发布任务</h5>
              </div>

              <div class="form-wrapper">
                <el-form
                  :model="form"
                  label-width="110px"
                  label-position="right"
                  class="task-form"
                >
                  <el-form-item label="任务名称" required>
                    <el-input
                      v-model="form.name"
                      placeholder="如：8月品牌发文"
                      maxlength="50"
                      show-word-limit
                      style="width: 420px"
                    />
                  </el-form-item>
                  <el-form-item label="媒体分组" required>
                    <el-select
                      v-model="form.group_id"
                      placeholder="选择媒体收藏分组（媒体池）"
                      filterable
                      style="width: 420px"
                      :loading="optionsLoading"
                    >
                      <el-option
                        v-for="g in favoriteGroups"
                        :key="g.id"
                        :label="g.name"
                        :value="g.id"
                        :disabled="!g.favorite_count"
                      >
                        <div class="spt-group-opt">
                          <span class="spt-group-opt-name">{{ g.name }}</span>
                          <span class="spt-group-opt-count">{{
                            g.favorite_count
                              ? `${g.favorite_count} 个媒体`
                              : "无媒体"
                          }}</span>
                        </div>
                      </el-option>
                    </el-select>
                    <div class="form-tip"
                      >媒体池来自「媒体收藏」分组，分组下需有至少一个媒体站点。</div
                    >
                  </el-form-item>
                  <el-form-item label="文章分类" required>
                    <el-select
                      v-model="form.article_class_id"
                      placeholder="选择文章分类（文章池）"
                      filterable
                      style="width: 420px"
                      :loading="optionsLoading"
                    >
                      <el-option
                        v-for="c in articleClassOptions"
                        :key="c.id"
                        :label="c.label"
                        :value="c.id"
                      />
                    </el-select>
                    <div class="form-tip"
                      >文章池来自该分类下的文章，分类下需有至少一篇文章；后续新增文章会自动纳入发布。</div
                    >
                  </el-form-item>
                  <el-form-item label="任务周期" required>
                    <el-date-picker
                      v-model="form.dateRange"
                      type="daterange"
                      value-format="YYYY-MM-DD"
                      start-placeholder="开始日期"
                      end-placeholder="结束日期"
                      range-separator="至"
                      :disabled-date="disabledRangeDate"
                      @calendar-change="handleCalendarChange"
                      style="width: 420px"
                    />
                    <div class="form-tip"
                      >开始日期不早于今天、需早于结束日期，且周期跨度最长3个月；运营人员将在此周期内按计划发稿。</div
                    >
                  </el-form-item>
                  <el-form-item label="每日发布篇数" required>
                    <el-input-number
                      v-model="form.daily_count"
                      :min="1"
                      :max="100"
                      controls-position="right"
                      style="width: 180px"
                    />
                    <span class="form-tip-inline">篇 / 天</span>
                  </el-form-item>
                  <el-form-item label="发稿去重">
                    <el-switch
                      v-model="form.dedup"
                      active-text="去重"
                      inactive-text="可重复"
                      inline-prompt
                    />
                    <div class="form-tip"
                      >{{
                        form.dedup
                          ? "去重：每篇文章只发一次，全部发完后任务自动完成。"
                          : "可重复：同一篇文章可被多次发稿，直到预算耗尽或到期。"
                      }}
                    </div>
                  </el-form-item>
                  <el-form-item label="总预算算力" required>
                    <el-input-number
                      v-model="form.total_budget"
                      :min="500"
                      :precision="0"
                      controls-position="right"
                      style="width: 220px"
                    />
                    <span
                      class="balance-tag"
                      :class="{
                        'is-insufficient':
                          balanceLoaded && form.total_budget > accountBalance,
                      }"
                    >
                      可用算力：<em>{{ accountBalance }}</em>
                    </span>
                    <div class="form-tip"
                      >创建时按总预算全额冻结算力；任务结束（完成/终止）退回未消费部分。预算不少于500且不能超过可用算力。</div
                    >
                  </el-form-item>
                  <el-form-item label="备注">
                    <el-input
                      v-model="form.remark"
                      type="textarea"
                      :rows="3"
                      maxlength="200"
                      show-word-limit
                      placeholder="选填，便于后续核对该任务"
                      style="width: 420px"
                    />
                  </el-form-item>
                  <el-form-item>
                    <el-button
                      type="primary"
                      :loading="submitting"
                      @click="submitCreate"
                      >确认创建</el-button
                    >
                    <el-button @click="backToList">取消</el-button>
                  </el-form-item>
                </el-form>

                <div class="preview-card">
                  <div class="preview-title">
                    <el-icon>
                      <View />
                    </el-icon>
                    任务预览
                  </div>
                  <div class="preview-name">{{
                    form.name?.trim() || "未命名任务"
                  }}</div>

                  <div class="preview-section">
                    <div class="preview-section-label">发稿计划</div>
                    <div class="preview-row">
                      <span>周期</span>
                      <strong>{{
                        form.dateRange && form.dateRange.length === 2
                          ? `${form.dateRange[0]} ~
                        ${form.dateRange[1]}`
                          : "未选择"
                      }}</strong>
                    </div>
                    <div class="preview-row">
                      <span>共 / 每天</span>
                      <strong>{{
                        cycleDays > 0
                          ? `${cycleDays} 天 · ${form.daily_count} 篇/天`
                          : "-"
                      }}</strong>
                    </div>
                    <div class="preview-row">
                      <span>预计发稿</span>
                      <strong class="em">{{
                        plannedArticles > 0 ? `${plannedArticles} 篇` : "-"
                      }}</strong>
                    </div>
                    <div v-if="form.dedup" class="preview-hint"
                      >去重模式：每篇文章只发一次，预计篇数为上限。</div
                    >
                  </div>

                  <div class="preview-section">
                    <div class="preview-section-label">算力预算</div>
                    <div class="preview-row">
                      <span>总预算</span>
                      <strong>{{ form.total_budget || 0 }} 算力</strong>
                    </div>
                  </div>

                  <div class="preview-section">
                    <div class="preview-section-label">媒体池</div>
                    <div class="preview-row">
                      <span>分组</span>
                      <strong>{{
                        form.group_id ? groupName(form.group_id) : "未选择"
                      }}</strong>
                    </div>
                    <div v-loading="mediaPoolLoading" class="preview-row">
                      <span>单篇算力</span>
                      <strong>{{
                        mediaPowerStat
                          ? `${mediaPowerStat.min}~${mediaPowerStat.max}（均
                        ${Math.round(mediaPowerStat.avg)}）`
                          : mediaPoolLoading
                            ? "加载中"
                            : "-"
                      }}</strong>
                    </div>
                    <div class="preview-row">
                      <span>按预算可发</span>
                      <strong>{{
                        affordableArticles > 0
                          ? `约 ${affordableArticles} 篇`
                          : "-"
                      }}</strong>
                    </div>
                  </div>

                  <div
                    v-if="mediaPowerStat"
                    class="preview-section preview-cost"
                  >
                    <div class="preview-section-label">预计消耗</div>
                    <div class="preview-row">
                      <span>预计花费</span>
                      <strong :class="{ 'is-over': isOverBudget }"
                        >{{ Math.round(estimatedCost) }} 算力</strong
                      >
                    </div>
                    <div class="preview-bar">
                      <div
                        class="preview-bar-fill"
                        :class="{ 'is-over': isOverBudget }"
                        :style="{ width: Math.min(costPct, 100) + '%' }"
                      ></div>
                    </div>
                    <div class="preview-row">
                      <span>占预算</span>
                      <strong :class="{ 'is-over': isOverBudget }"
                        >{{ costPct }}%</strong
                      >
                    </div>
                    <div v-if="!isOverBudget" class="preview-row">
                      <span>预计退回</span>
                      <strong>{{ Math.round(estimatedRemaining) }} 算力</strong>
                    </div>
                    <div v-else class="preview-warn"
                      >按均价预计将超支，任务可能因预算耗尽提前完成。</div
                    >
                  </div>

                  <div class="preview-note">
                    <div class="preview-section-label">花费说明</div>
                    <p
                      >创建即全额冻结总预算算力；运营每发一篇按所投媒体的「单篇算力」扣费，发一篇扣一篇；任务结束（完成/终止）退回未消费部分。</p
                    >
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>

        <template v-else-if="viewMode === 'detail'">
          <div class="main">
            <div class="content detail-content" v-loading="detailLoading">
              <div class="view-head">
                <el-button icon="ArrowLeft" link @click="backToList"
                  >返回列表</el-button
                >
                <h5 class="view-title">任务详情</h5>
                <div class="view-head-actions">
                  <el-button
                    v-if="detailData.task && canCancel(detailData.task.status)"
                    type="danger"
                    plain
                    size="small"
                    @click="handleCancelTask(detailData.task)"
                    >终止任务</el-button
                  >
                  <el-button
                    icon="RefreshRight"
                    circle
                    size="small"
                    @click="loadDetail(currentDetailId)"
                  />
                </div>
              </div>

              <template v-if="detailData.task">
                <div class="dp-hero">
                  <div class="dp-hero-left">
                    <div class="dp-hero-meta">
                      <span
                        class="status-text"
                        :class="statusBoxClass(detailData.task.status)"
                        >{{ statusLabel(detailData.task.status) }}</span
                      >
                      <span class="dp-hero-meta-dot">{{
                        detailCycleDays > 0 ? `${detailCycleDays} 天周期` : "-"
                      }}</span>
                    </div>
                    <h2 class="dp-hero-name">{{
                      detailData.task.name || `任务#${detailData.task.id}`
                    }}</h2>
                    <div class="dp-hero-summary">
                      {{ groupName(detailData.task.group_id) }} ·
                      {{ className(detailData.task.article_class_id) }} ·
                      {{ formatDate(detailData.task.start_time) }} ~
                      {{ formatDate(detailData.task.end_time) }}
                    </div>
                  </div>
                  <div class="dp-hero-right">
                    <div class="dp-hero-stat">
                      <div class="dp-hero-stat-value">{{
                        detailData.task.published_count ?? 0
                      }}</div>
                      <div class="dp-hero-stat-label">已发篇数</div>
                    </div>
                    <div class="dp-hero-divider"></div>
                    <div class="dp-hero-stat">
                      <div class="dp-hero-stat-value is-spent">{{
                        detailData.task.spent_power ?? 0
                      }}</div>
                      <div class="dp-hero-stat-label">已消费算力</div>
                    </div>
                    <div class="dp-hero-divider"></div>
                    <div class="dp-hero-stat">
                      <div class="dp-hero-stat-value is-refund">{{
                        detailData.remaining_budget ?? 0
                      }}</div>
                      <div class="dp-hero-stat-label">已退回算力</div>
                    </div>
                  </div>
                </div>
                <div v-if="detailData.task.remark" class="dp-hero-remark"
                  >备注：{{ detailData.task.remark }}</div
                >

                <div class="dp-metrics">
                  <div class="dp-metric">
                    <div class="dp-metric-label">发稿进度</div>
                    <div class="dp-metric-num"
                      >{{ detailData.task.published_count ?? 0
                      }}<span> 篇</span></div
                    >
                    <div class="dp-bar"
                      ><i
                        class="dp-bar-fill dp-bar-primary"
                        :style="{ width: publishPct + '%' }"
                      ></i
                    ></div>
                    <div class="dp-metric-foot">{{ publishDenomText }}</div>
                  </div>
                  <div class="dp-metric">
                    <div class="dp-metric-label">算力消耗</div>
                    <div class="dp-metric-num dp-num-warning"
                      >{{ detailData.task.spent_power ?? 0
                      }}<span>
                        / {{ detailData.task.total_budget ?? 0 }}</span
                      ></div
                    >
                    <div class="dp-bar"
                      ><i
                        class="dp-bar-fill"
                        :class="budgetBarClass"
                        :style="{ width: budgetPct + '%' }"
                      ></i
                    ></div>
                    <div class="dp-metric-foot">{{ spentFootText }}</div>
                  </div>
                  <div class="dp-metric">
                    <div class="dp-metric-label">剩余预算</div>
                    <div class="dp-metric-num dp-num-success"
                      >{{ detailData.remaining_budget ?? 0
                      }}<span> 算力</span></div
                    >
                    <div class="dp-bar"
                      ><i
                        class="dp-bar-fill dp-bar-success"
                        :style="{ width: remainPct + '%' }"
                      ></i
                    ></div>
                    <div class="dp-metric-foot">任务结束自动退回</div>
                  </div>
                  <div class="dp-metric">
                    <div class="dp-metric-label">周期进度</div>
                    <div class="dp-metric-num"
                      >{{ detailCycleDays }}<span> 天</span></div
                    >
                    <div class="dp-bar"
                      ><i
                        class="dp-bar-fill dp-bar-primary"
                        :style="{ width: cyclePct + '%' }"
                      ></i
                    ></div>
                    <div class="dp-metric-foot">{{ cycleFootText }}</div>
                  </div>
                </div>

                <div class="dp-grid">
                  <div class="dp-panel">
                    <div class="dp-panel-title">任务配置</div>
                    <div class="dp-fields dp-fields-3">
                      <div class="dp-field"
                        ><div class="dp-field-label">媒体分组</div
                        ><div class="dp-field-value">{{
                          groupName(detailData.task.group_id)
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">文章分类</div
                        ><div class="dp-field-value">{{
                          className(detailData.task.article_class_id)
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">每日篇数</div
                        ><div class="dp-field-value"
                          >{{ detailData.task.daily_count ?? 0 }} 篇 / 天</div
                        ></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">发稿去重</div
                        ><div class="dp-field-value">{{
                          detailData.task.dedup ? "去重" : "可重复"
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">媒体池</div
                        ><div class="dp-field-value"
                          >{{ detailData.media_pool_total ?? 0 }} 个站点</div
                        ></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">文章池</div
                        ><div class="dp-field-value"
                          >{{ detailData.article_pool_total ?? 0 }} 篇</div
                        ></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">总预算</div
                        ><div class="dp-field-value"
                          >{{ detailData.task.total_budget ?? 0 }} 算力</div
                        ></div
                      >
                    </div>
                  </div>

                  <div class="dp-panel">
                    <div class="dp-panel-title">处理记录</div>
                    <div class="dp-fields dp-fields-2">
                      <div class="dp-field"
                        ><div class="dp-field-label">认领运营</div
                        ><div class="dp-field-value">{{
                          detailData.task.claim_user_id
                            ? `运营 #${detailData.task.claim_user_id}`
                            : "待认领"
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div class="dp-field-label">认领时间</div
                        ><div class="dp-field-value">{{
                          formatDateTime(detailData.task.claim_at)
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div
                          class="dp-field-label"
                          v-if="detailData.task.status == 3"
                          >完成时间</div
                        ><div class="dp-field-value">{{
                          formatDateTime(detailData.task.complete_at)
                        }}</div></div
                      >
                      <div class="dp-field"
                        ><div
                          class="dp-field-label"
                          v-if="detailData.task.status == 4"
                          >终止时间</div
                        ><div class="dp-field-value">{{
                          formatDateTime(detailData.task.cancel_at)
                        }}</div></div
                      >
                    </div>
                    <div
                      v-if="detailData.task.cancel_reason"
                      class="dp-cancel-reason"
                      >终止原因：{{ detailData.task.cancel_reason }}</div
                    >
                  </div>
                </div>

                <div class="dp-panel dp-record-panel">
                  <div class="dp-record-head">
                    <div class="dp-panel-title">发稿记录</div>
                    <div class="dp-record-summary">
                      <span>共 {{ detailData.items.length }} 篇</span>
                      <span class="is-published"
                        >已发布 {{ recordStats.published }} 篇</span
                      >
                      <span v-if="recordStats.pending" class="is-pending"
                        >待发布 {{ recordStats.pending }} 篇</span
                      >
                      <span v-if="recordStats.refunded" class="is-refunded"
                        >已退单 {{ recordStats.refunded }} 篇</span
                      >
                    </div>
                  </div>
                  <el-table
                    v-if="detailData.items.length"
                    :data="detailData.items"
                    size="small"
                    class="dp-record-table"
                    :header-cell-style="{ background: 'transparent' }"
                    :cell-style="{ padding: '8px 0' }"
                    max-height="420"
                  >
                    <el-table-column
                      label="文章"
                      min-width="220"
                      show-overflow-tooltip
                    >
                      <template #default="{ row: item }">
                        <el-link
                          type="primary"
                          underline="never"
                          class="dp-record-title"
                          @click="openArticleDetail(item.article_id)"
                          >{{
                            item.article_title || `文章#${item.article_id}`
                          }}</el-link
                        >
                      </template>
                    </el-table-column>
                    <el-table-column
                      label="媒体"
                      min-width="150"
                      show-overflow-tooltip
                    >
                      <template #default="{ row: item }">{{
                        item.media_name || `媒体#${item.media_id}`
                      }}</template>
                    </el-table-column>
                    <el-table-column label="状态" width="90" align="center">
                      <template #default="{ row: item }">
                        <span
                          class="status-text"
                          :class="itemStatusClass(item.status)"
                          >{{ itemStatusLabel(item.status) }}</span
                        >
                      </template>
                    </el-table-column>
                    <el-table-column label="本篇算力" width="90" align="center">
                      <template #default="{ row: item }">
                        <span style="color: #333">{{ item.power ?? 0 }}</span>
                      </template>
                    </el-table-column>
                    <el-table-column
                      label="发稿时间"
                      width="155"
                      align="center"
                    >
                      <template #default="{ row: item }">{{
                        formatDateTime(item.publish_time)
                      }}</template>
                    </el-table-column>
                    <el-table-column
                      label="稿件地址"
                      width="100"
                      align="center"
                    >
                      <template #default="{ row: item }">
                        <el-link
                          v-if="item.publish_url"
                          :href="item.publish_url"
                          target="_blank"
                          type="primary"
                          underline="never"
                          style="font-size: 12px"
                        >
                          查看稿件
                        </el-link>
                        <span v-else class="dp-record-empty">-</span>
                      </template>
                    </el-table-column>
                  </el-table>
                  <div v-else class="dp-record-empty-state">
                    <el-icon><Document /></el-icon>
                    <span>暂无发稿记录</span>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </template>
      </div>
    </transition>

    <ArticlePreviewDialog
      v-model="articlePreviewShow"
      :article-id="currentArticleId"
    />
  </div>
</template>

<script setup lang="ts" name="smartPublishTask">
import { dayjs, ElMessageBox } from "element-plus";
import {
  createSmartPublishTask,
  querySmartPublishTaskList,
  getSmartPublishTaskDetail,
  cancelSmartPublishTask,
} from "@/api/biz/smartPublishTask";
import {
  queryFavoriteGroupList,
  queryMediaFavoriteList,
} from "@/api/biz/mediaFavorite";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import { getTenantUserAccountInfo } from "@/api/tenantAccount";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";
import bus from "@/utils/bus";

const viewMode = ref<"list" | "create" | "detail">("list");

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const queryParams = reactive({
  page: 1,
  page_size: 10,
  status: undefined as number | undefined,
});

const statusOptions = [
  { value: 1, label: "进行中" },
  { value: 2, label: "处理中" },
  { value: 3, label: "已完成" },
  { value: 4, label: "已终止" },
];
const statusLabel = (s: number) =>
  statusOptions.find((o) => o.value === s)?.label || "-";
const statusTagType = (s: number) =>
  (
    ({ 1: "warning", 2: "primary", 3: "success", 4: "info" }) as Record<
      number,
      string
    >
  )[s] || "info";
const statusBoxClass = (s: number) =>
  (
    ({
      1: "status-running",
      2: "status-processing",
      3: "status-done",
      4: "status-canceled",
    }) as Record<number, string>
  )[s] || "status-canceled";
const itemStatusLabel = (s: number) =>
  (({ 1: "已发布", 2: "待发布", 3: "已退单" }) as Record<number, string>)[s] ||
  "未知状态";
const itemStatusClass = (s: number) =>
  (
    ({
      1: "item-status-published",
      2: "item-status-pending",
      3: "item-status-refunded",
    }) as Record<number, string>
  )[s] || "item-status-pending";
const canCancel = (s: number) => s === 1 || s === 2;

const favoriteGroups = ref<any[]>([]);
const articleClassOptions = ref<any[]>([]);
const optionsLoading = ref(false);
const groupNameMap = computed(
  () =>
    new Map<number, string>(
      favoriteGroups.value.map((g) => [Number(g.id), g.name]),
    ),
);
const classNameMap = computed(
  () =>
    new Map<number, string>(
      articleClassOptions.value.map((c) => [Number(c.id), c.label]),
    ),
);
const groupName = (id: number | string) =>
  groupNameMap.value.get(Number(id)) || `分组#${id}`;
const className = (id: number | string) =>
  classNameMap.value.get(Number(id)) || `分类#${id}`;

const form = reactive({
  name: "",
  group_id: undefined as number | undefined,
  article_class_id: undefined as number | undefined,
  dateRange: [] as string[],
  daily_count: 1,
  dedup: false,
  total_budget: 500,
  remark: "",
});
const formIdempotencyKey = ref("");
const submitting = ref(false);
const accountBalance = ref(0);
const balanceLoaded = ref(false);

const detailLoading = ref(false);
const currentDetailId = ref<number | string>("");
const articlePreviewShow = ref(false);
const currentArticleId = ref<number | string>("");
const openArticleDetail = (id?: number | string) => {
  if (!id) return;
  currentArticleId.value = id;
  articlePreviewShow.value = true;
};
const detailData = reactive<{
  task: any;
  article_pool_total: number;
  media_pool_total: number;
  remaining_budget: number;
  items: any[];
}>({
  task: null,
  article_pool_total: 0,
  media_pool_total: 0,
  remaining_budget: 0,
  items: [],
});

const formatDate = (iso?: string) =>
  iso ? dayjs(iso).format("YYYY-MM-DD") : "-";
const formatDateTime = (iso?: string) =>
  iso ? dayjs(iso).format("YYYY-MM-DD HH:mm") : "-";
const remainingBudget = (row: any) =>
  Number(row.total_budget ?? 0) - Number(row.spent_power ?? 0);
const pct = (a: any, b: any) =>
  Number(b) > 0 ? Math.min(100, Math.round((Number(a) / Number(b)) * 100)) : 0;
const recordStats = computed(() => {
  const items = detailData.items || [];
  return {
    published: items.filter((item) => Number(item.status) === 1).length,
    pending: items.filter((item) => Number(item.status) === 2).length,
    refunded: items.filter((item) => Number(item.status) === 3).length,
  };
});

const detailCycleDays = computed(() => {
  const t = detailData.task;
  if (!t || !t.start_time || !t.end_time) return 0;
  return (
    dayjs(t.end_time)
      .startOf("day")
      .diff(dayjs(t.start_time).startOf("day"), "day") + 1
  );
});
const detailPlanned = computed(() => {
  const t = detailData.task;
  if (!t) return 0;
  const raw = Number(t.daily_count) * detailCycleDays.value;
  return t.dedup
    ? Math.min(raw, Number(detailData.article_pool_total) || 0)
    : raw;
});
const publishPct = computed(() =>
  pct(detailData.task?.published_count, detailPlanned.value),
);
const publishDenomText = computed(() => {
  const t = detailData.task;
  if (!t) return "-";
  if (t.dedup) return `文章池 ${detailData.article_pool_total ?? 0} 篇为上限`;
  return `计划 ${detailPlanned.value} 篇（${t.daily_count ?? 0} 篇/天 × ${detailCycleDays.value} 天）`;
});
const budgetBarClass = computed(() => {
  const p = budgetPct.value;
  if (p >= 90) return "dp-bar-danger";
  if (p >= 70) return "dp-bar-warning";
  return "dp-bar-primary";
});
const budgetPct = computed(() =>
  pct(detailData.task?.spent_power, detailData.task?.total_budget),
);
const spentFootText = computed(() => {
  const p = budgetPct.value;
  if (p >= 90) return "预算即将耗尽，可能提前结束";
  if (p >= 70) return "已消耗较多，关注剩余预算";
  return "运行正常";
});
const remainPct = computed(() => {
  const total = Number(detailData.task?.total_budget) || 0;
  if (total <= 0) return 0;
  return Math.min(
    100,
    Math.round((Number(detailData.remaining_budget) / total) * 100),
  );
});
const detailStart = computed(() =>
  detailData.task?.start_time
    ? dayjs(detailData.task.start_time).startOf("day")
    : null,
);
const cyclePct = computed(() => {
  if (detailCycleDays.value <= 0 || !detailStart.value) return 0;
  const today = dayjs().startOf("day");
  const diff = today.diff(detailStart.value, "day");
  if (diff < 0) return 0;
  const elapsed = Math.min(detailCycleDays.value, diff + 1);
  return Math.round((elapsed / detailCycleDays.value) * 100);
});
const cycleFootText = computed(() => {
  const t = detailData.task;
  if (!t) return "-";
  if (t.status === 3) return "任务已完成";
  if (t.status === 4) return "任务已终止";
  if (!detailStart.value) return "-";
  const today = dayjs().startOf("day");
  const diff = today.diff(detailStart.value, "day");
  if (diff < 0) return `${-diff} 天后启动`;
  const elapsed = Math.min(detailCycleDays.value, diff + 1);
  const remain = Math.max(0, detailCycleDays.value - elapsed);
  if (remain > 0) return `已运行 ${elapsed} 天，还剩 ${remain} 天`;
  return `已运行 ${elapsed} 天，今日结束`;
});
const pickStart = ref<Date | null>(null);
watch(
  () => form.dateRange,
  (val) => {
    if (!val || !val.length) pickStart.value = null;
  },
);
const handleCalendarChange = (dates: any) => {
  const first = Array.isArray(dates) ? dates[0] : null;
  pickStart.value = first ? new Date(first) : null;
};
const disabledRangeDate = (date: Date) => {
  const day = dayjs(date).startOf("day");
  if (day.valueOf() < dayjs().startOf("day").valueOf()) return true;
  if (pickStart.value) {
    const max = dayjs(pickStart.value).startOf("day").add(3, "month");
    if (day.valueOf() > max.valueOf()) return true;
  }
  return false;
};

const mediaPool = ref<any[]>([]);
const mediaPoolLoading = ref(false);
watch(
  () => form.group_id,
  async (gid) => {
    mediaPool.value = [];
    if (!gid) return;
    mediaPoolLoading.value = true;
    try {
      const { data: res } = await queryMediaFavoriteList({
        group_id: gid,
        page: 1,
        page_size: 50,
      });
      mediaPool.value = res?.result?.rows || [];
    } catch {
      mediaPool.value = [];
    } finally {
      mediaPoolLoading.value = false;
    }
  },
);
const cycleDays = computed(() => {
  if (!form.dateRange || form.dateRange.length !== 2) return 0;
  return dayjs(form.dateRange[1]).diff(dayjs(form.dateRange[0]), "day") + 1;
});
const plannedArticles = computed(() =>
  cycleDays.value > 0 ? Number(form.daily_count) * cycleDays.value : 0,
);
const mediaPowerStat = computed(() => {
  const powers = mediaPool.value
    .map((m) => Number(m.media_power))
    .filter((p) => Number.isFinite(p));
  if (!powers.length) return null;
  const min = Math.min(...powers);
  const max = Math.max(...powers);
  const avg = powers.reduce((a, b) => a + b, 0) / powers.length;
  return { min, max, avg };
});
const estimatedCost = computed(() =>
  mediaPowerStat.value ? plannedArticles.value * mediaPowerStat.value.avg : 0,
);
const affordableArticles = computed(() =>
  mediaPowerStat.value && mediaPowerStat.value.avg > 0
    ? Math.floor(Number(form.total_budget) / mediaPowerStat.value.avg)
    : 0,
);
const costPct = computed(() => {
  const b = Number(form.total_budget);
  if (!b || b <= 0) return 0;
  return Math.round((estimatedCost.value / b) * 100);
});
const estimatedRemaining = computed(
  () => Number(form.total_budget) - estimatedCost.value,
);
const isOverBudget = computed(
  () =>
    mediaPowerStat.value !== null &&
    estimatedCost.value > Number(form.total_budget),
);

const genIdempotencyKey = () => {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function")
    return crypto.randomUUID();
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === "x" ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = {
      page: queryParams.page,
      page_size: queryParams.page_size,
    };
    if (queryParams.status) params.status = queryParams.status;
    const { data: res } = await querySmartPublishTaskList(params);
    const result = res?.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    dataList.value = [];
    dataListTotal.value = 0;
    showToastFail(error.err_msg || "获取任务列表失败");
  } finally {
    loading.value = false;
  }
}
const handleSearch = () => {
  queryParams.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.status = undefined;
  queryParams.page = 1;
  queryListData();
};

async function loadOptions() {
  optionsLoading.value = true;
  try {
    const [groupRes, classRes] = await Promise.allSettled([
      queryFavoriteGroupList(),
      queryArticleClassOptions(),
    ]);
    if (groupRes.status === "fulfilled")
      favoriteGroups.value = groupRes.value?.data?.result || [];
    if (classRes.status === "fulfilled")
      articleClassOptions.value = classRes.value?.data?.result || [];
  } finally {
    optionsLoading.value = false;
  }
}
async function loadBalance() {
  try {
    const { data: res } = await getTenantUserAccountInfo();
    accountBalance.value = parseFloat(res?.result?.balance) || 0;
    balanceLoaded.value = true;
  } catch {
    accountBalance.value = 0;
    balanceLoaded.value = false;
  }
}

const openCreateView = () => {
  Object.assign(form, {
    name: "",
    group_id: undefined,
    article_class_id: undefined,
    dateRange: [],
    daily_count: 1,
    dedup: false,
    total_budget: 500,
    remark: "",
  });
  formIdempotencyKey.value = genIdempotencyKey();
  viewMode.value = "create";
  loadBalance();
  if (!favoriteGroups.value.length || !articleClassOptions.value.length)
    loadOptions();
};
const backToList = () => {
  viewMode.value = "list";
};
const submitCreate = async () => {
  if (!form.name.trim()) return showToastFail("请输入任务名称");
  if (!form.group_id) return showToastFail("请选择媒体分组");
  if (!form.article_class_id) return showToastFail("请选择文章分类");
  if (!form.dateRange || form.dateRange.length !== 2)
    return showToastFail("请选择任务周期");
  const [start, end] = form.dateRange;
  const todayStart = dayjs().startOf("day").valueOf();
  if (dayjs(start).valueOf() < todayStart)
    return showToastFail("开始日期不能早于今天");
  if (dayjs(start).valueOf() > dayjs(end).valueOf())
    return showToastFail("开始日期需早于结束日期");
  if (dayjs(end).valueOf() > dayjs(start).add(3, "month").valueOf())
    return showToastFail("任务周期不能超过3个月");
  if (!form.daily_count || form.daily_count < 1)
    return showToastFail("每日发布篇数需 ≥ 1");
  if (!form.total_budget || form.total_budget < 500)
    return showToastFail("总预算算力不能少于500");
  if (balanceLoaded.value && Number(form.total_budget) > accountBalance.value) {
    return showToastFail(`预算不能超过可用算力 ${accountBalance.value}`);
  }
  submitting.value = true;
  showLoading("创建中...");
  try {
    await createSmartPublishTask({
      name: form.name.trim(),
      idempotency_key: formIdempotencyKey.value,
      group_id: Number(form.group_id),
      article_class_id: Number(form.article_class_id),
      start_time: start,
      end_time: end,
      daily_count: Number(form.daily_count),
      total_budget: Number(form.total_budget),
      dedup: form.dedup,
      remark: form.remark?.trim() || "",
    });
    showToastOk("任务创建成功");
    bus.emit("refresh-account-balance");
    viewMode.value = "list";
    queryParams.page = 1;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "创建失败");
  } finally {
    submitting.value = false;
  }
};

const openDetailView = (row: any) => {
  currentDetailId.value = row.id;
  viewMode.value = "detail";
  loadDetail(row.id);
};
async function loadDetail(id: number | string) {
  detailLoading.value = true;
  try {
    const { data: res } = await getSmartPublishTaskDetail(id);
    const result = res?.result || {};
    detailData.task = result.task || null;
    detailData.article_pool_total = result.article_pool_total ?? 0;
    detailData.media_pool_total = result.media_pool_total ?? 0;
    detailData.remaining_budget = result.remaining_budget ?? 0;
    detailData.items = Array.isArray(result.items) ? result.items : [];
  } catch (error: any) {
    showToastFail(error.err_msg || "获取任务详情失败");
    detailData.task = null;
    detailData.items = [];
  } finally {
    detailLoading.value = false;
  }
}

const handleCancelTask = async (task: any) => {
  let reason = "";
  try {
    const { value } = await ElMessageBox.prompt(
      "终止后将退回剩余预算算力，且不可恢复。",
      "终止任务",
      {
        confirmButtonText: "确认终止",
        cancelButtonText: "取消",
        confirmButtonType: "danger",
        inputType: "textarea",
        inputPlaceholder: "可填写终止原因，便于后续核对（选填）",
        inputValidator: () => true,
      },
    );
    reason = value || "";
  } catch {
    return;
  }
  showLoading("终止中...");
  try {
    await cancelSmartPublishTask(task.id, { cancel_reason: reason });
    showToastOk("已终止，剩余预算已退回");
    bus.emit("refresh-account-balance");
    if (viewMode.value === "detail" && currentDetailId.value === task.id) {
      loadDetail(task.id);
    } else {
      queryListData();
    }
  } catch (error: any) {
    showToastFail(error.err_msg || "终止失败");
  }
};

onMounted(() => {
  loadOptions();
  queryListData();
});
</script>

<style lang="scss" scoped>
.smart-publish-task {
  .view-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .content {
    overflow-y: auto;
  }

  .row-remark {
    margin-top: 2px;
    font-size: 12px;
    line-height: 16px;
    color: var(--el-text-color-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-text {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    font-weight: 500;
    line-height: 1;

    &::before {
      content: "";
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background-color: currentColor;
      flex-shrink: 0;
    }

    &.status-running {
      color: var(--el-color-warning);
    }

    &.status-processing {
      color: var(--el-color-primary);
    }

    &.status-done {
      color: var(--el-color-success);
    }

    &.status-canceled {
      color: var(--el-text-color-placeholder);
    }

    &.item-status-pending {
      color: var(--el-color-warning);
    }

    &.item-status-published {
      color: var(--el-color-success);
    }

    &.item-status-refunded {
      color: var(--el-text-color-placeholder);
    }
  }

  .row-unit {
    font-size: 12px;
    color: var(--el-text-color-secondary);

    em {
      font-style: normal;
      font-weight: 600;
      color: var(--el-color-danger);
    }
  }

  .pool-cell,
  .budget-cell {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 12px;
    line-height: 16px;

    strong {
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }

  .view-head {
    display: flex;
    align-items: center;
    gap: 12px;
    padding-bottom: 12px;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    .view-title {
      margin: 0;
      font-size: 16px;
      font-weight: 600;
      color: #303030;
    }

    .view-head-actions {
      margin-left: auto;
      display: flex;
      align-items: center;
      gap: 8px;
    }
  }

  .form-content {
    .form-wrapper {
      display: flex;
      gap: 24px;
      align-items: flex-start;
    }

    .task-form {
      flex: 1;
      min-width: 0;
      max-width: 640px;
    }

    .form-tip {
      margin-top: 4px;
      font-size: 12px;
      line-height: 1.5;
      color: var(--el-text-color-placeholder);
      margin-left: 10px;
    }

    .form-tip-inline {
      margin-left: 8px;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }

    .balance-tag {
      margin-left: 12px;
      font-size: 12px;
      color: var(--el-text-color-secondary);

      em {
        font-style: normal;
        font-weight: 600;
        color: var(--el-color-success);
      }

      &.is-insufficient em {
        color: var(--el-color-danger);
      }
    }

    .preview-card {
      flex-shrink: 0;
      width: 300px;
      padding: 16px;
      border-radius: 8px;
      background-color: var(--el-fill-color-light);
      position: sticky;
      top: 0;

      .preview-title {
        display: flex;
        align-items: center;
        gap: 6px;
        margin-bottom: 10px;
        font-size: 13px;
        font-weight: 600;
        color: var(--el-text-color-primary);
      }

      .preview-name {
        margin-bottom: 12px;
        padding: 8px 10px;
        border-radius: 6px;
        background-color: var(--el-bg-color);
        font-size: 14px;
        font-weight: 600;
        color: var(--el-color-primary);
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      .preview-section {
        padding: 10px 0;
        border-top: 1px dashed var(--el-border-color);

        .preview-section-label {
          margin-bottom: 8px;
          font-size: 12px;
          font-weight: 600;
          color: var(--el-text-color-secondary);
        }

        .preview-row {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 8px;
          min-height: 22px;
          font-size: 12px;

          span {
            color: var(--el-text-color-placeholder);
            flex-shrink: 0;
          }

          strong {
            font-weight: 600;
            color: var(--el-text-color-primary);
            text-align: right;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;

            &.em {
              color: var(--el-color-primary);
            }

            &.is-over {
              color: var(--el-color-danger);
            }
          }
        }
      }

      .preview-cost {
        .preview-bar {
          margin: 6px 0;
          height: 6px;
          border-radius: 3px;
          background-color: var(--el-fill-color-dark);
          overflow: hidden;

          .preview-bar-fill {
            height: 100%;
            border-radius: 3px;
            background-color: var(--el-color-primary);
            transition: width 0.3s ease;

            &.is-over {
              background-color: var(--el-color-danger);
            }
          }
        }
      }

      .preview-warn {
        margin-top: 4px;
        padding: 6px 8px;
        border-radius: 4px;
        background-color: var(--el-color-danger-light-9);
        font-size: 12px;
        line-height: 1.5;
        color: var(--el-color-danger);
      }

      .preview-note {
        margin-top: 4px;

        p {
          margin: 0;
          font-size: 12px;
          line-height: 1.6;
          color: var(--el-text-color-secondary);
        }
      }

      .preview-hint {
        margin-top: 4px;
        font-size: 12px;
        line-height: 1.5;
        color: var(--el-color-primary);
      }
    }
  }

  .detail-content {
    .dp-hero {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 36px;
      padding: 4px 2px 22px;
      margin-bottom: 24px;
      background-color: transparent;

      .dp-hero-left {
        position: relative;
        min-width: 0;
        flex: 1;
        padding-left: 14px;

        &::before {
          content: "";
          position: absolute;
          left: 0;
          top: 3px;
          width: 3px;
          height: 42px;
          border-radius: 2px;
          background-color: var(--el-color-primary);
        }

        .dp-hero-meta {
          display: flex;
          align-items: center;
          gap: 10px;

          .dp-hero-meta-dot {
            font-size: 12px;
            color: var(--el-text-color-placeholder);
          }
        }

        .dp-hero-name {
          margin: 9px 0 6px;
          font-size: 20px;
          font-weight: 650;
          line-height: 1.3;
          color: var(--el-text-color-primary);
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }

        .dp-hero-summary {
          font-size: 13px;
          color: var(--el-text-color-secondary);
        }
      }

      .dp-hero-right {
        display: flex;
        align-items: flex-start;
        gap: 34px;
        padding-top: 2px;
        flex-shrink: 0;

        .dp-hero-stat {
          min-width: 72px;
          text-align: right;

          .dp-hero-stat-value {
            font-size: 22px;
            font-weight: 700;
            line-height: 1.2;
            color: var(--el-text-color-primary);

            &.is-spent {
              color: var(--el-color-warning);
            }

            &.is-refund {
              color: var(--el-color-success);
            }
          }

          .dp-hero-stat-label {
            margin-top: 4px;
            font-size: 12px;
            color: var(--el-text-color-placeholder);
          }
        }

        .dp-hero-divider {
          display: none;
        }
      }
    }

    .dp-hero-remark {
      margin: -12px 0 24px;
      padding-left: 14px;
      font-size: 12px;
      line-height: 1.6;
      color: var(--el-text-color-secondary);
    }

    .dp-metrics {
      display: grid;
      grid-template-columns: repeat(4, 1fr);
      gap: 30px;
      margin-bottom: 30px;
    }

    .dp-metric {
      min-width: 0;
      padding: 14px 16px;
      border-radius: 10px;
      background-color: rgba(64, 158, 255, 0.035);

      &:nth-child(2) {
        background-color: rgba(230, 162, 60, 0.04);
      }

      &:nth-child(3) {
        background-color: rgba(103, 194, 58, 0.035);
      }

      &:nth-child(4) {
        background-color: rgba(144, 147, 255, 0.04);
      }

      .dp-metric-label {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }

      .dp-metric-num {
        margin: 8px 0 12px;
        font-size: 24px;
        font-weight: 700;
        line-height: 1.2;
        color: var(--el-text-color-primary);

        span {
          font-size: 13px;
          font-weight: 400;
          color: var(--el-text-color-placeholder);
        }

        &.dp-num-warning {
          color: var(--el-color-warning);
        }

        &.dp-num-success {
          color: var(--el-color-success);
        }
      }

      .dp-metric-foot {
        margin-top: 8px;
        font-size: 12px;
        line-height: 1.4;
        color: var(--el-text-color-placeholder);
      }
    }

    .dp-bar {
      height: 6px;
      border-radius: 3px;
      background-color: var(--el-fill-color-light);
      overflow: hidden;

      .dp-bar-fill {
        display: block;
        height: 100%;
        border-radius: 3px;
        transition:
          width 0.4s ease,
          background-color 0.3s ease;
      }

      .dp-bar-primary {
        background-color: var(--el-color-primary);
      }

      .dp-bar-warning {
        background-color: var(--el-color-warning);
      }

      .dp-bar-danger {
        background-color: var(--el-color-danger);
      }

      .dp-bar-success {
        background-color: var(--el-color-success);
      }
    }

    .dp-grid {
      display: grid;
      grid-template-columns: 1.4fr 1fr;
      gap: 56px;
      margin-bottom: 28px;
    }

    .dp-panel {
      min-width: 0;

      .dp-panel-title {
        display: flex;
        align-items: center;
        gap: 7px;
        margin-bottom: 16px;
        font-size: 14px;
        font-weight: 600;
        color: var(--el-text-color-primary);

        &::before {
          content: "";
          width: 6px;
          height: 6px;
          border-radius: 50%;
          background-color: var(--el-color-primary);
          flex-shrink: 0;
        }
      }
    }

    .dp-record-panel {
      margin-top: 14px;

      .dp-record-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 12px;
        margin-bottom: 10px;

        .dp-panel-title {
          margin-bottom: 0;
        }
      }

      .dp-record-summary {
        display: flex;
        align-items: center;
        gap: 12px;
        flex-shrink: 0;
        font-size: 12px;
        color: var(--el-text-color-placeholder);

        .is-published {
          color: var(--el-color-success);
        }

        .is-pending {
          color: var(--el-color-warning);
        }

        .is-refunded {
          color: var(--el-text-color-placeholder);
        }
      }

      .dp-record-table {
        margin-top: 2px;

        :deep(.el-table__header-wrapper th.el-table__cell) {
          color: var(--el-text-color-secondary);
          font-size: 12px;
          font-weight: 500;
        }

        :deep(.el-table__body-wrapper td.el-table__cell) {
          color: var(--el-text-color-secondary);
          font-size: 12px;
        }

        :deep(.el-table__inner-wrapper::before) {
          display: none;
        }

        .dp-record-title {
          font-size: 12px;
          vertical-align: baseline;
        }

        .dp-record-empty {
          color: var(--el-text-color-placeholder);
        }
      }

      .dp-record-empty-state {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 8px;
        min-height: 130px;
        color: var(--el-text-color-placeholder);
        font-size: 12px;

        .el-icon {
          font-size: 26px;
          color: var(--el-text-color-disabled);
        }
      }
    }

    .dp-fields {
      display: grid;
      gap: 12px 16px;

      &.dp-fields-3 {
        grid-template-columns: repeat(3, 1fr);
      }

      &.dp-fields-2 {
        grid-template-columns: repeat(2, 1fr);
      }

      .dp-field {
        min-width: 0;

        .dp-field-label {
          margin-bottom: 4px;
          font-size: 12px;
          color: var(--el-text-color-placeholder);
        }

        .dp-field-value {
          font-size: 13px;
          font-weight: 500;
          line-height: 1.4;
          color: var(--el-text-color-primary);
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }
    }

    .dp-cancel-reason {
      margin-top: 14px;
      padding-left: 10px;
      border-left: 2px solid var(--el-color-danger);
      font-size: 12px;
      line-height: 1.6;
      color: var(--el-color-danger);
    }
  }
}

@media (max-width: 1100px) {
  .smart-publish-task {
    .form-content .form-wrapper {
      flex-direction: column;
    }

    .form-content .preview-card {
      width: 100%;
      position: static;
    }

    .detail-content .dp-hero {
      flex-direction: column;
      align-items: flex-start;
      gap: 14px;
    }

    .detail-content .dp-metrics {
      grid-template-columns: repeat(2, 1fr);
    }

    .detail-content .dp-record-head {
      align-items: flex-start;
      flex-direction: column;
      gap: 8px;
    }

    .detail-content .dp-record-summary {
      flex-wrap: wrap;
    }

    .detail-content .dp-grid {
      grid-template-columns: 1fr;
      gap: 28px;
    }

    .detail-content .dp-fields.dp-fields-3 {
      grid-template-columns: repeat(2, 1fr);
    }
  }
}
</style>

<style lang="scss">
.spt-group-opt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.spt-group-opt-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.spt-group-opt-count {
  flex-shrink: 0;
  margin-left: 12px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
