<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="分类名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入分类名称"
            clearable
            style="width: 220px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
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
            <h5 class="container-label !mb-0">文章分类</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增分类</el-button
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
          :cell-style="{ padding: '5px 0' }"
          size="small"
        >
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column
            label="分类名称"
            prop="name"
            min-width="200"
            show-overflow-tooltip
            align="center"
          >
            <template #default="{ row }">
              <span class="name-link" @click="goArticleList(row)">{{
                row.name || "-"
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="文章数量" width="110" align="center">
            <template #default="{ row }">
              <span>{{ row.article_count ?? 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column label="剩余配额" width="120" align="center">
            <template #default="{ row }">
              <span
                v-if="row.remaining_count === -1 || row.remaining_count == null"
                class="quota-badge is-unlimited"
                >不限</span
              >
              <span
                v-else
                class="quota-badge"
                :class="row.remaining_count > 0 ? 'is-limited' : 'is-zero'"
              >
                剩余 {{ row.remaining_count }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="170" align="center">
            <template #default="{ row }">
              {{
                row.created_at
                  ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
                  : "-"
              }}
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="120"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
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
            :page-sizes="[10, 20, 30, 50, 100]"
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
      :title="dialogType === 1 ? '编辑分类' : '新增分类'"
      destroy-on-close
      append-to-body
      align-center
      width="480px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="分类名称" prop="name">
          <el-input
            v-model="form.name"
            placeholder="请输入分类名称"
            :maxlength="100"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="articleClass">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import {
  queryArticleClassList,
  createArticleClass,
  updateArticleClass,
  deleteArticleClass,
} from "@/api/biz/articleClass";

interface QueryParams {
  name: string;
  page: number;
  page_size: number;
}

interface FormData {
  id: string | number;
  name: string;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const queryParams = ref<QueryParams>({
  name: "",
  page: 1,
  page_size: 20,
});

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit: FormData = {
  id: "",
  name: "",
};
const form = reactive<FormData>({ ...formInit });
const rules = reactive<FormRules>({
  name: [
    { required: true, message: "请输入分类名称", trigger: "blur" },
    { max: 100, message: "分类名称最多 100 个字符", trigger: "blur" },
  ],
});

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    name: "",
    page: 1,
    page_size: 20,
  };
  queryListData();
};
const router = useRouter();
const goArticleList = (row: any) => {
  router.push({
    path: "/biz/articleCreation/articleList",
    query: { category_id: row.id },
  });
};
const openDialog = (row?: any) => {
  Object.assign(form, formInit);
  if (row) {
    dialogType.value = 1;
    form.id = row.id;
    form.name = row.name || "";
  } else {
    dialogType.value = 0;
  }
  dialogShow.value = true;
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
  try {
    if (dialogType.value === 1) {
      await updateArticleClass(form.id, { name: form.name });
      showToastOk("编辑成功");
    } else {
      await createArticleClass({ name: form.name });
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
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除分类「${row.name || ""}」？删除后不可恢复。`,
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
    await deleteArticleClass(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1) {
      queryParams.value.page -= 1;
    }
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
      if (params[key] === undefined || params[key] === "") {
        delete params[key];
      }
    });
    const { data: response } = await queryArticleClassList(params);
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

onMounted(() => {
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.name-link {
  color: var(--el-color-primary);
  font-weight: 500;
  cursor: pointer;
  transition: opacity 0.2s;

  &:hover {
    opacity: 0.75;
  }
}

.count-badge {
  display: inline-block;
  min-width: 32px;
  padding: 2px 10px;
  border-radius: 10px;
  background-color: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 12px;
  font-weight: 500;
}

.quota-badge {
  display: inline-block;
  padding: 5px 10px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1;

  &.is-unlimited {
    background-color: rgba(16, 185, 129, 0.1);
    color: #059669;
  }

  &.is-limited {
    background-color: rgba(245, 158, 11, 0.1);
    color: #d97706;
  }

  &.is-zero {
    background-color: var(--el-color-danger-light-9);
    color: var(--el-color-danger);
  }
}
</style>
