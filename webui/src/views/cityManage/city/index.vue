<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10">
      <el-form
        class="head-filter-container"
        :inline="true"
        @submit.prevent="queryListData"
      >
        <el-form-item label="城市名称">
          <el-input
            placeholder="全称、简称"
            v-model="queryParams.name"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="restart">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="main">
      <div class="content">
        <el-table v-loading="loading" :data="dataList" class="mt-10">
          <el-table-column
            show-overflow-tooltip
            min-width="150"
            label="城市ID"
            prop="code"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="拼音"
            prop="pinyin"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="简称"
            prop="abbreviation"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="名称"
            prop="name"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="全称"
            prop="full_name"
          />
          <el-table-column
            min-width="120"
            label="投票人数"
            align="center"
            prop="vote_count"
          />
          <el-table-column min-width="120" label="状态" align="center">
            <template #default="{ row }">
              <el-tag type="success" v-if="row.status == 1">已开通</el-tag>
              <el-tag type="danger" v-else>未开通</el-tag>
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="200"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button link @click="openEditDialog(row)" type="primary"
                >编辑
              </el-button>
              <el-button
                link
                @click="handlerSetDefaultCity(row)"
                type="primary"
                v-if="row.default != 1"
                >设为默认</el-button
              >
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[5, 10, 25, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="queryListData"
            @current-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogShow"
      title="编辑城市"
      destroy-on-close
      append-to-body
      width="750px"
    >
      <el-form
        ref="ruleFormRef"
        :model="formData.form"
        :rules="formData.rules"
        label-position="right"
        label-width="auto"
        @submit.native.prevent
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="城市名称" prop="name">
              <el-input
                v-model="formData.form.name"
                placeholder="请输入城市名称"
                maxlength="32"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="城市简称" prop="abbreviation">
              <el-input
                v-model="formData.form.abbreviation"
                placeholder="请输入城市简称"
                maxlength="32"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="城市全称" prop="full_name">
              <el-input
                v-model="formData.form.full_name"
                placeholder="请输入城市全称"
                maxlength="128"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="拼音" prop="pinyin">
              <el-input
                v-model="formData.form.pinyin"
                placeholder="请输入拼音"
                maxlength="128"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="城市状态" prop="status">
              <el-radio-group v-model="formData.form.status">
                <el-radio :value="2">未开通</el-radio>
                <el-radio :value="1">已开通</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogShow = false">取 消</el-button>
          <el-button type="primary" @click="submitForm">确认</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import { showToastFail, showLoading } from "@/components/f-toast";
import { FormInstance } from "element-plus";
import {
  createCityList,
  queryCityList,
  setDefaultCity,
  updateCityList,
} from "@/api/cityManage/city";

const dataListTotal: Ref<number> = ref(0);
const dataList: Ref<Array<any>> = ref([]);
const loading: Ref<boolean> = ref(false);
const queryParams: Ref = ref({
  page: 1,
  page_size: 50,
});

const dialogShow: Ref<boolean> = ref(false);
const ruleFormRef: Ref = ref<FormInstance>();
const initFormData = {
  name: "",
};
const formData = reactive({
  form: <any>JSON.parse(JSON.stringify(initFormData)),
  addVarForm: { name: "", desc: "" },
  rules: {
    name: [{ required: true, message: "请填写", trigger: "blur" }],
    abbreviation: [{ required: true, message: "请填写", trigger: "blur" }],
    full_name: [{ required: true, message: "请填写", trigger: "blur" }],
    pinyin: [{ required: true, message: "请填写", trigger: "blur" }],
  },
});

const restart = () => {
  dataListTotal.value = 0;
  dataList.value = [];
  queryParams.value = {
    page: 1,
    page_size: 50,
  };
  queryListData();
};
const openEditDialog = (item: any) => {
  formData.form.id = item.id;
  formData.form.name = item.name;
  formData.form.abbreviation = item.abbreviation;
  formData.form.full_name = item.full_name;
  formData.form.pinyin = item.pinyin;
  formData.form.code = item.code;
  formData.form.vote_count = item.vote_count;
  formData.form.status = item.status;
  formData.form.default = item.default;
  dialogShow.value = true;
};
const submitForm = async () => {
  const validate = await ruleFormRef.value.validate((valid: any) => {
    return valid;
  });
  if (!validate) {
    return;
  }

  showLoading();
  let form: any = { ...formData.form };
  try {
    const { data: response } = await updateCityList(form);
    showToastOk(response.msg);
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};
const handlerSetDefaultCity = async (item: any) => {
  showLoading();
  try {
    const { data: response } = await setDefaultCity({ id: item.id });
    showToastOk(response.msg);
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};
const handlerSyncCityData = async () => {
  let cityData: any[] = [];
  try {
    const response = await fetch("/city-data.json");
    if (!response.ok) {
      showToastFail("网络响应不正常");
      return;
    }
    cityData = await response.json();
  } catch (error: any) {
    showToastFail("下载同步数据文件失败: " + error.message);
    return;
  }
  console.log(cityData);

  showLoading("同步数据中...");
  for (let i = 0; i < cityData.length; i++) {
    const item = cityData[i];
    console.log(item.name);
    await handlerCityData(item);
  }
  showToastOk("同步完成");
  queryListData();
};
const handlerCityData = (item: any) => {
  return new Promise(async (resolve) => {
    try {
      await createCityList({
        name: item.name,
        code: item.code,
        abbreviation: item.abbreviation,
        full_name: item.full_name,
        pinyin: item.pinyin,
        status: 2,
        default: 0,
      });
      resolve(item);
    } catch (error) {
      resolve(null);
    }
  });
};

async function queryListData() {
  loading.value = true;
  try {
    let form = { ...queryParams.value };
    const { data: response } = await queryCityList(form);
    const rows = response.result.rows || [];
    dataList.value = rows;
    dataListTotal.value = response.result.total;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

queryListData();
</script>
<style lang="scss" scoped>
.list-scroll {
  width: 100%;
  display: flex;
  flex-wrap: wrap;
  margin-top: 5px;
  column-gap: 10px;
  row-gap: 10px;
  .item {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 10px 20px;
    border: 2px solid #13122b12;
    transition: all 0.5s;
    background-color: white;
    border-radius: 8px;
    position: relative;
    .label {
      font-size: 14px;
      color: #010101;
      line-height: 1.2;
      font-weight: 500;
    }
    .desc {
      font-size: 11px;
      display: flex;
      line-height: 1.2;
      margin-top: 5px;
    }
    .icon {
      position: absolute;
      top: -5px;
      right: -5px;
      cursor: pointer;
    }
  }
}
</style>
