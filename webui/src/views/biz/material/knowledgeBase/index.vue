<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form inline size="small">
        <el-form-item label="关键词">
          <el-input v-model="queryParams.keyword" placeholder="品牌/公司/命中词搜索" clearable style="width: 220px"
            @clear="handleSearch" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column"><h5 class="container-label !mb-0">企业知识库</h5></div>
          <div class="container-head-actions flex items-center">
            <el-button type="primary" icon="Plus" size="small" @click="openEditor()">新增知识库</el-button>
            <el-button icon="RefreshRight" circle size="small" aria-label="刷新知识库列表" @click="queryListData" />
          </div>
        </div>
        <el-table v-loading="loading" :data="dataList" :cell-style="{ padding: '5px 0' }" size="small">
          <el-table-column label="名称" prop="name" min-width="150" show-overflow-tooltip align="center">
            <template #default="{ row }">{{ row.name || "-" }}</template>
          </el-table-column>
          <el-table-column label="品牌简称" prop="brand_name" min-width="110" show-overflow-tooltip align="center">
            <template #default="{ row }">{{ row.brand_name || "-" }}</template>
          </el-table-column>
          <el-table-column label="公司名" prop="company_name" min-width="170" show-overflow-tooltip align="center">
            <template #default="{ row }">{{ row.company_name || "-" }}</template>
          </el-table-column>
          <el-table-column label="品牌命中词" min-width="190">
            <template #default="{ row }">
              <div v-if="row.brand_keywords" class="kb-tags">
                <el-tag v-for="(kw, i) in splitList(row.brand_keywords)" :key="i" size="small">{{ kw }}</el-tag>
              </div>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="资料模块" width="108" align="center">
            <template #default="{ row }">
              <span>{{ row.module_count ?? 0 }} 个模块</span>
            </template>
          </el-table-column>
          <el-table-column label="使用次数" width="90" align="center">
            <template #default="{ row }">{{ row.referenced_count ?? 0 }}</template>
          </el-table-column>
          <el-table-column label="创建时间" width="160" align="center">
            <template #default="{ row }">{{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}</template>
          </el-table-column>
          <el-table-column label="操作" width="180" align="center" fixed="right">
            <template #default="{ row }">
              <el-button size="small" icon="View" link type="primary" @click="openDetail(row.id)">查看</el-button>
                <el-button size="small" icon="Edit" link type="primary" @click="openEditor(row.id)">编辑</el-button>
                <el-button size="small" icon="Delete" link type="danger" @click="handleDelete(row)">删除</el-button>
                <el-dropdown class="kb-row-more" trigger="click">
                  <el-button size="small" icon="Files" link type="info">更多</el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item @click="handleCopy(row.id)">复制知识库文本</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination size="small" v-model:current-page="queryParams.page" v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]" layout="total, sizes, prev, pager, next, jumper" :total="dataListTotal"
            @size-change="queryListData" @current-change="queryListData" />
        </div>
      </div>
    </div>

    <KbDetailDialog v-model="detailShow" :kb-id="detailId" />
  </div>
</template>

<script setup lang="ts" name="knowledgeBase">
import { ElMessageBox } from "element-plus";
import dayjs from "dayjs";
import {
  queryKnowledgeBaseList, getKnowledgeBaseDetail, deleteKnowledgeBase, knowledgeBaseEditorPath, parseWritingOptions, type KnowledgeModuleDetail,
} from "@/api/biz/knowledgeBase";
import { showToastOk, showToastFail, showToastError, showLoading } from "@/components/f-toast";
import KbDetailDialog from "../../articleCreation/articleList/components/KbDetailDialog.vue";

const router = useRouter();
const route = useRoute();
const listPath = route.path;
const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const queryParams = ref({ page: 1, page_size: 20, keyword: "" });
let listRequest = 0;

const detailShow = ref(false);
const detailId = ref<string | number>("");

const splitList = (value?: string) => (value || "").split(/[,，]/).map((part) => part.trim()).filter(Boolean);
const openEditor = (id?: string | number) => {
  if (!router.getRoutes().some((item) => item.path === knowledgeBaseEditorPath)) {
    showToastFail("知识库编辑页面尚未分配，请联系管理员");
    return;
  }
  return router.push({
    path: knowledgeBaseEditorPath,
    query: id === undefined ? undefined : { id: String(id) },
  });
};
const openDetail = (id: string | number) => {
  detailId.value = id;
  detailShow.value = true;
};
const handleCopy = async (id: string | number) => {
  try {
    const { data } = await getKnowledgeBaseDetail(id);
    const detail = data?.result;
    if (!Array.isArray(detail?.modules)) throw new Error();
    await navigator.clipboard.writeText(JSON.stringify({
      name: detail.name, company_name: detail.company_name, brand_name: detail.brand_name,
      brand_keywords: splitList(detail.brand_keywords),
      creation_directions: parseWritingOptions(detail.creation_directions),
      copywriting_types: parseWritingOptions(detail.copywriting_types),
      modules: detail.modules.map(({ type, title, content, section }: KnowledgeModuleDetail) => ({ type, title, content, section })),
    }));
    showToastOk("已复制知识库文本，不含图片");
  } catch {
    showToastFail("复制失败，请检查知识库状态和剪贴板权限");
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(`确认删除知识库「${row.name || ""}」？删除后不可恢复。`, "确认删除",
      { confirmButtonText: "确认删除", cancelButtonText: "取消", type: "warning" });
  } catch { return; }
  showLoading("删除中...");
  try {
    await deleteKnowledgeBase(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1) queryParams.value.page--;
    queryListData();
  } catch (error: any) {
    showToastError(error?.err_msg || "删除失败");
  }
};
const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = { page: 1, page_size: 20, keyword: "" };
  queryListData();
};
async function queryListData() {
  const request = ++listRequest;
  loading.value = true;
  try {
    const { keyword, ...params } = queryParams.value;
    const { data } = await queryKnowledgeBaseList({ ...params, keyword: keyword.trim() || undefined });
    if (request !== listRequest) return;
    dataList.value = data?.result?.rows || [];
    dataListTotal.value = data?.result?.total ?? 0;
  } catch (error: any) {
    if (request !== listRequest) return;
    showToastFail(error?.err_msg || "获取列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    if (request === listRequest) loading.value = false;
  }
}
watch(() => route.path, (path) => {
  if (path === listPath) queryListData();
});
onMounted(queryListData);
</script>

<style lang="scss" scoped>
.kb-tags { display: flex; flex-wrap: wrap; gap: 8px; }
.kb-archive-status { color: var(--el-text-color-secondary); }
.kb-row-more { margin-left: 12px; vertical-align: middle; }
</style>
