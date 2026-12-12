<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入名称"
            clearable
            style="width: 160px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="行业领域">
          <el-select
            v-model="queryParams.industry_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[1]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="综合门户">
          <el-select
            v-model="queryParams.portal_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[2]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="所在地区">
          <el-select
            v-model="queryParams.region_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[3]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="收录情况">
          <el-select
            v-model="queryParams.inclusion_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[5]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="链接类型">
          <el-select
            v-model="queryParams.link_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[6]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="发稿时间">
          <el-select
            v-model="queryParams.speed_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[7]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="特殊行业">
          <el-select
            v-model="queryParams.special_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[8]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.status"
            placeholder="全部"
            clearable
            style="width: 100px"
            @change="handleSearch"
          >
            <el-option label="上架" :value="1" />
            <el-option label="下架" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">投稿媒体</h5>
          </div>
          <div class="container-head-actions flex items-center gap-[8px]">
            <div v-if="selection.length" class="batch-inline">
              <span class="batch-count">已选 {{ selection.length }} 项</span>
              <el-button
                size="small"
                type="success"
                :loading="batchLoading"
                @click="handleBatchStatus(1)"
                >批量上架</el-button
              >
              <el-button
                size="small"
                type="warning"
                :loading="batchLoading"
                @click="handleBatchStatus(0)"
                >批量下架</el-button
              >
              <el-button size="small" link @click="tableRef?.clearSelection()"
                >取消选择</el-button
              >
            </div>
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增媒体</el-button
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
          ref="tableRef"
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '5px 0' }"
          size="small"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="45" align="center" />
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column
            label="媒体名称"
            prop="name"
            min-width="140"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="行业领域"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(1, row.industry_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="综合门户"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              row.portal_option_id
                ? optionName(2, row.portal_option_id)
                : "其他门户"
            }}</template>
          </el-table-column>
          <el-table-column
            label="所在地区"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(3, row.region_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="收录情况"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(5, row.inclusion_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="链接类型"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(6, row.link_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="发稿时间"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(7, row.speed_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="特殊行业"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(8, row.special_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="高级选项"
            min-width="140"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              advancedOptionNames(row.advanced_option_ids)
            }}</template>
          </el-table-column>
          <el-table-column
            label="算力"
            prop="power"
            width="70"
            align="center"
          />
          <el-table-column label="排序" prop="sort" width="70" align="center">
            <template #default="{ row }">{{ row.sort || "0" }}</template>
          </el-table-column>
          <el-table-column
            label="百度PC"
            prop="pc_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="百度移动"
            prop="mobile_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="搜狗PC"
            prop="sogou_pc_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="搜狗移动"
            prop="sogou_mobile_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="360PC"
            prop="so360_pc_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="360移动"
            prop="so360_mobile_weight"
            width="80"
            align="center"
          />
          <el-table-column
            label="必应"
            prop="bing_weight"
            width="80"
            align="center"
          />
          <el-table-column label="出稿率" width="70" align="center">
            <template #default="{ row }">{{
              row.publish_rate != null ? row.publish_rate + "%" : "-"
            }}</template>
          </el-table-column>
          <el-table-column
            label="发稿时间"
            prop="publish_duration"
            width="80"
            align="center"
          >
            <template #default="{ row }">{{
              formatDuration(row.publish_duration)
            }}</template>
          </el-table-column>
          <el-table-column
            label="案例链接"
            min-width="110"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <el-link
                v-if="row.case_url"
                :href="row.case_url"
                target="_blank"
                type="primary"
                underline="never"
                >查看案例</el-link
              >
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column
            label="站点链接"
            min-width="110"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <el-link
                v-if="row.site_url"
                :href="row.site_url"
                target="_blank"
                type="primary"
                underline="never"
                >查看站点</el-link
              >
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80" align="center" fixed="right">
            <template #default="{ row }">
              <el-switch
                :model-value="row.status === 1"
                :loading="statusLoadingId === row.id"
                inline-prompt
                active-text="上架"
                inactive-text="下架"
                style="
                  --el-switch-on-color: var(--el-color-success);
                  --el-switch-off-color: var(--el-color-danger);
                "
                @change="handleToggleStatus(row)"
              />
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="200"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                size="small"
                icon="CopyDocument"
                link
                type="info"
                @click="openDialog(row, true)"
                >复制</el-button
              >
              <el-button
                size="small"
                icon="Edit"
                link
                type="primary"
                @click="openDialog(row)"
                >编辑</el-button
              >
              <el-button
                size="small"
                icon="Delete"
                link
                type="danger"
                @click="handleDelete(row)"
                >删除</el-button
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

    <el-dialog
      v-model="dialogShow"
      :title="dialogType === 1 ? '编辑媒体' : '新增媒体'"
      destroy-on-close
      append-to-body
      align-center
      width="780px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-row :gutter="15">
          <el-col :span="12">
            <el-form-item label="媒体名称" prop="name">
              <el-input
                v-model="form.name"
                :maxlength="100"
                show-word-limit
                placeholder="请输入媒体名称"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="算力" prop="power">
              <el-input-number
                v-model="form.power"
                :min="0"
                :max="999999"
                :precision="2"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
              <div class="power-quick">
                <span class="power-quick-label">快捷:</span>
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  class="power-quick-chip"
                  @click="form.power = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="(form.power || 0) / 100"
                  @update:model-value="
                    (v: number) => (form.power = Math.round(v * 100))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="power-quick-label">元</span>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="站点链接（目标站点地址）" prop="site_url">
              <div class="site-url-row">
                <el-input
                  v-model="form.site_url"
                  :maxlength="500"
                  placeholder="请输入站点链接"
                />
                <el-button
                  link
                  type="primary"
                  :loading="weightLoading"
                  @click="handleQueryWeights"
                  >获取权重</el-button
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="案例链接" prop="case_url">
              <el-input
                v-model="form.case_url"
                :maxlength="500"
                placeholder="请输入案例链接"
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="百度权重">
              <div class="weight-group">
                <div class="weight-group-item">
                  <span class="weight-group-label">PC</span>
                  <el-input-number
                    v-model="form.pc_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
                <div class="weight-group-item">
                  <span class="weight-group-label">移动</span>
                  <el-input-number
                    v-model="form.mobile_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="搜狗权重">
              <div class="weight-group">
                <div class="weight-group-item">
                  <span class="weight-group-label">PC</span>
                  <el-input-number
                    v-model="form.sogou_pc_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
                <div class="weight-group-item">
                  <span class="weight-group-label">移动</span>
                  <el-input-number
                    v-model="form.sogou_mobile_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="360权重">
              <div class="weight-group">
                <div class="weight-group-item">
                  <span class="weight-group-label">PC</span>
                  <el-input-number
                    v-model="form.so360_pc_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
                <div class="weight-group-item">
                  <span class="weight-group-label">移动</span>
                  <el-input-number
                    v-model="form.so360_mobile_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="必应权重">
              <div class="weight-group">
                <div class="weight-group-item">
                  <span class="weight-group-label">&nbsp;</span>
                  <el-input-number
                    v-model="form.bing_weight"
                    :min="0"
                    :max="10"
                    :step="1"
                    step-strictly
                    controls-position="right"
                    size="small"
                  />
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="出稿率(%)" prop="publish_rate">
              <el-input-number
                v-model="form.publish_rate"
                :min="0"
                :max="100"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="预计发稿时间(秒)" prop="publish_duration">
              <el-input-number
                v-model="form.publish_duration"
                :min="0"
                :max="9999999"
                :step="60"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
              <div class="duration-quick">
                <span
                  v-for="d in durationOptions"
                  :key="d.value"
                  class="duration-chip"
                  :class="{ active: form.publish_duration === d.value }"
                  @click="form.publish_duration = d.value"
                  >{{ d.label }}</span
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24" v-for="f in formSelectConfigs" :key="f.key">
            <el-form-item :label="f.label" :prop="f.key">
              <div class="form-tag-list">
                <span
                  class="form-tag"
                  :class="{ active: form[f.key] === undefined }"
                  @click="form[f.key] = undefined"
                  >不限</span
                >
                <span
                  class="form-tag"
                  v-for="o in optionGroups[f.type]"
                  :key="o.id"
                  :class="{ active: form[f.key] === o.id }"
                  @click="toggleFormTag(f.key, o.id)"
                  >{{ o.name }}</span
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="高级选项（多选）" prop="advanced_option_ids">
              <div class="form-tag-list">
                <span
                  class="form-tag"
                  v-for="o in optionGroups[9]"
                  :key="o.id"
                  :class="{ active: form.advanced_option_ids.includes(o.id) }"
                  @click="toggleFormMultiTag(o.id)"
                  >{{ o.name }}</span
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序（值大靠前）" prop="sort">
              <el-input-number
                v-model="form.sort"
                :min="0"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="备注" prop="remark">
              <el-input
                v-model="form.remark"
                type="textarea"
                :rows="2"
                :maxlength="500"
                show-word-limit
                placeholder="请输入备注"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitForm"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="submissionMedia">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import {
  querySubmissionMediaList,
  createSubmissionMedia,
  updateSubmissionMedia,
  toggleSubmissionMediaStatus,
  batchUpdateSubmissionMediaStatus,
  deleteSubmissionMedia,
} from "@/api/biz/submissionMedia";
import { queryAllSubmissionOptions } from "@/api/biz/submissionOption";

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const statusLoadingId = ref<number | string | null>(null);
const tableRef = ref();
const selection = ref<any[]>([]);
const batchLoading = ref(false);

const queryParams = ref({
  name: "",
  industry_option_id: undefined as number | undefined,
  portal_option_id: undefined as number | undefined,
  region_option_id: undefined as number | undefined,
  inclusion_option_id: undefined as number | undefined,
  link_option_id: undefined as number | undefined,
  speed_option_id: undefined as number | undefined,
  special_option_id: undefined as number | undefined,
  status: undefined as number | undefined,
  page: 1,
  page_size: 20,
});

const optionGroups = reactive<Record<number, any[]>>({
  1: [],
  2: [],
  3: [],
  5: [],
  6: [],
  7: [],
  8: [],
  9: [],
});

const formSelectConfigs = [
  { label: "行业领域", type: 1, key: "industry_option_id" },
  { label: "综合门户", type: 2, key: "portal_option_id" },
  { label: "所在地区", type: 3, key: "region_option_id" },
  { label: "收录情况", type: 5, key: "inclusion_option_id" },
  { label: "链接类型", type: 6, key: "link_option_id" },
  { label: "发稿时间", type: 7, key: "speed_option_id" },
  { label: "特殊行业", type: 8, key: "special_option_id" },
] as const;

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const weightLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit = {
  id: "" as any,
  name: "",
  power: 0,
  pc_weight: 0,
  mobile_weight: 0,
  sogou_pc_weight: 0,
  sogou_mobile_weight: 0,
  so360_pc_weight: 0,
  so360_mobile_weight: 0,
  bing_weight: 0,
  publish_rate: 0,
  publish_duration: 0,
  logo_url: "",
  sort: 0,
  case_url: "",
  site_url: "",
  industry_option_id: undefined as number | undefined,
  portal_option_id: undefined as number | undefined,
  region_option_id: undefined as number | undefined,
  inclusion_option_id: undefined as number | undefined,
  link_option_id: undefined as number | undefined,
  speed_option_id: undefined as number | undefined,
  special_option_id: undefined as number | undefined,
  advanced_option_ids: [] as number[],
  remark: "",
};
const form = reactive<any>({ ...formInit });
const rules = reactive<FormRules>({
  name: [{ required: true, message: "请输入媒体名称", trigger: "blur" }],
});

const optionName = (type: number, optionId: number | undefined): string => {
  if (!optionId) return "不限";
  const found = optionGroups[type]?.find((o) => o.id === optionId);
  return found?.name || "不限";
};

const advancedOptionNames = computed(() => (raw: any): string => {
  if (!raw) return "-";
  let ids: number[] = [];
  try {
    ids = typeof raw === "string" ? JSON.parse(raw) : [...raw];
  } catch {
    return "-";
  }
  if (!Array.isArray(ids) || !ids.length) return "-";
  return ids
    .map((id) => optionGroups[9]?.find((o) => o.id === id)?.name)
    .filter(Boolean)
    .join("、");
});

const formatDuration = computed(() => (seconds: number) => {
  if (seconds == null) return "-";
  if (seconds < 3600) return Math.ceil(seconds / 60) + "分钟";
  if (seconds < 86400) return Math.ceil((seconds / 3600) * 10) / 10 + "小时";
  return Math.ceil((seconds / 86400) * 10) / 10 + "天";
});

const durationOptions = [
  { label: "1小时", value: 3600 },
  { label: "2小时", value: 7200 },
  { label: "4小时", value: 14400 },
  { label: "8小时", value: 28800 },
  { label: "12小时", value: 43200 },
  { label: "1天", value: 86400 },
  { label: "2天", value: 172800 },
  { label: "3天", value: 259200 },
  { label: "7天", value: 604800 },
];

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    name: "",
    industry_option_id: undefined,
    portal_option_id: undefined,
    region_option_id: undefined,
    inclusion_option_id: undefined,
    link_option_id: undefined,
    speed_option_id: undefined,
    special_option_id: undefined,
    status: undefined,
    page: 1,
    page_size: 20,
  };
  queryListData();
};
const toggleFormTag = (key: string, value: number) => {
  form[key] = form[key] === value ? undefined : value;
};
const toggleFormMultiTag = (value: number) => {
  const idx = form.advanced_option_ids.indexOf(value);
  if (idx === -1) form.advanced_option_ids.push(value);
  else form.advanced_option_ids.splice(idx, 1);
};

const openDialog = (row?: any, isCopy = false) => {
  Object.assign(form, formInit);
  if (row) {
    dialogType.value = isCopy ? 0 : 1;
    Object.keys(formInit).forEach((key) => {
      if (isCopy && key === "id") return;
      if (key === "advanced_option_ids") {
        form[key] = row[key]
          ? typeof row[key] === "string"
            ? JSON.parse(row[key])
            : [...row[key]]
          : [];
      } else if (row[key] !== undefined && row[key] !== null) {
        form[key] = row[key];
      }
    });
  } else {
    dialogType.value = 0;
  }
  dialogShow.value = true;
};
const handleQueryWeights = async () => {
  if (!form.site_url) {
    showToastFail("请先填写站点链接");
    return;
  }
  let domain = form.site_url.trim();
  if (!/^https?:\/\//i.test(domain)) domain = "https://" + domain;
  try {
    domain = new URL(domain).hostname;
  } catch {}
  weightLoading.value = true;
  try {
    const url = `https://cn.apihz.cn/api/wangzhan/aizhanqz.php?id=10019026&key=764bc73edbe30c3fe1fd9980fc99f29e&domain=${encodeURIComponent(domain)}`;
    const res = await fetch(url);
    const data = await res.json();
    if (data.code !== 200) {
      showToastFail(data.msg || "获取权重失败");
      return;
    }
    form.pc_weight = Number(data.bdpcqz) || 0;
    form.mobile_weight = Number(data.bdmqz) || 0;
    form.sogou_pc_weight = Number(data.sgpcqz) || 0;
    form.sogou_mobile_weight = Number(data.sgmqz) || 0;
    form.so360_pc_weight = Number(data.sllpcqz) || 0;
    form.so360_mobile_weight = Number(data.sllmqz) || 0;
    form.bing_weight = Number(data.byqz) || 0;
    showToastOk("权重获取成功");
  } catch {
    showToastFail("获取权重失败");
  } finally {
    weightLoading.value = false;
  }
};
const submitForm = async () => {
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  submitLoading.value = true;
  showLoading("提交中...");
  const payload = { ...form };
  delete payload.id;
  try {
    if (dialogType.value === 1) {
      await updateSubmissionMedia(form.id, payload);
      showToastOk("编辑成功");
    } else {
      await createSubmissionMedia(payload);
      showToastOk("新增成功");
      queryParams.value.page = 1;
    }
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
  }
};
const handleToggleStatus = async (row: any) => {
  if (statusLoadingId.value !== null) return;
  const newStatus = row.status === 1 ? 0 : 1;
  const oldStatus = row.status;
  row.status = newStatus;
  statusLoadingId.value = row.id;
  try {
    await toggleSubmissionMediaStatus(row.id);
    showToastOk(newStatus === 1 ? "已上架" : "已下架");
  } catch (error: any) {
    row.status = oldStatus;
    showToastFail(error.err_msg || "操作失败");
  } finally {
    statusLoadingId.value = null;
  }
};
const handleSelectionChange = (val: any[]) => {
  selection.value = val;
};
const handleBatchStatus = async (status: 0 | 1) => {
  const ids = selection.value.map((r) => r.id);
  if (!ids.length) return;
  const action = status === 1 ? "上架" : "下架";
  try {
    await ElMessageBox.confirm(
      `确认将选中的 ${ids.length} 个媒体${action}？`,
      `批量${action}`,
      {
        confirmButtonText: `确认${action}`,
        cancelButtonText: "取消",
        type: status === 1 ? "success" : "warning",
        confirmButtonType: status === 1 ? "success" : "warning",
      },
    );
  } catch {
    return;
  }
  batchLoading.value = true;
  showLoading(`批量${action}中...`);
  try {
    await batchUpdateSubmissionMediaStatus({ ids, status });
    showToastOk(`批量${action}成功`);
    tableRef.value?.clearSelection();
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || `批量${action}失败`);
  } finally {
    batchLoading.value = false;
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除媒体「${row.name || ""}」？删除后不可恢复。`,
      "确认删除",
      {
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonType: "danger",
      },
    );
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteSubmissionMedia(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1)
      queryParams.value.page -= 1;
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await querySubmissionMediaList(params);
    const result = response.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadOptions() {
  try {
    const { data: res } = await queryAllSubmissionOptions();
    const rows = res?.result || [];
    Object.keys(optionGroups).forEach((type) => {
      optionGroups[Number(type)] = rows.filter(
        (r: any) => r.type === Number(type),
      );
    });
  } catch {}
}

onMounted(() => {
  loadOptions();
  queryListData();
});
</script>

<style lang="scss" scoped>
.form-tag-list {
  display: flex;
  flex-wrap: nowrap;
  gap: 8px;
  width: 100%;
  overflow-x: auto;
  scrollbar-width: none;
  padding: 2px 0 4px;

  &::-webkit-scrollbar {
    display: none;
  }
}

.form-tag {
  flex-shrink: 0;
  padding: 8px 14px;
  border-radius: 7px;
  font-size: 12px;
  color: var(--el-text-color-regular);
  background-color: #f5f7fa;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.3s;
  line-height: 1;

  &:hover {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }

  &.active {
    color: #fff;
    background-color: var(--el-color-primary);
  }
}

.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.power-quick {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
  flex-wrap: wrap;

  .power-quick-label {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
  }

  .power-quick-chip {
    padding: 6px;
    border-radius: 7px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    background-color: #f5f7fa;
    cursor: pointer;
    transition: all 0.15s;
    line-height: 1;

    &:hover {
      color: var(--el-color-primary);
      background-color: var(--el-color-primary-light-9);
    }
  }
}

.duration-quick {
  display: flex;
  flex-wrap: nowrap;
  gap: 6px;
  margin-top: 6px;
  overflow-x: auto;
  padding-bottom: 2px;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }

  .duration-chip {
    flex-shrink: 0;
    padding: 8px 8px;
    font-size: 11px;
    border-radius: 7px;
    color: var(--el-text-color-secondary);
    background-color: #f5f7fa;
    cursor: pointer;
    transition: all 0.15s;
    line-height: 1;

    &:hover {
      color: var(--el-color-primary);
      background-color: var(--el-color-primary-light-9);
    }

    &.active {
      color: var(--el-color-primary);
      background-color: var(--el-color-primary-light-9);
      font-weight: 500;
    }
  }
}

.weight-group {
  display: flex;
  gap: 6px;
  width: 100%;
}

.weight-group-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
  flex: 1;
  min-width: 0;

  :deep(.el-input-number) {
    width: 100%;
  }
}

.weight-group-label {
  font-size: 11px;
  line-height: 1;
  color: var(--el-text-color-placeholder);
}

.site-url-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;

  :deep(.el-input) {
    flex: 1;
  }
}

.batch-inline {
  display: flex;
  align-items: center;
  gap: 8px;
}

.batch-count {
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--el-color-primary);
  background-color: var(--el-color-primary-light-9);
  border-radius: 10px;
}
</style>
