<template>
  <div class="vertical-layout page-table-layout">
    <div class="main">
      <div class="content">
        <div class="container-head justify-between">
          <h5 class="container-label">部门列表</h5>
          <div>
            <el-button type="primary" @click="openNewDialog()"
              >创建部门</el-button
            >
            <el-button icon="Refresh" text @click="queryListData" />
          </div>
        </div>

        <el-table
          v-loading="loading"
          :data="dataList"
          row-key="id"
          default-expand-all
        >
          <el-table-column
            align="left"
            show-overflow-tooltip
            min-width="150"
            label="部门名称"
            prop="dept_name"
          />
          <el-table-column
            align="center"
            width="100"
            label="排序"
            prop="number"
          />
          <el-table-column
            align="center"
            show-overflow-tooltip
            min-width="100"
            label="部门编号"
            prop="dept_number"
          />
          <el-table-column
            align="center"
            width="120"
            label="联系电话"
            prop="tel"
          />
          <el-table-column align="center" width="180" label="创建时间">
            <template #default="{ row }">
              <span>{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column align="center" min-width="100" label="状态">
            <template #default="scope">
              <f-status-badge
                v-if="scope.row.status == 1"
                text="正常"
                type="success"
                plain
              />
              <f-status-badge
                v-if="scope.row.status == 2"
                text="停用"
                type="danger"
                plain
              />
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="260"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                size="small"
                link
                type="info"
                icon="CopyDocument"
                @click="openCopyDialog(row)"
                >复制</el-button
              >
              <el-button
                size="small"
                link
                type="primary"
                icon="Edit"
                @click="openEditDialog(row)"
                >修改</el-button
              >
              <el-button
                size="small"
                link
                type="danger"
                icon="Delete"
                @click="deleteSubmit(row)"
                >删除</el-button
              >
              <el-button
                size="small"
                link
                type="success"
                icon="Plus"
                @click="openNewDialog(row.id)"
                >子部门</el-button
              >
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog
      v-model="dialogShow"
      :title="dialogShowType == 0 ? '新增部门' : '编辑部门'"
      destroy-on-close
      append-to-body
      width="650px"
    >
      <el-form
        ref="ruleFormRef"
        :model="data.form"
        :rules="data.rules"
        label-width="100px"
      >
        <el-row>
          <el-col :span="12">
            <el-form-item label="上级部门" prop="parent_id">
              <el-tree-select
                check-strictly
                v-model="data.form.parent_id"
                node-key="id"
                :data="parentSelectTree"
                :render-after-expand="false"
                default-expand-all
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="显示排序" prop="number">
              <el-input-number
                v-model="data.form.number"
                :min="1"
                placeholder="排序"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="部门名称" prop="dept_name">
              <el-input
                v-model="data.form.dept_name"
                placeholder="请输入部门名称"
                :maxlength="32"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="部门编号" prop="dept_number">
              <el-input
                v-model="data.form.dept_number"
                placeholder="请输入部门编码"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话" prop="tel">
              <el-input v-model="data.form.tel" placeholder="请输入联系电话" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="部门负责人" prop="tel">
              <el-select
                v-model="data.form.person_charge_id"
                placeholder="请选择"
              >
              </el-select>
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
<script setup lang="ts" name="dept">
import { dayjs, ElMessageBox, FormInstance } from "element-plus";
import { createDept, editDept, delDept, deptList } from "@/api/system/dept";

const dataList = ref<any[]>([]);
const loading = ref<boolean>(false);
const dialogShow = ref<boolean>(false);
const dialogShowType = ref<number>(0);
let editId: any = null;
const ruleFormRef: any = ref<FormInstance>();
const initFormData = {
  parent_id: 0,
  number: 1,
  dept_name: "",
  dept_number: "",
  tel: "",
  person_charge_id: "",
};
const data = reactive({
  form: { ...initFormData },
  rules: {
    type: [{ required: true, message: "请选择", trigger: "blur" }],
    dept_name: [{ required: true, message: "请填写完整", trigger: "blur" }],
  },
});
const selectTree = ref<any[]>([{ id: 0, label: "根", value: 0, children: [] }]);

const excludeNode = (tree: any[], excludeId: number): any[] => {
  return tree
    .filter((node) => node.id !== excludeId)
    .map((node) => ({
      ...node,
      children: node.children ? excludeNode(node.children, excludeId) : [],
    }));
};

const parentSelectTree = ref<any[]>([
  { id: 0, label: "根", value: 0, children: [] },
]);

const openNewDialog = (parseId?: any) => {
  dialogShowType.value = 0;
  data.form = { ...initFormData };
  if (parseId) {
    data.form.parent_id = parseId;
  }
  parentSelectTree.value = [
    {
      id: 0,
      label: "根",
      value: 0,
      children: JSON.parse(JSON.stringify(selectTree.value[0].children)),
    },
  ];
  dialogShow.value = true;
};
const openEditDialog = (item: any) => {
  dialogShowType.value = 1;
  editId = item.id;
  data.form = {
    parent_id: item.parent_id,
    number: item.number,
    dept_name: item.dept_name,
    dept_number: item.dept_number,
    tel: item.tel,
    person_charge_id: item.person_charge_id == 0 ? "" : item.person_charge_id,
  };
  parentSelectTree.value = [
    {
      id: 0,
      label: "根",
      value: 0,
      children: excludeNode(selectTree.value[0].children, item.id),
    },
  ];
  dialogShow.value = true;
};
const openCopyDialog = (item: any) => {
  dialogShowType.value = 0;
  data.form = { ...initFormData };
  data.form.parent_id = item.parent_id;
  parentSelectTree.value = [
    {
      id: 0,
      label: "根",
      value: 0,
      children: JSON.parse(JSON.stringify(selectTree.value[0].children)),
    },
  ];
  dialogShow.value = true;
};
const treeHandler = (arr: any[], parseId: any) => {
  let list: any[] = [];
  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    if (item.parent_id == parseId) {
      list.push({
        ...item,
        label: item.dept_name,
        value: item.id,
        children: treeHandler(arr, item.id),
      });
    }
  }

  return list;
};
const submitForm = async () => {
  const validate = await ruleFormRef.value.validate((valid: any) => {
    return valid;
  });
  if (!validate) {
    return;
  }

  showLoading();
  let requestMethod: any = null;
  let form: any = { ...data.form };
  if (!form.person_charge_id) {
    delete form.person_charge_id;
  }

  if (dialogShowType.value == 0) {
    requestMethod = createDept(form);
  } else {
    requestMethod = editDept(editId, form);
  }

  try {
    const { data: response } = await requestMethod;
    showToastOk(response.msg);
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg);
  }
};
const deleteSubmit = async (item: any) => {
  try {
    await ElMessageBox.confirm("确认删除该数据?", "确认消息", {
      confirmButtonText: "确认",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch (error) {
    return;
  }

  showLoading("正在处理");
  try {
    const { data: response } = await delDept(item.id);
    showToastOk(response.msg);
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg);
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const { data: response } = await deptList();
    const rows = response.result || [];
    const tree = treeHandler(rows, 0);
    selectTree.value[0].children = tree;
    dataList.value = tree;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

queryListData();
</script>
<style lang="scss" scoped>
.dept {
  position: absolute;
  inset: 0;
  margin: 15px;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
}
.icon-select {
  height: 300px;
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  column-gap: 5px;
  row-gap: 5px;
  overflow-y: auto;
  .item {
    height: 30px;
    display: flex;
    justify-content: center;
    align-items: center;
    border: 1px solid #e3e3e3;
    border-radius: 2px;
    cursor: pointer;
    user-select: none;
    &:hover {
      opacity: 0.8;
    }
    &:active {
      opacity: 0.7;
    }
  }
}
</style>
