<template>
  <div class="creation-view-shell">
    <Transition name="creation-view" mode="out-in" @after-enter="focusCreationHeading">
      <div v-if="!creationViewOpen" key="task-list" class="vertical-layout page-table-layout creation-task-list">
        <!-- 查询表单 -->
        <div class="inline-form mb-10 flex">
          <el-form :inline="true" size="small">
            <el-form-item label="任务名称">
              <el-input v-model="queryParams.name" placeholder="请输入任务名称" clearable style="width: 200px"
                @clear="handleSearch" @keyup.enter.native="handleSearch" />
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 130px"
                @change="handleSearch">
                <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
              </el-select>
            </el-form-item>
            <el-form-item label="时间范围">
              <el-date-picker v-model="dateRange" type="daterange" value-format="YYYY-MM-DD" range-separator="-"
                start-placeholder="开始日期" end-placeholder="结束日期" :disabled-date="disabledFutureDate" style="width: 240px"
                @change="handleSearch" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
              <el-button icon="Refresh" @click="handleReset">重置</el-button>
            </el-form-item>
          </el-form>
          <div class="flex-1"></div>
        </div>

        <!-- 主内容区 -->
        <div class="main">
          <div class="content">
            <div class="container-head justify-between mb-[10px]">
              <div class="container-head-column">
                <h5 class="container-label !mb-0">AI 创作任务</h5>
              </div>
              <div class="container-head-actions flex items-center">
                <div v-if="taskListTimer !== undefined" class="task-polling-control">
                  <span class="task-polling-label" role="status">
                    <el-icon class="is-loading" aria-hidden="true"><Loading /></el-icon>自动刷新中
                  </span>
                  <el-button link type="primary" size="small" aria-label="关闭自动刷新" @click="disableTaskListPolling">关闭</el-button>
                </div>
                <el-button type="primary" icon="Plus" size="small" @click="openCreationView()">创建任务</el-button>
                <el-button icon="RefreshRight" circle size="small" @click="queryTaskList()" />
              </div>
            </div>

            <el-table v-loading="loading" :data="taskList" :cell-style="{ padding: '5px 0' }" size="small">
              <el-table-column type="index" label="序号" width="60" align="center" />
              <el-table-column label="任务名称" prop="name" min-width="160" align="center" show-overflow-tooltip>
                <template #default="{ row }">
                  <span class="font-medium">{{ row.name || "-" }}</span>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="100" align="center">
                <template #default="{ row }">
                  <span class="task-status" :class="statusMeta(row.status).cls">
                    <el-icon v-if="row.status === 2" class="is-loading task-status-loading">
                      <Loading />
                    </el-icon>
                    {{ statusMeta(row.status).text }}
                  </span>
                </template>
              </el-table-column>
              <el-table-column label="关键词" min-width="120" show-overflow-tooltip align="center">
                <template #default="{ row }">{{ row.keyword_text || "-" }}</template>
              </el-table-column>
              <el-table-column label="品牌命中词" min-width="120" show-overflow-tooltip align="center">
                <template #default="{ row }">{{ row.brand_keywords || "-" }}</template>
              </el-table-column>
              <el-table-column label="文章分类" min-width="120" show-overflow-tooltip align="center">
                <template #default="{ row }">{{ row.article_class_name || "-" }}</template>
              </el-table-column>
              <el-table-column label="是否引用知识库" width="110" align="center">
                <template #default="{ row }">
                  <div class="flex items-center justify-center">
                    <el-icon v-if="row.kb_id > 0" color="var(--el-color-success)" size="15">
                      <CircleCheckFilled />
                    </el-icon>
                    <el-icon v-else color="var(--el-text-color-placeholder)" size="15">
                      <CircleClose />
                    </el-icon>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="是否重写标题" width="110" align="center">
                <template #default="{ row }">
                  <div class="flex items-center justify-center">
                    <el-icon v-if="row.title_id > 0" color="var(--el-color-success)" size="15">
                      <CircleCheckFilled />
                    </el-icon>
                    <el-icon v-else color="var(--el-text-color-placeholder)" size="15">
                      <CircleClose />
                    </el-icon>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="图库候选图数" width="110" align="center">
                <template #default="{ row }">{{ row.image_count ?? 0 }}</template>
              </el-table-column>
              <el-table-column label="创作进度" width="90" align="center">
                <template #default="{ row }">{{ row.created_count ?? 0 }} / {{ row.article_count ?? 0 }}</template>
              </el-table-column>
              <el-table-column label="消耗算力" width="100" align="center">
                <template #default="{ row }">{{ row.consumption_power ?? 0 }}</template>
              </el-table-column>
              <el-table-column label="创建时间" width="160" align="center">
                <template #default="{ row }">
                  {{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}
                </template>
              </el-table-column>
              <el-table-column label="结束时间" width="160" align="center">
                <template #default="{ row }">
                  {{ row.end_time ? dayjs(row.end_time).format("YYYY-MM-DD HH:mm") : "-" }}
                </template>
              </el-table-column>
              <el-table-column label="任务耗时" width="110" align="center">
                <template #default="{ row }">
                  {{ formatDuration(row) }}
                </template>
              </el-table-column>
              <el-table-column label="备注" prop="remark" min-width="200" align="left" show-overflow-tooltip>
                <template #default="{ row }">{{ row.remark || "-" }}</template>
              </el-table-column>
              <el-table-column label="操作" width="184" align="center" fixed="right">
                <template #default="{ row }">
                  <template v-if="row.status === 3">
                    <el-button size="small" icon="View" link type="primary" :loading="taskArticlesViewer?.loadingTaskId === String(row.id)"
                      @click="taskArticlesViewer?.open(row.id, row.name)">查看文章</el-button>
                    <el-button size="small" icon="ArrowRight" link @click="openArticleManager(row)">文章管理</el-button>
                  </template>
                  <el-button size="small" icon="RefreshRight" link type="warning" @click="openRetryDialog(row)"
                    v-else-if="row.status === 4">重新执行</el-button>
                </template>
              </el-table-column>
            </el-table>

            <!-- 分页 -->
            <div class="footer-pagination-container">
              <el-pagination size="small" v-model:current-page="queryParams.page" v-model:page-size="queryParams.page_size"
                :page-sizes="[10, 20, 30, 50]" layout="total, sizes, prev, pager, next, jumper" :total="taskTotal"
                @size-change="() => queryTaskList()" @current-change="() => queryTaskList()" />
            </div>
          </div>
        </div>
      </div>
      <section v-else key="task-create" class="creation-workspace" aria-labelledby="creation-workspace-title">
        <header class="creation-workspace-header">
          <el-button text type="primary" icon="ArrowLeft" :disabled="submitLoading" @click="creationViewOpen = false">返回任务列表</el-button>
          <h1 id="creation-workspace-title" ref="creationHeading" tabindex="-1">创建 AI 创作任务</h1>
        </header>

        <div class="creation-workspace-body">
          <el-form ref="formRef" :model="form" :rules="rules" :disabled="submitLoading" label-position="top"
            class="creation-settings-panel" @submit.prevent>
            <h2 class="container-label">任务设置</h2>
            <el-row :gutter="15">
              <el-col :span="24">
                <el-form-item label="任务名称" prop="name">
                  <el-input v-model="form.name" :maxlength="32" show-word-limit
                    :placeholder="form.keyword_id ? `留空默认：${defaultCreationTaskName()}` : '留空时自动生成'" />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="蒸馏训练词" prop="keyword_id">
                  <el-select v-model="form.keyword_id" placeholder="请选择蒸馏训练词" style="width: 100%"
                    :loading="optionsLoading" :disabled="retryTopicsLoading" loading-text="选项加载中" @change="onKeywordChange">
                    <template #header>
                      <el-input v-model="keywordFilterText" placeholder="搜索蒸馏训练词" clearable>
                        <template #prefix><el-icon>
                            <Search />
                          </el-icon></template>
                      </el-input>
                    </template>
                    <el-option v-for="o in filteredKeywordOptions" :key="o.id" :label="o.label" :value="o.id">
                      <div class="kw-option">
                        <span class="kw-option-label">{{ o.label }}</span>
                        <span class="kw-option-count">{{ o.topic_count ?? 0 }} 条蒸馏选题</span>
                      </div>
                    </el-option>
                  </el-select>
                  <div class="form-hint">文章主题均基于该关键词创作，通常用于表示行业背景与核心覆盖词</div>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="企业知识库" prop="knowledge_base_id">
                  <el-select v-model="form.knowledge_base_id" placeholder="请选择模块化知识库" style="width: 100%"
                    :loading="optionsLoading" :disabled="optionsLoading || submitLoading" loading-text="选项加载中"
                    empty-text="没有匹配的模块化知识库" @change="onKnowledgeBaseChange">
                    <template #header>
                      <el-input v-model="kbFilterText" placeholder="搜索知识库" clearable>
                        <template #prefix><el-icon>
                            <Search />
                          </el-icon></template>
                      </el-input>
                    </template>
                    <el-option v-for="o in filteredKbOptions" :key="o.id" :label="o.label" :value="o.id" />
                  </el-select>
                  <div v-if="optionsError" class="form-hint is-error">
                    无法加载任务选项。<el-button type="primary" link size="small" @click="loadAllOptions(creationSession)">重新加载</el-button>
                  </div>
                  <div v-else class="form-hint">仅支持模块化知识库，归档知识库不能用于新任务。</div>
                </el-form-item>
              </el-col>
              <el-col :span="24" v-if="form.knowledge_base_id || knowledgeModuleError">
                <el-form-item label="创作参考模块" prop="knowledge_module_ids">
                  <div class="creation-material-choice">
                    <el-button type="primary" plain :loading="knowledgeModuleLoading" :disabled="!knowledgeModules.length || submitLoading"
                      @click="knowledgePickerShow = true">选择创作素材</el-button>
                    <span v-if="form.knowledge_module_ids.length" class="creation-material-count">已选 {{ form.knowledge_module_ids.length }} 项</span>
                    <span v-if="selectedKnowledgeModuleText" class="creation-material-names" :title="selectedKnowledgeModuleText">{{ selectedKnowledgeModuleText }}</span>
                  </div>
                  <div v-if="knowledgeModuleError" class="form-hint is-error">
                    {{ knowledgeModuleError }}
                    <el-button v-if="form.knowledge_base_id" type="primary" link size="small" @click="loadKnowledgeModules()">重新加载</el-button>
                  </div>
                  <div v-else-if="knowledgeModuleNotice" class="form-hint">{{ knowledgeModuleNotice }}</div>
                  <div v-else-if="!knowledgeModuleLoading && !eligibleKnowledgeModules.length" class="form-hint is-error">此知识库没有包含正文的模块，请编辑知识库或选择其他知识库。</div>
                  <div v-else class="form-hint">只有包含正文的模块可选，任务仅参考已选模块的正文。</div>
                </el-form-item>
              </el-col>
              <el-col v-if="loadedKnowledgeBaseId" :span="24">
                <details class="creation-writing-settings">
                  <summary>本次创作偏好（选填）</summary>
                  <p class="form-hint">默认沿用知识库设置，可为本次任务单独调整或清空，不会修改知识库。</p>
                  <KnowledgeWritingPreferences v-model:directions="form.creation_directions" v-model:copywriting-types="form.copywriting_types"
                    :disabled="submitLoading" />
                </details>
              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="内容创作指令" prop="content_instruction">
                  <el-select v-model="form.content_instruction" placeholder="使用默认指令创作文章" clearable style="width: 100%"
                    :loading="optionsLoading" loading-text="选项加载中">
                    <template #header>
                      <el-input v-model="contentFilterText" placeholder="搜索内容创作指令" clearable>
                        <template #prefix><el-icon>
                            <Search />
                          </el-icon></template>
                      </el-input>
                    </template>
                    <el-option v-for="o in filteredContentOptions" :key="o.id" :label="o.label" :value="o.id" />
                  </el-select>
                  <div class="form-hint">可用于约束文章创作风格/字数等，不选则使用系统默认指令创作文章</div>
                </el-form-item>

              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="标题创作指令" prop="title_instruction">
                  <el-select v-model="form.title_instruction" placeholder="不重写标题" clearable style="width: 100%"
                    :loading="optionsLoading" loading-text="选项加载中">
                    <template #header>
                      <el-input v-model="titleFilterText" placeholder="搜索标题创作指令" clearable>
                        <template #prefix><el-icon>
                            <Search />
                          </el-icon></template>
                      </el-input>
                    </template>
                    <el-option v-for="o in filteredTitleOptions" :key="o.id" :label="o.label" :value="o.id" />
                  </el-select>
                  <div class="form-hint">不重写标题：将使用选题作为文章标题</div>
                </el-form-item>

              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="文章分类" prop="article_class_id">
                  <el-select v-model="form.article_class_id" placeholder="自动创建分类" clearable style="width: 100%"
                    :loading="optionsLoading" loading-text="选项加载中">
                    <template #header>
                      <el-input v-model="classFilterText" placeholder="搜索文章分类" clearable>
                        <template #prefix><el-icon>
                            <Search />
                          </el-icon></template>
                      </el-input>
                    </template>
                    <el-option v-for="o in filteredClassOptions" :key="o.id" :label="o.label" :value="o.id" />
                  </el-select>
                  <div class="form-hint">不选择分类则按任务名称自动创建</div>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="创作数量（篇）" prop="count">
                  <el-input-number v-model="form.count" :min="1" :max="countMax" :step="1" step-strictly
                    controls-position="right" :disabled="!!selectedTopics.length" style="width: 100%" />
                  <div class="form-hint">每个任务最多创作50篇文章</div>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12">
                <el-form-item label="文章配图（选填）" prop="image_library_id">
                  <el-tree-select v-model="form.image_library_id" :data="materialFolderTree" :props="materialFolderProps"
                    node-key="id" filterable clearable check-strictly :render-after-expand="false" placeholder="不选则不提供额外插图"
                    :loading="optionsLoading" loading-text="选项加载中" empty-text="暂无素材目录" style="width: 100%"
                    @change="handleMaterialFolderChange" />
                  <div class="form-hint">所选图库只提供额外插图，与知识库图片分开；AI 决定用图及位置。</div>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12" v-if="form.image_library_id">
                <el-form-item label="图库候选图片数" prop="image_count">
                  <el-input-number v-model="form.image_count" :min="selectedMaterialFileCount > 0 ? 1 : 0"
                    :max="selectedMaterialFileCount" :step="1" step-strictly controls-position="right"
                    :disabled="selectedMaterialFileCount <= 0" style="width: 100%" />
                  <div class="form-hint" :class="{ 'is-error': selectedMaterialFileCount <= 0 }">{{ materialImageCountHint }}</div>
                </el-form-item>
              </el-col>
            </el-row>
          </el-form>

          <aside class="creation-topics-panel" aria-labelledby="creation-topics-title">
            <div class="creation-topics-header">
              <h2 id="creation-topics-title" class="container-label !mb-0">选题</h2>
              <el-button type="primary" size="small" icon="Plus"
                :disabled="!form.keyword_id || retryTopicsLoading || submitLoading" @click="openTopicDialog">选择选词</el-button>
            </div>
            <p v-if="currentTopicKeyword" class="creation-topics-keyword">当前训练词：{{ currentTopicKeyword }}</p>
            <p v-if="retryTopicsLoading" class="creation-topics-empty" role="status">正在加载原任务选词…</p>
            <template v-else-if="selectedTopics.length">
              <div class="creation-topics-summary">
                <span aria-live="polite">已选 {{ selectedTopics.length }} / {{ MAX_TOPICS }} 项</span>
                <el-button link size="small" :disabled="submitLoading" @click="clearTopicSelection">清空</el-button>
              </div>
              <ol class="creation-topics-list">
                <li v-for="(topic, index) in selectedTopics" :key="topic.id" class="creation-topic-row">
                  <span class="creation-topic-index" aria-hidden="true">{{ index + 1 }}</span>
                  <span class="creation-topic-title">{{ topic.label }}</span>
                  <el-button link size="small" :disabled="submitLoading" :aria-label="`移除选词：${topic.label}`" @click="removeTopic(topic.id)">移除</el-button>
                </li>
              </ol>
            </template>
            <div v-else class="creation-topics-empty">
              <p>{{ form.keyword_id ? "尚未手动选题" : "请先在左侧选择蒸馏训练词" }}</p>
              <small v-if="form.keyword_id">可以点击「选择选词」手动选题；不选时，系统按创作篇数从该关键词下自动选取。</small>
              <small v-else>选题将基于所选关键词。</small>
            </div>
          </aside>
        </div>

        <footer class="creation-submit-bar">
          <div class="footer-cost">
            <div class="footer-cost-main">
              <count-to class="footer-cost-num" :startVal="prevCost" :endVal="estimatedCost" :duration="600" :decimals="0"
                :separator="''" />
              <span class="footer-cost-unit">算力</span>
            </div>
            <div class="footer-cost-tip">第 2 篇起，每篇 +{{ pricing.per_article_price }}</div>
            <div v-if="estimatedCost > 0 && balanceLoading" class="footer-cost-tip" role="status">正在查询{{ balanceAccountLabel }}算力…</div>
            <div v-else-if="estimatedCost > 0 && balanceFailed" class="footer-cost-warn" role="alert">
              {{ balanceAccountLabel }}余额查询失败 <el-button type="primary" link size="small" @click="fetchBalance(creationSession)">重试</el-button>
            </div>
            <div v-else-if="insufficientBalance" class="footer-cost-warn">{{ balanceAccountLabel }}算力不足</div>
          </div>
          <div class="creation-submit-actions">
            <el-button :disabled="submitLoading" @click="creationViewOpen = false">取消</el-button>
            <el-button type="primary" :loading="submitLoading"
              :disabled="balanceBlocksSubmit || optionsLoading || optionsError || retryTopicsLoading || !canUseKnowledgeModules"
              @click="submitForm">创建任务</el-button>
          </div>
        </footer>
      </section>
    </Transition>

    <TaskArticlesViewer v-if="!creationViewOpen" ref="taskArticlesViewer" />
    <KnowledgeModulePickerDialog v-model="knowledgePickerShow" :modules="knowledgeModules"
      :selected-ids="form.knowledge_module_ids" @confirm="applyKnowledgeModules" />

    <!-- 选词选择对话框（分页多选，跨页保留） -->
    <el-dialog v-model="topicDialogShow" title="选择选词（可多选）" width="min(780px, calc(100vw - 32px))" append-to-body align-center>
      <el-input v-model="topicSearchText" class="topic-picker-search" placeholder="搜索选题内容" clearable size="small"
        @clear="onTopicSearch" @keyup.enter="onTopicSearch">
        <template #prefix><el-icon>
            <Search />
          </el-icon></template>
      </el-input>
      <el-table ref="topicTableRef" class="topic-picker-table" v-loading="topicLoading" :data="topicList" row-key="id"
        size="small" height="min(520px, 60vh)" @row-click="onTopicRowClick" @select="onTopicSelect" @select-all="onTopicSelectAll">
        <el-table-column type="selection" width="44" />
        <el-table-column type="index" label="序号" width="60" align="center" />
        <el-table-column label="选题内容" prop="label" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-for="(seg, i) in splitHighlight(row.label)" :key="i" :class="{ 'topic-hit': seg.hit }">{{
              seg.text }}</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" prop="created_at" width="152" align="center">
          <template #default="{ row }">{{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}</template>
        </el-table-column>
      </el-table>
      <div class="topic-dialog-pager">
        <span class="topic-selected-count">已选 {{ selectedTopics.length }} 项</span>
        <el-pagination size="small" v-model:current-page="topicQuery.page" v-model:page-size="topicQuery.page_size"
          :page-sizes="[10, 20, 50, 100]" :total="topicTotal" layout="prev, pager, next"
          @current-change="loadTopicOptions" />
      </div>
      <template #footer>
        <el-button @click="clearTopicSelection" :disabled="!selectedTopics.length">清空</el-button>
        <el-button @click="topicDialogShow = false">取消</el-button>
        <el-button type="primary" @click="confirmTopics">确定（{{ selectedTopics.length }}）</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="aiCreation">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import { CountTo } from "vue3-count-to";
import dayjs from "dayjs";
import { createAICreationTask, queryAICreationPricing, queryAICreationTaskList } from "@/api/biz/aiCreation";
import { getTenantAccountInfo, getTenantUserAccountInfo } from "@/api/tenantAccount";
import { getLocalStoreUserInfo } from "@/utils/auth";
import { queryKeywordOptions } from "@/api/biz/keyword";
import { queryTopicOptions, queryTopicsByIds } from "@/api/biz/topic";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import {
  queryKnowledgeBaseOptions, getKnowledgeBaseDetail, knowledgeModuleTypeLabel, parseWritingOptions,
  type KnowledgeBaseOption, type KnowledgeModuleDetail,
} from "@/api/biz/knowledgeBase";
import { queryCreationTemplateOptions } from "@/api/biz/creatingTemplate";
import { getUserCloudFolderTree } from "@/api/biz/userCloudFolder";
import { listToTreeOptimized } from "@/utils/array";
import bus from "@/utils/bus";
import KnowledgeWritingPreferences from "@/components/KnowledgeWritingPreferences/index.vue";
import KnowledgeModulePickerDialog from "./components/KnowledgeModulePickerDialog.vue";
import TaskArticlesViewer from "./components/TaskArticlesViewer.vue";

/** 创建任务表单数据 */
interface FormData {
  name: string;
  keyword_id: number | undefined;
  count: number;
  article_class_id: number | undefined;
  knowledge_base_id: number | undefined;
  knowledge_module_ids: string[];
  creation_directions: string[];
  copywriting_types: string[];
  image_library_id: number | undefined;
  image_count: number;
  content_instruction: number | undefined;
  title_instruction: number | undefined;
}

interface DirectoryNode {
  id: number;
  parent_id?: number;
  key?: string;
  label: string;
  file_count?: number | string;
  sort?: number;
  created_at?: string;
  children?: DirectoryNode[];
}

interface TopicSelection {
  id: number;
  label: string;
}

const router = useRouter();
const taskArticlesViewer = ref<InstanceType<typeof TaskArticlesViewer>>();

/** 列表加载状态 */
const loading = ref(false);
/** 提交按钮加载状态 */
const submitLoading = ref(false);
/** 表单实例引用 */
const formRef = ref<FormInstance>();

/** 在当前路由内切换任务列表和创建视图。 */
const creationViewOpen = ref(false);
const creationHeading = ref<HTMLElement>();
const focusCreationHeading = () => {
  if (creationViewOpen.value) creationHeading.value?.focus();
};
/** 表单初始值 */
const formInit: FormData = {
  name: "",
  keyword_id: undefined,
  count: 1,
  article_class_id: undefined,
  knowledge_base_id: undefined,
  knowledge_module_ids: [],
  creation_directions: [],
  copywriting_types: [],
  image_library_id: undefined,
  image_count: 0,
  content_instruction: undefined,
  title_instruction: undefined,
};
const form = reactive<FormData>({ ...formInit });
const rules = reactive<FormRules>({
  name: [
    { max: 32, message: "任务名称最多 32 个字符", trigger: "blur" },
  ],
  keyword_id: [{ required: true, message: "请选择关键词", trigger: "change" }],
  knowledge_base_id: [{ required: true, message: "请选择知识库", trigger: "change" }],
  knowledge_module_ids: [{ required: true, type: "array", min: 1, message: "请选择至少一个模块", trigger: "change" }],
  count: [{ required: true, message: "请输入创作数量", trigger: "blur" }],
});

/** 蒸馏训练词选项 */
const keywordOptions = ref<any[]>([]);

function defaultCreationTaskName() {
  const option = keywordOptions.value.find((item) => String(item.id) === String(form.keyword_id));
  const keyword = (typeof option?.label === "string" ? option.label.trim() : "") || "AI创作";
  const suffix = ` ${dayjs().format("M-D")}`;
  return Array.from(keyword).slice(0, 32 - suffix.length).join("").trimEnd() + suffix;
}
/** 文章分类选项 */
const articleClassOptions = ref<any[]>([]);
/** 知识库选项 */
const knowledgeBaseOptions = ref<KnowledgeBaseOption[]>([]);
const knowledgePickerShow = ref(false);
const knowledgeModules = ref<KnowledgeModuleDetail[]>([]);
const eligibleKnowledgeModules = ref<KnowledgeModuleDetail[]>([]);
const selectedKnowledgeModuleText = computed(() => {
  const ids = new Set(form.knowledge_module_ids);
  return eligibleKnowledgeModules.value.filter((module) => ids.has(module.id))
    .map((module) => `${module.section?.title || knowledgeModuleTypeLabel(module.type)} / ${module.title}`).join("、");
});
const applyKnowledgeModules = (ids: string[]) => {
  const eligible = new Set(eligibleKnowledgeModules.value.map((module) => module.id));
  form.knowledge_module_ids = [...new Set(ids)].filter((id) => eligible.has(id));
  formRef.value?.clearValidate("knowledge_module_ids");
};
const loadedKnowledgeBaseId = ref<number>();
const knowledgeModuleLoading = ref(false);
const knowledgeModuleError = ref("");
const knowledgeModuleNotice = ref("");
let knowledgeModuleRequest = 0;
let preferredModuleIds: string[] | undefined;
let preferredWritingOptions: { directions?: string[]; copywritingTypes?: string[] } | undefined;
let creationSession = 0;
let selectSingleKnowledgeBaseOnLoad = false;
const retryTopicsLoading = ref(false);
const canUseKnowledgeModules = computed(() => {
  const id = form.knowledge_base_id;
  const selected = form.knowledge_module_ids;
  return !knowledgeModuleLoading.value && !!id && loadedKnowledgeBaseId.value === id &&
    knowledgeBaseOptions.value.some((option) => option.id === id) && selected.length > 0 &&
    selected.every((moduleId) => eligibleKnowledgeModules.value.some((module) => module.id === moduleId));
});
/** 企业素材目录树选项 */
const materialFolderTree = ref<DirectoryNode[]>([]);
/** 企业素材目录树字段映射 */
const materialFolderProps = { value: "id", label: "label", children: "children" };
/** 创作模板选项（含 type：0 文章 / 1 标题） */
const templateOptions = ref<any[]>([]);
/** AI 创作定价（base_price 起始价 / per_article_price 每篇加价） */
const pricing = ref<{ base_price: number; per_article_price: number }>({ base_price: 0, per_article_price: 0 });
/** 数字滚动起始值（上一次的预计消耗，避免每次都从 0 滚动） */
const prevCost = ref(0);
/** 创建弹窗只按当前角色读取其对应账户的余额。 */
const accountBalance = ref<number | null>(null);
const balanceAccountLabel = ref("个人账户");
const balanceLoading = ref(false);
const balanceFailed = ref(false);

/** 选词弹窗显示状态 */
const topicDialogShow = ref(false);
/** 选词表格实例引用 */
const topicTableRef = ref<any>(null);
/** 选词列表加载状态 */
const topicLoading = ref(false);
/** 当前页选词列表 */
const topicList = ref<any[]>([]);
/** 选词总数 */
const topicTotal = ref(0);
/** 选词查询参数 */
const topicQuery = reactive({ page: 1, page_size: 100, keyword: "" });
const topicSearchText = ref("");
let topicOptionsRequestId = 0;
let loadedTopicOptionsKey = "";
/** 已选选词：以 id 为键的响应式 Map，作为跨页选择的唯一数据源 */
const selectedTopicMap = reactive<Map<number, TopicSelection>>(new Map());
/** 选题最多可选数量 */
const MAX_TOPICS = 50;

/** 任务列表查询参数 */
const queryParams = ref({ name: "", status: undefined as number | undefined, page: 1, page_size: 20 });
/** 创建时间范围 [start, end]，格式 YYYY-MM-DD */
const dateRange = ref<any>([]);
/** 任务列表 */
const taskList = ref<any[]>([]);
/** 任务总数 */
const taskTotal = ref(0);
/** 创建弹窗选项加载状态 */
const optionsLoading = ref(false);
const optionsError = ref(false);
let otherOptionsLoaded = false;

/** 任务状态映射：1待处理 2创作中 3完成 4失败 */
const STATUS_MAP: Record<number, { text: string; cls: string }> = {
  1: { text: "待处理", cls: "is-pending" },
  2: { text: "创作中", cls: "is-processing" },
  3: { text: "完成", cls: "is-done" },
  4: { text: "失败", cls: "is-failed" },
};
/** 状态筛选项 */
const statusOptions = [
  { value: 1, label: "待处理" },
  { value: 2, label: "创作中" },
  { value: 3, label: "完成" },
  { value: 4, label: "失败" },
];
/** 创作数量硬性上限 */
const MAX_COUNT = 50;

/** 各下拉的本地搜索关键字（数据全量返回，纯前端过滤） */
const keywordFilterText = ref("");
const kbFilterText = ref("");
const contentFilterText = ref("");
const titleFilterText = ref("");
const classFilterText = ref("");

/** 加价篇数（第 2 篇起） */
const extraCount = computed(() => Math.max(0, (form.count || 1) - 1));
/** 预计消耗算力：起始价 + 加价篇数 × 每篇加价 */
const estimatedCost = computed(
  () => pricing.value.base_price + extraCount.value * pricing.value.per_article_price,
);
// 预计消耗变化时，记录上一次的值作为滚动起始（避免每次从 0 滚动）
watch(estimatedCost, (_n: number, old: number | undefined) => {
  prevCost.value = old === undefined ? _n : Number(old) || 0;
});
/** 余额是否不足以支付预计消耗 */
const insufficientBalance = computed(() => accountBalance.value !== null && accountBalance.value < estimatedCost.value);
const balanceBlocksSubmit = computed(() => estimatedCost.value > 0 && (accountBalance.value === null || insufficientBalance.value));

/** 本地过滤后的蒸馏训练词选项 */
const filteredKeywordOptions = computed(() => {
  const q = keywordFilterText.value.trim().toLowerCase();
  if (!q) return keywordOptions.value;
  return keywordOptions.value.filter((o) => (o.label || "").toLowerCase().includes(q));
});
/** 本地过滤后的知识库选项 */
const filteredKbOptions = computed(() => {
  const q = kbFilterText.value.trim().toLowerCase();
  if (!q) return knowledgeBaseOptions.value;
  return knowledgeBaseOptions.value.filter((o) => (o.label || "").toLowerCase().includes(q));
});
/** 内容创作模板（type=0：文章） */
const contentTemplateOptions = computed(() => templateOptions.value.filter((o) => o.type === 0));
/** 标题创作模板（type=1：标题） */
const titleTemplateOptions = computed(() => templateOptions.value.filter((o) => o.type === 1));
/** 本地过滤后的内容创作指令选项 */
const filteredContentOptions = computed(() => {
  const q = contentFilterText.value.trim().toLowerCase();
  if (!q) return contentTemplateOptions.value;
  return contentTemplateOptions.value.filter((o) => (o.label || "").toLowerCase().includes(q));
});
/** 本地过滤后的标题创作指令选项 */
const filteredTitleOptions = computed(() => {
  const q = titleFilterText.value.trim().toLowerCase();
  if (!q) return titleTemplateOptions.value;
  return titleTemplateOptions.value.filter((o) => (o.label || "").toLowerCase().includes(q));
});
/** 本地过滤后的文章分类选项 */
const filteredClassOptions = computed(() => {
  const q = classFilterText.value.trim().toLowerCase();
  if (!q) return articleClassOptions.value;
  return articleClassOptions.value.filter((o) => (o.label || "").toLowerCase().includes(q));
});

/** 已选选词列表（用于展示与提交） */
const selectedTopics = computed(() => Array.from(selectedTopicMap.values()));
const currentTopicKeyword = computed(() => keywordOptions.value.find((item) => item.id === form.keyword_id)?.label || "");
// 选了选词时，创作数量锁定为选词数量
watch(
  () => selectedTopics.value.length,
  (n) => {
    if (n > 0) form.count = n;
  },
);
/** 创作数量上限：硬性不超过 50，且不超过当前关键词的问题数量（question_count） */
const countMax = computed(() => {
  if (!form.keyword_id) return MAX_COUNT;
  const kw = keywordOptions.value.find((o) => o.id === form.keyword_id);
  const qc = Number(kw?.question_count) || 0;
  return qc > 0 ? Math.min(MAX_COUNT, qc) : MAX_COUNT;
});
/** 当前选中的企业素材目录 */
const selectedMaterialFolder = computed(() => {
  if (!form.image_library_id) return undefined;
  const findNode = (nodes: DirectoryNode[]): DirectoryNode | undefined => {
    for (const node of nodes) {
      if (node.id === form.image_library_id) return node;
      if (node.children && node.children.length > 0) {
        const child = findNode(node.children);
        if (child) return child;
      }
    }
    return undefined;
  };
  return findNode(materialFolderTree.value);
});
/** 当前企业素材目录直系文件数量上限 */
const selectedMaterialFileCount = computed(() => {
  const fileCount = Number(selectedMaterialFolder.value?.file_count);
  return Number.isFinite(fileCount) && fileCount > 0 ? fileCount : 0;
});
/** 配图数量提示文案 */
const materialImageCountHint = computed(() => {
  if (selectedMaterialFileCount.value <= 0) return "当前目录暂无素材，请选择有素材的目录";
  return `最多提供 ${selectedMaterialFileCount.value} 张候选图，AI 不必全部使用`;
});
// 关键词切换导致上限变小时，把创作数量夹回上限内
watch(countMax, (m) => {
  if (!selectedTopics.value.length && form.count > m) form.count = m;
});

/** 任务状态文本与样式类（根据 status 取值） */
const statusMeta = computed(() => (s: number) => STATUS_MAP[s] || { text: "-", cls: "" });
/** 任务耗时（结束时间 - 创建时间），无结束时间返回 "-" */
const formatDuration = computed(() => (row: any) => {
  if (!row.end_time || !row.created_at) return "-";
  const ms = new Date(row.end_time).getTime() - new Date(row.created_at).getTime();
  if (!Number.isFinite(ms) || ms < 0) return "-";
  const total = Math.floor(ms / 1000);
  const d = Math.floor(total / 86400);
  const h = Math.floor((total % 86400) / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (d > 0) return `${d}天${h}小时`;
  if (h > 0) return `${h}小时${m}分`;
  if (m > 0) return `${m}分${s}秒`;
  return `${s}秒`;
});
/** 将选题内容按搜索关键字拆分为命中/非命中片段（用于高亮，不区分大小写） */
const splitHighlight = computed(() => (text: string) => {
  const q = (topicQuery.keyword || "").trim();
  if (!q || !text) return [{ text: text || "", hit: false }];
  const lower = text.toLowerCase();
  const ql = q.toLowerCase();
  const len = ql.length;
  const parts: { text: string; hit: boolean }[] = [];
  let from = 0;
  while (from < text.length) {
    const idx = lower.indexOf(ql, from);
    if (idx === -1) {
      parts.push({ text: text.slice(from), hit: false });
      break;
    }
    if (idx > from) parts.push({ text: text.slice(from, idx), hit: false });
    parts.push({ text: text.slice(idx, idx + len), hit: true });
    from = idx + len;
  }
  return parts;
});
/** 日期选择器禁用未来日期（最大不超过今天） */
const disabledFutureDate = computed(() => (date: Date) => date.getTime() > Date.now());

/** 对企业素材目录树按排序值和创建时间递归排序 */
const sortMaterialFolderTree = (nodes: DirectoryNode[]) => {
  nodes.sort((a, b) => {
    const sortDiff = (b.sort || 0) - (a.sort || 0);
    if (sortDiff !== 0) return sortDiff;
    return new Date(a.created_at || 0).getTime() - new Date(b.created_at || 0).getTime();
  });
  nodes.forEach((node) => {
    if (node.children && node.children.length > 0) sortMaterialFolderTree(node.children);
  });
};
/** 将企业素材目录平铺列表转换为 tree-select 可用树 */
const buildMaterialFolderTree = (list: any[]): DirectoryNode[] => {
  const tree = listToTreeOptimized(list) as DirectoryNode[];
  sortMaterialFolderTree(tree);
  return tree;
};
/** 解析任务记录中的选词 ID 列表 */
const parseTaskTopicIds = (topicIds: string | undefined) => {
  if (!topicIds || topicIds === "null") return [];
  try {
    const ids = JSON.parse(topicIds);
    if (!Array.isArray(ids)) return [];
    return ids.map((id) => Number(id)).filter((id) => Number.isFinite(id) && id > 0).slice(0, MAX_TOPICS);
  } catch {
    return [];
  }
};
/** 使用任务记录回填创建表单，并返回需要补齐名称的选词 ID */
const fillFormByTask = (row: any) => {
  const imageLibraryId = Number(row.image_id) || 0;
  Object.assign(form, {
    name: row.name || "",
    keyword_id: Number(row.keyword_ref_id) || undefined,
    count: Number(row.article_count) || 1,
    article_class_id: Number(row.article_class_id) || undefined,
    knowledge_base_id: Number(row.kb_id) || undefined,
    image_library_id: imageLibraryId > 0 ? imageLibraryId : undefined,
    image_count: imageLibraryId > 0 ? Number(row.image_count) || 0 : 0,
    content_instruction: Number(row.template_id) || undefined,
    title_instruction: Number(row.title_id) || undefined,
  });
  const topicIds = parseTaskTopicIds(row.topic_ids);
  return topicIds;
};

/** 更新跨页选中状态，返回该行最终应显示的勾选值。 */
const updateTopicSelection = (row: TopicSelection, checked: boolean) => {
  if (!checked) {
    selectedTopicMap.delete(row.id);
    return false;
  }
  if (!selectedTopicMap.has(row.id) && selectedTopicMap.size >= MAX_TOPICS) {
    showToastFail(`最多可选 ${MAX_TOPICS} 个选词`);
    return false;
  }
  selectedTopicMap.set(row.id, { id: row.id, label: row.label });
  return true;
};

const onTopicSelect = (selection: TopicSelection[], row: TopicSelection) => {
  const checked = selection.some((item) => item.id === row.id);
  if (updateTopicSelection(row, checked) !== checked) topicTableRef.value?.toggleRowSelection(row, false);
};

const onTopicRowClick = (row: TopicSelection, column: { type?: string } | null) => {
  if (column?.type === "selection") return; // 复选框由 select 事件处理，避免同一次点击切换两次。
  const checked = updateTopicSelection(row, !selectedTopicMap.has(row.id));
  topicTableRef.value?.toggleRowSelection(row, checked);
};
/** 当前页全选/全不选（自动选满到上限，超出部分回退） */
const onTopicSelectAll = (selection: any[]) => {
  const pageRows = topicList.value;
  if (!selection.length) {
    pageRows.forEach((r) => selectedTopicMap.delete(r.id));
    return;
  }
  const toAdd = pageRows.filter((r) => !selectedTopicMap.has(r.id));
  const remain = MAX_TOPICS - selectedTopicMap.size;
  const addable = remain > 0 ? toAdd.slice(0, remain) : [];
  addable.forEach((r) => selectedTopicMap.set(r.id, { id: r.id, label: r.label }));
  const overflow = toAdd.slice(addable.length);
  if (overflow.length) {
    overflow.forEach((r) => topicTableRef.value?.toggleRowSelection(r, false));
    showToastFail(`最多可选 ${MAX_TOPICS} 个选词`);
  }
};
/** 选题搜索：回到第一页重新加载 */
const onTopicSearch = () => {
  topicQuery.keyword = topicSearchText.value.trim();
  topicQuery.page = 1;
  loadTopicOptions();
};

/** 新任务或切换训练词时才重置结果和页码，关闭弹窗不重置。 */
function resetTopicQuery() {
  topicOptionsRequestId++;
  loadedTopicOptionsKey = "";
  topicQuery.page = 1;
  topicQuery.keyword = "";
  topicSearchText.value = "";
  topicList.value = [];
  topicTotal.value = 0;
  topicLoading.value = false;
}

/** 打开选词弹窗，恢复上次确认搜索的关键词和页码。 */
const openTopicDialog = () => {
  if (!form.keyword_id) {
    showToastFail("请先选择关键词");
    return;
  }
  topicSearchText.value = topicQuery.keyword;
  topicDialogShow.value = true;
  const key = topicOptionsKey();
  if (loadedTopicOptionsKey === key) restoreTopicTableSelection(key);
  else void loadTopicOptions();
};
/** 移除某个已选选词（同时取消当前页勾选） */
const removeTopic = (id: number) => {
  selectedTopicMap.delete(id);
  const row = topicList.value.find((r) => r.id === id);
  if (row) topicTableRef.value?.toggleRowSelection(row, false);
};
/** 清空已选选词 */
const clearTopicSelection = () => {
  selectedTopicMap.clear();
  topicTableRef.value?.clearSelection();
};
/** 确认选词（已实时写入 selectedTopicMap，关闭即可） */
const confirmTopics = () => {
  topicDialogShow.value = false;
};
/** 关键词变化时清空已选选词与搜索（不同关键词的选题不通用） */
const onKeywordChange = () => {
  selectedTopicMap.clear();
  resetTopicQuery();
  topicTableRef.value?.clearSelection();
  keywordFilterText.value = "";
};
/** 处理企业素材目录变化，并按目录素材数量初始化或夹紧配图数量 */
const handleMaterialFolderChange = () => {
  const maxCount = selectedMaterialFileCount.value;
  if (!form.image_library_id || maxCount <= 0) {
    form.image_count = 0;
    formRef.value?.clearValidate("image_count");
    return;
  }
  if ((form.image_count || 0) < 1) {
    form.image_count = 1;
    return;
  }
  if (form.image_count > maxCount) form.image_count = maxCount;
};

function resetKnowledgeModules() {
  knowledgeModuleRequest++;
  loadedKnowledgeBaseId.value = undefined;
  form.knowledge_module_ids = [];
  form.creation_directions = [];
  form.copywriting_types = [];
  knowledgePickerShow.value = false;
  knowledgeModules.value = [];
  eligibleKnowledgeModules.value = [];
  knowledgeModuleLoading.value = false;
  knowledgeModuleError.value = "";
  knowledgeModuleNotice.value = "";
  formRef.value?.clearValidate("knowledge_module_ids");
}

async function loadKnowledgeModules() {
  resetKnowledgeModules();
  const id = form.knowledge_base_id;
  if (!id || !creationViewOpen.value) return;
  const request = knowledgeModuleRequest;
  const isCurrent = () => request === knowledgeModuleRequest && creationViewOpen.value && form.knowledge_base_id === id;
  knowledgeModuleLoading.value = true;
  try {
    const { data } = await getKnowledgeBaseDetail(id);
    if (!isCurrent()) return;
    const detail = data?.result;
    if (!Array.isArray(detail?.modules)) throw new Error();
    knowledgeModules.value = detail.modules;
    const eligible = knowledgeModules.value.filter((module) =>
      module.id && typeof module.content === "string" && module.content.trim());
    const eligibleIds = eligible.map((module) => module.id);
    const retainedIds = preferredModuleIds?.filter((moduleId) => eligibleIds.includes(moduleId));
    eligibleKnowledgeModules.value = eligible;
    form.knowledge_module_ids = retainedIds ?? eligibleIds;
    form.creation_directions = preferredWritingOptions?.directions ?? parseWritingOptions(detail.creation_directions);
    form.copywriting_types = preferredWritingOptions?.copywritingTypes ?? parseWritingOptions(detail.copywriting_types);
    loadedKnowledgeBaseId.value = id;
    if (preferredModuleIds && retainedIds?.length !== preferredModuleIds.length) {
      knowledgeModuleNotice.value = eligibleIds.length
        ? "原任务的部分或全部模块已失效，请确认或重新选择。"
        : "原任务的模块已失效，此知识库没有可选模块，请选择其他知识库。";
    }
  } catch {
    if (isCurrent()) knowledgeModuleError.value = "无法加载知识库模块，请重试或更换知识库。";
  } finally {
    if (isCurrent()) knowledgeModuleLoading.value = false;
  }
}

function onKnowledgeBaseChange() {
  preferredModuleIds = undefined;
  preferredWritingOptions = undefined;
  loadKnowledgeModules();
}

watch(creationViewOpen, (open) => {
  if (!open) {
    creationSession++;
    topicDialogShow.value = false;
    retryTopicsLoading.value = false;
    preferredModuleIds = undefined;
    preferredWritingOptions = undefined;
    resetKnowledgeModules();
  }
}, { flush: "sync" });

/** 打开创建视图，或以失败任务为初始值重新执行。 */
const openCreationView = (row?: any) => {
  const session = ++creationSession;
  selectSingleKnowledgeBaseOnLoad = row === undefined;
  Object.assign(form, formInit);
  resetKnowledgeModules();
  selectedTopicMap.clear();
  resetTopicQuery();
  preferredModuleIds = undefined;
  kbFilterText.value = "";
  const topicIds = row ? fillFormByTask(row) : [];
  preferredWritingOptions = row ? {
    directions: Array.isArray(row.creation_directions) ? parseWritingOptions(row.creation_directions) : undefined,
    copywritingTypes: Array.isArray(row.copywriting_types) ? parseWritingOptions(row.copywriting_types) : undefined,
  } : undefined;
  if (Array.isArray(row?.knowledge_module_ids)) {
    const ids = row.knowledge_module_ids.filter((id: unknown): id is string => typeof id === "string" && !!id.trim());
    if (ids.length) preferredModuleIds = Array.from(new Set<string>(ids));
  }
  creationViewOpen.value = true;
  loadAllOptions(session);
  void fetchBalance(session);
  loadKnowledgeModules();
  retryTopicsLoading.value = topicIds.length > 0;
  if (topicIds.length) {
    loadRetryTopicLabels(topicIds, session).finally(() => {
      if (session === creationSession) retryTopicsLoading.value = false;
    });
  }
};
const openRetryDialog = (row: any) => openCreationView(row);
/** 提交创建任务 */
const submitForm = async () => {
  if (optionsLoading.value || optionsError.value || retryTopicsLoading.value || !canUseKnowledgeModules.value || balanceBlocksSubmit.value || submitLoading.value) return;
  const session = creationSession;
  const moduleRequest = knowledgeModuleRequest;
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  if (!creationViewOpen.value || session !== creationSession || moduleRequest !== knowledgeModuleRequest ||
      !canUseKnowledgeModules.value || balanceBlocksSubmit.value || submitLoading.value) return;
  const imageLibraryId = form.image_library_id || 0;
  const imageCount = imageLibraryId > 0 ? form.image_count || 0 : 0;
  if (imageLibraryId > 0 && selectedMaterialFileCount.value <= 0) {
    showToastFail("当前素材目录暂无可用配图");
    return;
  }
  if (imageLibraryId > 0 && imageCount < 1) {
    showToastFail("配图数量不能为 0");
    return;
  }
  if (imageLibraryId > 0 && imageCount > selectedMaterialFileCount.value) {
    showToastFail(`配图数量不能超过素材数量（${selectedMaterialFileCount.value}）`);
    return;
  }
  submitLoading.value = true;
  const payload = {
    name: form.name.trim() || defaultCreationTaskName(),
    keyword_id: form.keyword_id,
    count: form.count,
    article_class_id: form.article_class_id ?? 0,
    knowledge_base_id: form.knowledge_base_id || 0,
    knowledge_module_ids: [...new Set(form.knowledge_module_ids)],
    creation_directions: form.creation_directions,
    copywriting_types: form.copywriting_types,
    image_library_id: imageLibraryId,
    image_count: imageCount,
    content_instruction: form.content_instruction || 0,
    title_instruction: form.title_instruction || 0,
    topics_ids: selectedTopics.value.map((t) => t.id),
  };
  try {
    try {
      await ElMessageBox.confirm(
        `将创建 ${payload.count} 篇文章，预计消耗 ${estimatedCost.value} 算力。确认创建任务？`,
        "确认创建任务",
        {
          confirmButtonText: "确认创建",
          cancelButtonText: "返回修改",
          type: "warning",
          closeOnClickModal: false,
        },
      );
    } catch {
      return;
    }
    if (!creationViewOpen.value || session !== creationSession || moduleRequest !== knowledgeModuleRequest ||
        !canUseKnowledgeModules.value || balanceBlocksSubmit.value) return;
    showLoading("提交中...");
    await createAICreationTask(payload);
    showToastOk("创建成功");
    bus.emit("refresh-account-balance");
    creationViewOpen.value = false;
    queryParams.value.page = 1;
    queryTaskList();
  } catch (error: any) {
    showToastFail(error.err_msg || "创建失败");
  } finally {
    submitLoading.value = false;
  }
};

/** 需要编辑文章时才跳转到该任务对应的文章管理页。 */
const openArticleManager = (row: any) => {
  router.push({
    path: "/biz/articleCreation/articleList",
    query: { task_id: row.id },
  });
};
/** 搜索（回到第一页） */
const handleSearch = () => {
  queryParams.value.page = 1;
  queryTaskList();
};
/** 重置查询条件 */
const handleReset = () => {
  queryParams.value = { name: "", status: undefined, page: 1, page_size: 20 };
  dateRange.value = [];
  queryTaskList();
};

/** 租户管理员查租户余额；普通用户以及其他成员仍查个人余额。 */
async function fetchBalance(session: number) {
  const isCurrent = () => creationViewOpen.value && session === creationSession;
  if (!isCurrent()) return;
  accountBalance.value = null;
  balanceLoading.value = true;
  balanceFailed.value = false;
  try {
    const roles = String(getLocalStoreUserInfo()?.roles || "").split(",").map((role) => role.trim());
    const isTenantAdmin = roles.includes("tenant") || roles.includes("superTenant");
    balanceAccountLabel.value = isTenantAdmin ? "租户账户" : "个人账户";
    const { data: res } = await (isTenantAdmin ? getTenantAccountInfo() : getTenantUserAccountInfo());
    if (!isCurrent()) return;
    const value = res?.result?.balance;
    const balance = value === null || value === undefined || value === "" ? NaN : Number(value);
    if (!Number.isFinite(balance)) throw new Error("无效的账户余额");
    accountBalance.value = balance;
  } catch {
    if (isCurrent()) balanceFailed.value = true;
  } finally {
    if (isCurrent()) balanceLoading.value = false;
  }
}
/** 补齐重新执行任务中已选选词的展示名称 */
async function loadRetryTopicLabels(topicIds: number[], session: number) {
  if (!topicIds.length) return;
  let topics: any[] = [];
  try {
    const { data: response } = await queryTopicsByIds(topicIds);
    topics = Array.isArray(response.result) ? response.result : [];
  } catch {
    topics = [];
  }
  if (session !== creationSession || !creationViewOpen.value) return;
  const topicNameMap = new Map(topics.map((topic) => [Number(topic.id), topic.content]));
  topicIds.forEach((id) => selectedTopicMap.set(id, { id, label: topicNameMap.get(id) || "标题已失效" }));
}
function topicOptionsKey() {
  return JSON.stringify([form.keyword_id, topicQuery.keyword, topicQuery.page, topicQuery.page_size]);
}

function restoreTopicTableSelection(key: string) {
  void nextTick(() => {
    if (!topicDialogShow.value || key !== loadedTopicOptionsKey || key !== topicOptionsKey()) return;
    topicTableRef.value?.clearSelection();
    for (const row of topicList.value) {
      if (selectedTopicMap.has(row.id)) topicTableRef.value?.toggleRowSelection(row, true);
    }
  });
}

/** 加载选题选项并缓存当前页，避免旧请求覆盖后续搜索或翻页的结果。 */
async function loadTopicOptions() {
  if (!topicDialogShow.value || !form.keyword_id) return;
  const key = topicOptionsKey();
  const requestId = ++topicOptionsRequestId;
  const isCurrent = () => requestId === topicOptionsRequestId && topicDialogShow.value && key === topicOptionsKey();
  topicLoading.value = true;
  if (loadedTopicOptionsKey !== key) {
    loadedTopicOptionsKey = "";
    topicList.value = [];
  }
  try {
    const { data: response } = await queryTopicOptions({
      page: topicQuery.page,
      page_size: topicQuery.page_size,
      keyword_id: form.keyword_id,
      keyword: topicQuery.keyword || undefined,
    });
    if (!isCurrent()) return;
    const result = response.result || {};
    topicList.value = result.rows || [];
    topicTotal.value = result.total ?? 0;
    loadedTopicOptionsKey = key;
    restoreTopicTableSelection(key);
  } catch (error: any) {
    if (isCurrent()) showToastFail(error?.err_msg || "获取选题失败");
  } finally {
    if (requestId === topicOptionsRequestId) topicLoading.value = false;
  }
}
/** 加载所有下拉选项与定价 */
async function loadAllOptions(session: number) {
  optionsLoading.value = true;
  optionsError.value = false;
  try {
    const [kb, otherOptions] = await Promise.all([
      queryKnowledgeBaseOptions(),
      otherOptionsLoaded ? null : Promise.all([
        queryKeywordOptions(), queryArticleClassOptions(), queryCreationTemplateOptions(),
        queryAICreationPricing(), getUserCloudFolderTree({ with_file_count: true }),
      ]),
    ]);
    if (session !== creationSession) return;
    if (otherOptions) {
      const [kw, cls, tpl, price, folders] = otherOptions;
      keywordOptions.value = kw.data?.result || [];
      articleClassOptions.value = cls.data?.result || [];
      templateOptions.value = tpl.data?.result || [];
      if (price.data?.result) pricing.value = price.data.result;
      materialFolderTree.value = buildMaterialFolderTree(folders.data?.result || []);
      otherOptionsLoaded = true;
    }
    const kbOptions: KnowledgeBaseOption[] = Array.isArray(kb.data?.result) ? kb.data.result : [];
    knowledgeBaseOptions.value = kbOptions.map((option) => ({ ...option, id: Number(option.id) }));
    const id = form.knowledge_base_id;
    const shouldSelectSingle = selectSingleKnowledgeBaseOnLoad && !id && knowledgeBaseOptions.value.length === 1;
    selectSingleKnowledgeBaseOnLoad = false;
    if (shouldSelectSingle) {
      form.knowledge_base_id = knowledgeBaseOptions.value[0].id;
      onKnowledgeBaseChange();
    } else if (id && !knowledgeBaseOptions.value.some((option) => option.id === id)) {

      form.knowledge_base_id = undefined;
      resetKnowledgeModules();
      knowledgeModuleError.value = "原知识库不可用，请选择其他知识库。";
    }
  } catch (error: any) {
    if (session !== creationSession) return;
    optionsError.value = true;
    showToastFail(error?.err_msg || "获取选项失败");
  } finally {
    if (session === creationSession) optionsLoading.value = false;
  }
}
const TASK_LIST_POLL_INTERVAL_MS = 5000;
const TASK_LIST_POLL_WINDOW_MS = 24 * 60 * 60 * 1000;
const taskListTimer = ref<number>();
let taskListPollingDisabled = false;
let taskListRequestId = 0;
let taskListRequestRunning = false;
let taskPageActive = true;

function stopTaskListPolling() {
  if (taskListTimer.value === undefined) return;
  window.clearInterval(taskListTimer.value);
  taskListTimer.value = undefined;
}

function disableTaskListPolling() {
  taskListPollingDisabled = true;
  stopTaskListPolling();
}

function shouldPollTaskList() {
  if (taskListPollingDisabled || !taskPageActive || creationViewOpen.value) return false;
  const now = Date.now();
  return taskList.value.some((task) => {
    const status = Number(task.status);
    if ((status !== 1 && status !== 2) || !task.created_at) return false;
    const age = now - dayjs(task.created_at).valueOf();
    return age >= 0 && age < TASK_LIST_POLL_WINDOW_MS;
  });
}

// 新任务一般先进入待处理；过去 24 小时内的待处理和创作中任务都需要刷新。
function syncTaskListPolling() {
  if (!shouldPollTaskList()) {
    stopTaskListPolling();
    return;
  }
  if (taskListTimer.value !== undefined) return;
  taskListTimer.value = window.setInterval(() => {
    if (!shouldPollTaskList()) {
      stopTaskListPolling();
      return;
    }
    if (!taskListRequestRunning) void queryTaskList(true);
  }, TASK_LIST_POLL_INTERVAL_MS);
}

/** 查询任务列表；后台轮询不闪加载状态，也不覆盖后发的手动搜索和分页结果。 */
async function queryTaskList(silent = false) {
  const requestId = ++taskListRequestId;
  taskListRequestRunning = true;
  loading.value = !silent;
  try {
    const params: any = { ...queryParams.value };
    if (dateRange.value && dateRange.value.length === 2) {
      params.start_time = dateRange.value[0];
      params.end_time = dateRange.value[1];
    }
    Object.keys(params).forEach((k) => {
      if (params[k] === undefined || params[k] === "") delete params[k];
    });
    const { data: res } = await queryAICreationTaskList(params);
    if (requestId !== taskListRequestId || (silent && (taskListPollingDisabled || !taskPageActive || creationViewOpen.value))) return;
    const result = res?.result || {};
    taskList.value = result.rows || [];
    taskTotal.value = result.total ?? 0;
  } catch (error: any) {
    if (requestId !== taskListRequestId || silent) return;
    showToastFail(error?.err_msg || "获取任务列表失败");
    taskList.value = [];
    taskTotal.value = 0;
  } finally {
    if (requestId === taskListRequestId) {
      taskListRequestRunning = false;
      loading.value = false;
      syncTaskListPolling();
    }
  }
}

watch(creationViewOpen, syncTaskListPolling);
onActivated(() => {
  const returning = !taskPageActive;
  taskPageActive = true;
  if (returning && shouldPollTaskList() && !taskListRequestRunning) void queryTaskList(true);
  syncTaskListPolling();
});
onDeactivated(() => {
  taskPageActive = false;
  stopTaskListPolling();
});
onUnmounted(() => {
  taskPageActive = false;
  stopTaskListPolling();
});
onMounted(() => queryTaskList());
</script>

<style lang="scss" scoped>
.creation-material-choice { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 10px; width: 100%; min-width: 0; }
.creation-material-count { font-size: 13px; color: var(--el-text-color-primary); }
.creation-material-names { flex: 1 1 180px; min-width: 0; font-size: 12px; color: var(--el-text-color-secondary); overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }

.creation-writing-settings {
  margin-bottom: 14px;
  font-size: 13px;
  summary { cursor: pointer; color: var(--el-text-color-regular); font-weight: 600; }
  summary:focus-visible { outline: 2px solid var(--el-color-primary); outline-offset: 2px; }
  p { margin: 6px 0; }
}

.creation-view-shell, .creation-task-list { height: 100%; min-height: 0; }
.task-polling-control { display: inline-flex; align-items: center; gap: 6px; margin-right: 12px; color: var(--el-text-color-secondary); font-size: 12px; white-space: nowrap; }
.task-polling-label { display: inline-flex; align-items: center; gap: 4px; color: var(--el-color-warning); }
@media (prefers-reduced-motion: reduce) {
  .task-polling-label :deep(.is-loading) { animation: none; }
}
.creation-workspace {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  min-height: 0;
  box-sizing: border-box;
  padding: 12px clamp(10px, 1.25vw, 16px);
}
.creation-workspace-header, .creation-submit-bar {
  display: flex;
  flex: none;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding: 12px 16px;
  border-radius: 8px;
  background: var(--layout-card-container-bg-color);
}
.creation-workspace-header h1 { margin: 0; color: var(--el-text-color-primary); font-size: 17px; font-weight: 600; }
.creation-workspace-header h1:focus { outline: none; }
.creation-workspace-body {
  display: grid;
  flex: 1;
  grid-template-columns: minmax(0, 1.65fr) minmax(280px, 1fr);
  align-items: start;
  align-content: start;
  min-height: 0;
  gap: 12px;
  overflow-y: auto;
  scrollbar-gutter: stable;
}
.creation-settings-panel, .creation-topics-panel {
  min-width: 0;
  padding: 16px;
  border-radius: 8px;
  background: var(--layout-card-container-bg-color);
}
.creation-topics-panel { position: sticky; top: 0; }
.creation-submit-bar { justify-content: space-between; }
.creation-submit-actions { display: flex; align-items: center; gap: 8px; }
.creation-submit-actions .el-button + .el-button { margin-left: 0; }
.creation-view-enter-active, .creation-view-leave-active { transition: opacity 160ms ease, transform 160ms ease; }
.creation-view-enter-from, .creation-view-leave-to { opacity: 0; transform: translateY(4px); }
@media (prefers-reduced-motion: reduce) {
  .creation-view-enter-active, .creation-view-leave-active { transition: none; }
}
@media (max-width: 920px) {
  .creation-workspace-body { grid-template-columns: minmax(0, 1fr); }
  .creation-topics-panel { position: static; }
}

.form-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  line-height: 1.5;

  &.is-error {
    color: var(--el-color-danger);
  }
}

/* 关键词下拉项：左侧名称 + 右侧选题数量 */
.kw-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
}

.kw-option-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kw-option-count {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.creation-topics-header, .creation-topics-summary { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.creation-topics-keyword { margin: 8px 0 12px; color: var(--el-text-color-secondary); overflow-wrap: anywhere; font-size: 13px; }
.creation-topics-summary { margin-top: 10px; color: var(--el-text-color-secondary); font-size: 13px; }
.creation-topics-list { max-height: min(440px, 50vh); margin: 6px 0 0; padding: 0; overflow-y: auto; list-style: none; }
.creation-topic-row { display: flex; align-items: baseline; gap: 8px; padding: 9px 0; font-size: 13px; }
.creation-topic-row + .creation-topic-row { border-top: 1px solid var(--el-border-color-lighter); }
.creation-topic-index { flex: 0 0 20px; color: var(--el-text-color-secondary); font-variant-numeric: tabular-nums; }
.creation-topic-title { flex: 1; min-width: 0; color: var(--el-text-color-primary); line-height: 1.55; overflow-wrap: anywhere; }
.creation-topics-empty { margin: 12px 0 0; padding: 24px 8px; text-align: center; color: var(--el-text-color-secondary); font-size: 13px; }
.creation-topics-empty p { margin: 0 0 6px; color: var(--el-text-color-regular); font-weight: 500; }

/* 搜索命中文字高亮（红色） */
.topic-hit {
  color: var(--el-color-danger);
  font-weight: 600;
}

/* 页脚预计消耗和当前账户的余额状态 */
.footer-cost {
  .footer-cost-main {
    display: flex;
    align-items: baseline;
    gap: 4px;
  }

  .footer-cost-num {
    font-size: 20px;
    font-weight: 700;
    color: var(--el-color-danger);
    line-height: 1.1;
  }

  .footer-cost-unit {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .footer-cost-tip {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
  }

  .footer-cost-warn {
    font-size: 11px;
    color: var(--el-color-danger);
  }
}

.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

/* 任务状态徽标 */
.task-status {
  display: inline-flex;
  align-items: center;
  padding: 5px 10px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1;

  .task-status-loading {
    margin-right: 3px;
    font-size: 12px;
  }

  &.is-pending {
    background: rgba(245, 158, 11, 0.1);
    color: #d97706;
  }

  &.is-processing {
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }

  &.is-done {
    background: var(--el-color-success-light-9);
    color: var(--el-color-success);
  }

  &.is-failed {
    background: var(--el-color-danger-light-9);
    color: var(--el-color-danger);
  }
}

.topic-picker-search { width: min(100%, 320px); margin-bottom: 10px; }
.topic-picker-table :deep(.el-table__row) { cursor: pointer; }

.topic-dialog-pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
}

.topic-selected-count {
  font-size: 13px;
  color: var(--el-color-primary);
}
</style>
