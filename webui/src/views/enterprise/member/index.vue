<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10">
      <el-form :inline="true">
        <el-form-item label="姓名">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入姓名"
            :maxlength="16"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
          />
        </el-form-item>
        <el-form-item label="联系电话">
          <el-input
            v-model="queryParams.phone"
            placeholder="请输入联系电话"
            :maxlength="11"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="handleResetSearch">重置</el-button>
          <el-button icon="User" @click="openIdleUserDialog"
            >查看闲置用户</el-button
          >
        </el-form-item>
      </el-form>
    </div>

    <div class="split-contaner">
      <el-splitter class="splitter">
        <el-splitter-panel>
          <div class="panel">
            <div class="dept-list">
              <div class="container-head justify-between">
                <h5 class="container-label !mb-[10px]">部门</h5>
                <el-button icon="Refresh" text @click="handleResetDept" />
              </div>
              <el-tree
                ref="deptTreeRef"
                :data="deptListTree"
                :props="{ label: 'dept_name', children: 'children' }"
                node-key="id"
                :highlight-current="true"
                :expand-on-click-node="false"
                @node-click="handleDeptClick"
                default-expand-all
              />
            </div>
          </div>
        </el-splitter-panel>
        <el-splitter-panel style="padding: 10px 15px" min="70%" size="80%">
          <div class="panel">
            <div class="container-head justify-between">
              <h5 class="container-label">人员列表</h5>
              <div>
                <el-button type="primary" @click="openNewDialog()"
                  >新增成员</el-button
                >
                <el-button icon="Refresh" text @click="queryListData" />
              </div>
            </div>

            <el-table v-loading="loading" :data="dataList" row-key="id">
              <el-table-column
                align="center"
                width="60"
                label="序号"
                type="index"
              />
              <el-table-column align="center" width="100" label="头像">
                <template #default="{ row }">
                  <f-image
                    :src="row.avatar"
                    preview
                    adminAvatar
                    class="w-[30px] h-[30px]"
                  />
                </template>
              </el-table-column>
              <el-table-column
                show-overflow-tooltip
                min-width="120"
                label="姓名"
                prop="name"
                align="center"
              />
              <el-table-column
                v-if="!queryParams.dept_id"
                show-overflow-tooltip
                min-width="120"
                label="所属部门"
                prop="dept_name"
                align="center"
              />
              <el-table-column align="center" min-width="200" label="角色列表">
                <template #default="{ row }">
                  <span v-if="!row.auth_roles?.length">无</span>
                  <div
                    class="flex justify-center flex-wrap gap-x-[5px] gap-y-[5px]"
                  >
                    <el-popover
                      v-for="role in row.auth_roles"
                      :key="role.alias"
                      placement="top"
                      :width="260"
                      trigger="click"
                    >
                      <template #reference>
                        <span
                          class="role-tag role-in"
                          style="cursor: pointer"
                          >{{ role.label }}</span
                        >
                      </template>
                      <div class="role-popover">
                        <div class="role-popover-row">
                          <span class="role-popover-label">角色名称</span>
                          <span class="role-popover-value">{{
                            role.label
                          }}</span>
                        </div>
                        <div class="role-popover-row">
                          <span class="role-popover-label">角色标识</span>
                          <span
                            class="role-popover-value role-popover-value--mono"
                            >{{ role.alias }}</span
                          >
                        </div>
                        <div class="role-popover-row" v-if="role.describe">
                          <span class="role-popover-label">角色描述</span>
                          <span class="role-popover-value">{{
                            role.describe
                          }}</span>
                        </div>
                      </div>
                    </el-popover>
                  </div>
                </template>
              </el-table-column>
              <el-table-column
                min-width="150"
                label="用户名/账号/凭证"
                prop="phone"
                align="center"
              />
              <el-table-column
                show-overflow-tooltip
                min-width="80"
                label="工号"
                prop="number"
              />
              <el-table-column
                min-width="160"
                show-overflow-tooltip
                label="身份证号"
                prop="id_card"
              />
              <el-table-column min-width="200" label="创建时间">
                <template #default="{ row }">
                  <span>{{
                    dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
                  }}</span>
                </template>
              </el-table-column>
              <el-table-column min-width="280" label="最后登录">
                <template #default="{ row }">
                  <template v-if="row.last_login">
                    <span>{{
                      dayjs(row.last_login).format("MM-DD HH:mm:ss")
                    }}</span>
                    <span class="!text-[#d10505]"
                      >（{{ dayjs(row.last_login).fromNow() }}）</span
                    >
                  </template>
                  <span v-else>未登录过</span>
                </template>
              </el-table-column>
              <el-table-column
                align="center"
                width="80"
                label="状态"
                fixed="right"
              >
                <template #default="{ row }">
                  <f-status-badge
                    :text="getStatusText(row.status)"
                    :type="getStatusType(row.status)"
                    plain
                  />
                </template>
              </el-table-column>
              <el-table-column
                label="操作"
                align="center"
                width="200"
                fixed="right"
              >
                <template #default="{ row }">
                  <el-button
                    v-permission="'edit'"
                    size="small"
                    link
                    type="info"
                    icon="Edit"
                    @click="openEditDialog(row)"
                    >修改</el-button
                  >
                  <el-button
                    v-permission="'delete'"
                    size="small"
                    link
                    type="danger"
                    icon="Delete"
                    @click="deleteSubmit(row)"
                    >删除</el-button
                  >
                  <el-button link size="small">
                    <el-dropdown trigger="click">
                      <el-button size="small" link type="primary" icon="Files">
                        更多
                      </el-button>
                      <template #dropdown>
                        <el-dropdown-menu>
                          <el-dropdown-item @click="openRoleDialog(row)"
                            >角色授权</el-dropdown-item
                          >
                          <el-dropdown-item
                            v-if="row.status !== 1 && checkPermission('ban')"
                            @click="openBanDialog(row)"
                            >账号封禁</el-dropdown-item
                          >
                          <el-dropdown-item
                            v-if="row.status === 1 && checkPermission('unban')"
                            @click="handleUnban(row)"
                            >取消封禁</el-dropdown-item
                          >
                        </el-dropdown-menu>
                      </template>
                    </el-dropdown>
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
            <div class="footer-pagination-container">
              <el-pagination
                v-model:current-page="queryParams.page"
                v-model:page-size="queryParams.page_size"
                :page-sizes="[5, 10, 25, 50]"
                layout="total, sizes, prev, pager, next, jumper"
                :total="total"
                @size-change="queryListData"
                @current-change="queryListData"
              />
            </div>
          </div>
        </el-splitter-panel>
      </el-splitter>
    </div>

    <el-dialog
      v-model="dialogShow"
      :title="dialogShowType == 0 ? '新增人员' : '编辑人员'"
      destroy-on-close
      append-to-body
      width="750px"
    >
      <div v-if="dialogShowType === 0" class="new-mode-switch">
        <el-radio-group v-model="newMode">
          <el-radio-button :value="0">绑定到新用户</el-radio-button>
          <el-radio-button :value="1">复用闲置用户</el-radio-button>
        </el-radio-group>
      </div>

      <div
        v-if="dialogShowType === 0 && newMode === 1"
        class="unbound-user-panel"
      >
        <div v-if="unboundUsers.length > 0" class="unbound-user-list">
          <div
            class="unbound-user-item"
            v-for="user in unboundUsers"
            :key="user.id"
            :class="{
              'unbound-user-item--active': selectedUnboundUser?.id === user.id,
            }"
            @click="handleSelectUnboundUser(user)"
          >
            <f-image
              :src="user.avatar"
              adminAvatar
              class="unbound-user-item__avatar"
            />
            <div class="unbound-user-item__info">
              <span class="unbound-user-item__name">{{
                user.nick_name || "未命名"
              }}</span>
              <span class="unbound-user-item__id"
                >ID: {{ user.platform_id || user.id }}</span
              >
            </div>
            <el-icon
              v-if="selectedUnboundUser?.id === user.id"
              class="unbound-user-item__check"
              size="16"
            >
              <Check />
            </el-icon>
          </div>
        </div>
        <div v-else class="unbound-user-empty">
          <span>暂无可复用的用户</span>
        </div>
      </div>

      <el-form
        ref="ruleFormRef"
        :model="data.form"
        :rules="data.rules"
        label-width="100px"
        :class="{ 'mt-[16px]': dialogShowType === 0 }"
      >
        <el-row>
          <el-col :span="12">
            <el-form-item label="部门" prop="dept_id">
              <el-tree-select
                check-strictly
                v-model="data.form.dept_id"
                :data="deptTreeData"
                placeholder="请选择部门"
                style="width: 100%"
                :render-after-expand="false"
                default-expand-all
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="姓名" prop="name">
              <el-input
                v-model="data.form.name"
                placeholder="请输入姓名"
                :maxlength="16"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工号" prop="number">
              <el-input
                v-model="data.form.number"
                placeholder="请输入工号"
                :maxlength="128"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="身份证号" prop="id_card">
              <el-input
                v-model="data.form.id_card"
                placeholder="请输入身份证号"
                :maxlength="18"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12" v-if="dialogShowType === 0 && roles.length > 0">
            <el-form-item label="默认角色" prop="default_role_name">
              <el-tree-select
                v-model="data.form.default_role_name"
                :data="roleTreeData"
                :props="{
                  label: 'label',
                  children: 'children',
                  disabled: 'disabled',
                }"
                node-key="alias"
                check-strictly
                :render-after-expand="false"
                default-expand-all
                placeholder="请选择默认角色"
                clearable
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-divider content-position="left">登录信息</el-divider>
        <el-row>
          <el-col :span="12">
            <el-form-item label="用户名/凭证" prop="login_phone">
              <el-input
                v-model="data.form.login_phone"
                placeholder="请输入用户名/凭证"
                :maxlength="50"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item
              :label="dialogShowType === 0 ? '初始密码' : '重置密码'"
              prop="init_password"
              :required="dialogShowType === 0 && newMode === 0"
            >
              <el-input
                v-model="data.form.init_password"
                :placeholder="
                  dialogShowType === 0 ? '请输入初始密码' : '留空则不重置密码'
                "
                :maxlength="32"
                show-word-limit
              />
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

    <el-dialog
      v-model="roleDialogShow"
      title="角色授权"
      destroy-on-close
      append-to-body
      width="600px"
    >
      <div v-if="currentMember" class="role-auth-panel">
        <div class="role-auth-info">
          <f-image
            :src="currentMember.avatar"
            adminAvatar
            class="role-auth-avatar"
          />
          <div class="role-auth-meta">
            <span class="role-auth-name">{{ currentMember.name }}</span>
            <span class="role-auth-dept">{{ currentMember.dept_name }}</span>
          </div>
          <div class="role-auth-count">
            已授权 <em>{{ currentMember.auth_roles?.length || 0 }}</em> 个角色
          </div>
        </div>
        <el-divider style="margin: 12px 0" />
        <div class="role-auth-body">
          <el-tree
            ref="roleTreeRef"
            :data="roleTreeData"
            show-checkbox
            check-strictly
            node-key="id"
            :default-checked-keys="checkedRoleKeys"
            :props="{
              label: 'label',
              children: 'children',
              disabled: 'disabled',
            }"
            default-expand-all
            :expand-on-click-node="false"
            @check-change="handleTreeCheckChange"
          >
            <template #default="{ data }">
              <span class="role-tree-node">
                <el-icon
                  v-if="data.children"
                  size="14"
                  style="margin-right: 4px"
                >
                  <Folder />
                </el-icon>
                <span>{{ data.label }}</span>
              </span>
            </template>
          </el-tree>
          <div v-if="roles.length === 0" class="role-auth-empty">
            暂无可授权角色
          </div>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="roleDialogShow = false">关 闭</el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog
      v-model="idleUserDialogShow"
      title="闲置用户列表"
      destroy-on-close
      append-to-body
      width="850px"
    >
      <el-table
        v-loading="idleUserLoading"
        :data="unboundUsers"
        row-key="id"
        max-height="450"
      >
        <el-table-column align="center" width="90" label="头像">
          <template #default="{ row }">
            <f-image :src="row.avatar" adminAvatar class="w-[32px] h-[32px]" />
          </template>
        </el-table-column>
        <el-table-column
          align="left"
          show-overflow-tooltip
          min-width="120"
          label="昵称"
          prop="nick_name"
        />
        <el-table-column
          show-overflow-tooltip
          min-width="220"
          label="平台ID"
          prop="platform_id"
        />
        <el-table-column min-width="220" label="创建时间">
          <template #default="{ row }">
            <span v-if="row.created_at">{{
              dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
            }}</span>
            <span v-else class="text-gray-400">-</span>
          </template>
        </el-table-column>
        <el-table-column min-width="220" label="最后登录">
          <template #default="{ row }">
            <template v-if="row.last_login">
              <span>{{
                dayjs(row.last_login).format("YYYY-MM-DD HH:mm:ss")
              }}</span>
            </template>
            <span v-else class="text-gray-400">未登录过</span>
          </template>
        </el-table-column>
        <el-table-column align="center" min-width="80" label="性别">
          <template #default="{ row }">
            <span v-if="row.gender == 0">未知</span>
            <span v-if="row.gender == 1">女</span>
            <span v-if="row.gender == 2">男</span>
          </template>
        </el-table-column>
        <el-table-column align="center" width="100" label="操作" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleReuseUser(row)"
              >复用</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="idle-user-footer">
        共
        <em>{{ unboundUsers.length }}</em>
        个闲置用户（状态为"未绑定任何部门"的账户，可复用绑定到新成员）
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="idleUserDialogShow = false">关 闭</el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog
      v-model="banDialogShow"
      title="账号封禁"
      destroy-on-close
      append-to-body
      width="500px"
    >
      <div v-if="banTarget" class="ban-dialog-info">
        <f-image
          :src="banTarget.avatar"
          adminAvatar
          class="w-[36px] h-[36px] rounded-full"
        />
        <span class="font-bold text-sm">{{ banTarget.name }}</span>
        <span class="text-xs text-gray-400">{{ banTarget.phone }}</span>
      </div>

      <el-form
        ref="banFormRef"
        :model="banForm"
        :rules="banRules"
        label-width="90px"
        style="margin-top: 16px"
      >
        <el-form-item label="封禁类型" prop="grade">
          <el-radio-group v-model="banForm.grade">
            <el-radio value="TEMP">临时封禁</el-radio>
            <el-radio value="FOREVER">永久封禁</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item
          v-if="banForm.grade === 'TEMP'"
          label="解封时间"
          prop="release_time"
        >
          <el-date-picker
            v-model="banForm.release_time"
            type="datetime"
            placeholder="请选择解封时间"
            style="width: 100%"
            :disabled-date="(d: Date) => d.getTime() < Date.now() - 86400000"
            value-format="YYYY-MM-DD HH:mm:ss"
          />
        </el-form-item>
        <el-form-item label="封禁原因" prop="describe">
          <el-input
            v-model="banForm.describe"
            type="textarea"
            :rows="3"
            resize="none"
            placeholder="请输入封禁原因"
            :maxlength="255"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="banDialogShow = false">取 消</el-button>
          <el-button
            type="danger"
            @click="submitBan"
            :loading="banSubmitLoading"
            >确认封禁</el-button
          >
        </div>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts" name="member">
import { dayjs, ElMessageBox, FormInstance, FormRules } from "element-plus";
import {
  createDeptMember,
  editDeptMember,
  delDeptMember,
  deptMemberList,
  deptOptions,
  grantUserRole,
  revokeUserRole,
  unboundUserList,
  banUser,
  unbanUser,
} from "@/api/system/dept";
import { getSystemFixedRoles, roleOptions } from "@/api/role";
import { checkPermission } from "@/directives/permission";

const systemRoles = ref<any[]>([]);
const dataList = ref<any[]>([]);
const roles = ref<any[]>([]);
const allRoles = ref<any[]>([]);
const loading = ref<boolean>(false);
const dialogShow = ref<boolean>(false);
const roleDialogShow = ref<boolean>(false);
const dialogShowType = ref<number>(0);
let editId: any = null;
const newMode = ref<0 | 1>(0);
const unboundUsers = ref<any[]>([]);
const selectedUnboundUser = ref<any>(null);
const idleUserDialogShow = ref(false);
const idleUserLoading = ref(false);

const banDialogShow = ref(false);
const banTarget = ref<any>(null);
const banSubmitLoading = ref(false);
const banFormRef = ref<FormInstance>();
const banFormInit = {
  grade: "TEMP" as string,
  release_time: "" as string,
  describe: "" as string,
};
const banForm = reactive({ ...banFormInit });
const banRules = reactive<FormRules>({
  grade: [{ required: true, message: "请选择封禁类型", trigger: "change" }],
  release_time: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (banForm.grade === "TEMP" && !value) {
          callback(new Error("请选择解封时间"));
          return;
        }
        callback();
      },
      trigger: "change",
    },
  ],
  describe: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (banForm.grade === "FOREVER" && !value?.trim()) {
          callback(new Error("永久封禁必须填写原因"));
          return;
        }
        callback();
      },
      trigger: "blur",
    },
  ],
});
const currentMember = ref<any>(null);
const ruleFormRef: any = ref<FormInstance>();
const deptTreeRef: any = ref(null);
const roleTreeRef: any = ref(null);
const total = ref<number>(0);
const selectedDeptId = ref<number | null>(null);
const queryParams = reactive({
  page: 1,
  page_size: 20,
  dept_id: undefined as number | undefined,
  name: "",
  phone: "",
});
const deptListTree = ref<any[]>([]);
const deptTreeData = ref<any[]>([]);
const initFormData = {
  dept_id: "",
  name: "",
  number: "",
  id_card: "",
  default_role_name: "",
  login_phone: "",
  init_password: "",
};
const validatePhone = (rule: any, value: any, callback: any) => {
  if (!value) {
    callback();
    return;
  }
  const phoneReg = /^1[3-9]\d{9}$/;
  if (!phoneReg.test(value)) {
    callback(new Error("请输入正确的手机号"));
  } else {
    callback();
  }
};

const data = reactive({
  form: { ...initFormData },
  rules: {
    dept_id: [{ required: true, message: "请选择部门", trigger: "change" }],
    name: [{ required: true, message: "请填写成员名称", trigger: "blur" }],
    login_phone: [
      { required: true, message: "请填写用户名/凭证", trigger: "blur" },
    ],
    init_password: [
      {
        validator: (rule: any, value: any, callback: any) => {
          if (dialogShowType.value === 0 && newMode.value === 0) {
            if (!value) {
              callback(new Error("请填写密码"));
              return;
            }
            if (value.length < 6 || value.length > 20) {
              callback(new Error("密码长度必须在6到20位之间"));
              return;
            }
          }

          callback();
        },
        trigger: "blur",
      },
    ],
  },
});

const getStatusText = (status: number) => {
  const map: Record<number, string> = {
    0: "正常",
    1: "封号",
    2: "已注销",
    3: "锁定",
  };
  return map[status] || "未知";
};

const getStatusType = (status: number) => {
  const map: Record<number, string> = {
    0: "success",
    1: "danger",
    2: "info",
    3: "warning",
  };
  return map[status] || "info";
};

const treeHandler = (arr: any[], parentId: number) => {
  let list: any[] = [];
  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    if (item.parent_id === parentId) {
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

function handleDeptClick(data: any) {
  selectedDeptId.value = data.id;
  queryParams.dept_id = data.id;
  queryParams.page = 1;
  queryListData();
}

function handleResetDept() {
  selectedDeptId.value = null;
  queryParams.dept_id = undefined;
  queryParams.page = 1;
  if (deptTreeRef.value) {
    deptTreeRef.value.setCurrentKey(null);
  }
  queryListData();
}

function handleResetSearch() {
  queryParams.name = "";
  queryParams.phone = "";
  queryParams.page = 1;
  queryListData();
}

const openNewDialog = () => {
  dialogShowType.value = 0;
  newMode.value = 0;
  selectedUnboundUser.value = null;
  data.form = { ...initFormData };
  if (selectedDeptId.value) {
    data.form.dept_id = selectedDeptId.value;
  }
  dialogShow.value = true;
};

const openBanDialog = (row: any) => {
  banTarget.value = row;
  Object.assign(banForm, { ...banFormInit });
  banDialogShow.value = true;
};

const submitBan = async () => {
  const validate = await banFormRef.value?.validate((valid: boolean) => valid);
  if (!validate) return;

  try {
    await ElMessageBox.confirm(
      `确认封禁用户「${banTarget.value.name}」？封禁后该账号将立即下线。`,
      "确认封禁",
      {
        confirmButtonText: "确认封禁",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  banSubmitLoading.value = true;
  try {
    const payload: any = {
      user_id: banTarget.value.user_id,
      grade: banForm.grade,
      describe: banForm.describe,
    };
    if (banForm.grade === "TEMP") {
      payload.release_time = banForm.release_time;
    }
    await banUser(payload);
    showToastOk("封禁成功");
    banDialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "封禁失败");
  } finally {
    banSubmitLoading.value = false;
  }
};

const handleUnban = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认解封用户「${row.name}」？解封后该账号可正常登录。`,
      "确认解封",
      {
        confirmButtonText: "确认解封",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }
  showLoading("正在处理");
  try {
    await unbanUser({ user_id: row.user_id });
    showToastOk("解封成功");
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "解封失败");
  }
};

async function loadUnboundUsers() {
  try {
    const { data: response }: any = await unboundUserList();
    unboundUsers.value = response.result || [];
  } catch (error: any) {
    showToastFail(error.err_msg || "加载未绑定用户列表失败");
  }
}

const handleSelectUnboundUser = (user: any) => {
  if (selectedUnboundUser.value?.id === user.id) {
    selectedUnboundUser.value = null;
  } else {
    selectedUnboundUser.value = user;
    data.form.name = user.nick_name || "";
  }
};

const openIdleUserDialog = async () => {
  idleUserDialogShow.value = true;
  if (unboundUsers.value.length === 0) {
    idleUserLoading.value = true;
    try {
      const { data: response }: any = await unboundUserList();
      unboundUsers.value = response.result || [];
    } catch (error: any) {
      showToastFail(error.err_msg || "加载闲置用户列表失败");
    } finally {
      idleUserLoading.value = false;
    }
  }
};

const handleReuseUser = (user: any) => {
  idleUserDialogShow.value = false;
  dialogShowType.value = 0;
  newMode.value = 1;
  selectedUnboundUser.value = user;
  data.form = { ...initFormData };
  data.form.name = user.nick_name || "";
  if (selectedDeptId.value) {
    data.form.dept_id = selectedDeptId.value;
  }
  dialogShow.value = true;
};

const openEditDialog = (item: any) => {
  dialogShowType.value = 1;
  editId = item.id;
  data.form = {
    dept_id: item.dept_id,
    name: item.name,
    number: item.number,
    id_card: item.id_card,
    login_phone: item.phone || "",
    init_password: "",
  };
  dialogShow.value = true;
};

const submitForm = async () => {
  if (
    dialogShowType.value === 0 &&
    newMode.value === 1 &&
    !selectedUnboundUser.value
  ) {
    showToastFail("请选择一个已有用户");
    return;
  }

  const validate = await ruleFormRef.value.validate((valid: any) => {
    return valid;
  });
  if (!validate) {
    return;
  }

  showLoading();
  let requestMethod: any = null;
  let form: any = { ...data.form };

  if (!form.number) {
    delete form.number;
  }
  if (!form.id_card) {
    delete form.id_card;
  }

  if (dialogShowType.value == 0) {
    if (newMode.value === 1) {
      form.user_id = selectedUnboundUser.value.id;
    }
    requestMethod = createDeptMember(form);
  } else {
    if (!form.init_password) {
      delete form.init_password;
    }
    requestMethod = editDeptMember(editId, form);
  }

  if (form.dept_id && typeof form.dept_id === "string") {
    form.dept_id = Number(form.dept_id);
  }

  try {
    const { data: response } = await requestMethod;
    showToastOk(response.msg);
    dialogShow.value = false;
    queryListData();
    loadUnboundUsers();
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
    const { data: response } = await delDeptMember(item.id);
    showToastOk(response.msg);
    queryListData();
    loadUnboundUsers();
  } catch (error: any) {
    showToastError(error.err_msg);
  }
};

const openRoleDialog = (row: any) => {
  currentMember.value = row;
  roleDialogShow.value = true;
};

const checkedRoleKeys = computed(() => {
  if (!currentMember.value?.auth_roles) return [];
  return currentMember.value.auth_roles.map((r: any) => r.id);
});

const roleTreeData = computed(() => {
  if (!allRoles.value.length) return [];
  const isSystem = (alias: string) => systemRoles.value.includes(alias);
  const hasChildren = (id: any) =>
    allRoles.value.some((r: any) => r.parent_id === id);
  const list = allRoles.value
    .filter((r: any) => !isSystem(r.alias) || hasChildren(r.id))
    .map((r: any) => ({
      id: r.id,
      label: r.label,
      alias: r.alias,
      parent_id: r.parent_id ?? 0,
      disabled: isSystem(r.alias),
    }));
  return buildRoleTree(list, 0);
});

const buildRoleTree = (list: any[], parentId: number): any[] => {
  return list
    .filter((item) => item.parent_id === parentId)
    .map((item) => {
      const children = buildRoleTree(list, item.id);
      if (children.length) {
        return { ...item, children };
      }
      return { ...item, children: undefined };
    });
};

const handleTreeCheckChange = async (data: any, checked: boolean) => {
  const role = roles.value.find((r: any) => r.id === data.id);
  if (!role) return;

  const currentAuthRoles = currentMember.value.auth_roles || [];

  if (checked) {
    if (currentAuthRoles.some((r: any) => r.id === role.id)) return;
    try {
      showLoading("正在授权...");
      await grantUserRole({
        user_id: currentMember.value.user_id,
        role_name: role.alias,
      });
      showToastOk("授权成功");
      if (!currentMember.value.auth_roles) currentMember.value.auth_roles = [];
      currentMember.value.auth_roles.push(role);
    } catch (error: any) {
      showToastError(error.err_msg || "授权失败");
    }
  } else {
    if (currentAuthRoles.length <= 1) {
      showToastError("至少需要保留一个角色");
      roleTreeRef.value?.setChecked(data.id, true);
      return;
    }
    try {
      showLoading("正在取消授权...");
      await revokeUserRole({
        user_id: currentMember.value.user_id,
        role_name: role.alias,
      });
      showToastOk("取消授权成功");
      currentMember.value.auth_roles = currentAuthRoles.filter(
        (r: any) => r.id !== role.id,
      );
    } catch (error: any) {
      showToastError(error.err_msg || "取消授权失败");
      roleTreeRef.value?.setChecked(data.id, true);
    }
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const { data: response } = await deptMemberList(queryParams);
    const rows = response.result.rows || [];
    for (let i = 0; i < rows.length; i++) {
      const item = rows[i];
      item.auth_roles = [];
      if (item.roles) {
        item.roles_source = item.roles;
        item.roles = JSON.parse(JSON.stringify(roles.value));
        item.roles.forEach((role: any) => {
          role.checked = item.roles_source.split(",").includes(role.alias);
        });
        item.auth_roles = item.roles.filter((role: any) => role.checked);
      }
    }

    console.log(rows);

    dataList.value = rows;
    total.value = response.result.total || 0;
  } catch (error: any) {
    console.log(error);

    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  selectedDeptId.value = null;
  queryParams.dept_id = undefined;
  queryParams.page = 1;
  if (deptTreeRef.value) {
    deptTreeRef.value.setCurrentKey(null);
  }
  queryListData();
}

async function getRoles() {
  try {
    const { data: response } = await roleOptions();
    const rows = response.result || [];
    allRoles.value = rows;
    if (!systemRoles.value.length) {
      await querySystemRoles();
    }
    roles.value = rows.filter(
      (item: any) => !systemRoles.value.includes(item.alias),
    );
  } catch (error: any) {
    showToastError(error.err_msg);
  }
}

async function getDeptOptions() {
  try {
    const { data: response } = await deptOptions();
    const depts = response.result || [];
    deptTreeData.value = treeHandler(depts, 0);
    deptListTree.value = treeHandler(depts, 0);
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
}

async function querySystemRoles() {
  try {
    const { data: response }: any = await getSystemFixedRoles();
    systemRoles.value = response.result || [];
  } catch (err: any) {
    showToastFail(err.err_msg || "加载系统内置角色列表失败");
  }
}

onMounted(async () => {
  getDeptOptions();
  await getRoles();
  queryListData();
  loadUnboundUsers();
});
</script>
<style lang="scss" scoped>
.split-contaner {
  flex: 1;
  min-height: 0;

  .splitter {
    height: 100%;
    background-color: white;
    border-radius: 8px;

    .panel {
      position: relative;
      box-sizing: border-box;
      padding: 2px;
      height: 100%;
      display: flex;
      flex-direction: column;

      .dept-list {
        flex: 1;
        min-height: 0;
        display: flex;
        flex-direction: column;
        padding: 10px;
      }
    }
  }
}

.ban-dialog-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  background-color: #f5f7fa;
  border-radius: 8px;
}

.idle-user-footer {
  margin-top: 10px;
  font-size: 12px;
  color: #909399;

  em {
    font-style: normal;
    font-weight: 600;
    color: var(--el-color-primary);
  }
}

.new-mode-switch {
  margin-bottom: 16px;
}

.unbound-user-panel {
  .unbound-user-list {
    max-height: 260px;
    overflow-y: auto;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    padding: 4px;
  }

  .unbound-user-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    border-radius: 6px;
    cursor: pointer;
    user-select: none;
    transition: background-color 0.2s;

    &:hover {
      background-color: #f5f7fa;
    }

    &--active {
      background-color: var(--el-color-primary-light-9);

      .unbound-user-item__name {
        color: var(--el-color-primary);
        font-weight: 500;
      }
    }

    &__avatar {
      width: 36px;
      height: 36px;
      border-radius: 50%;
      flex-shrink: 0;
    }

    &__info {
      display: flex;
      flex-direction: column;
      gap: 2px;
      flex: 1;
      min-width: 0;
    }

    &__name {
      font-size: 13px;
      color: #303030;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &__id {
      font-size: 11px;
      color: #909399;
    }

    &__check {
      color: var(--el-color-primary);
      flex-shrink: 0;
    }
  }

  .unbound-user-empty {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 120px;
    font-size: 13px;
    color: #c0c4cc;
    border: 1px dashed var(--el-border-color-lighter);
    border-radius: 8px;
  }
}

.role-auth-panel {
  .role-auth-info {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 6px 0;
  }

  .role-auth-avatar {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .role-auth-meta {
    display: flex;
    flex-direction: column;
    gap: 2px;

    .role-auth-name {
      font-size: 15px;
      font-weight: 600;
      color: #303030;
    }

    .role-auth-dept {
      font-size: 12px;
      color: #909399;
    }
  }

  .role-auth-count {
    margin-left: auto;
    font-size: 13px;
    color: #606266;
    white-space: nowrap;

    em {
      font-style: normal;
      font-weight: 600;
      color: var(--el-color-primary);
    }
  }

  .role-auth-body {
    max-height: 400px;
    overflow-y: auto;
    padding: 4px 0;

    :deep(.el-tree) {
      background-color: transparent;
    }

    :deep(.el-tree-node__content) {
      height: 36px;
      border-radius: 4px;
      padding-right: 8px;

      &:hover {
        background-color: #f5f7fa;
      }
    }

    .role-tree-node {
      display: flex;
      align-items: center;
      font-size: 13px;
      color: #303030;
    }

    .role-auth-empty {
      display: flex;
      align-items: center;
      justify-content: center;
      height: 120px;
      font-size: 13px;
      color: #c0c4cc;
    }
  }
}
</style>

<style lang="scss">
.role-popover {
  display: flex;
  flex-direction: column;
  gap: 8px;

  .role-popover-row {
    display: flex;
    align-items: baseline;
    gap: 8px;

    .role-popover-label {
      font-size: 12px;
      color: var(--el-text-color-placeholder);
      white-space: nowrap;
      flex-shrink: 0;
    }

    .role-popover-value {
      font-size: 13px;
      color: var(--el-text-color-primary);
      word-break: break-all;
    }

    .role-popover-value--mono {
      font-family: "SF Mono", "Monaco", "Menlo", "Consolas", monospace;
      font-size: 12px;
    }
  }
}

.role-tag {
  display: inline-block;
  padding: 6px 8px;
  border-radius: 6px;
  font-size: 11px;
  line-height: 1;
  font-weight: 500;
}

.role-in {
  color: #059669;
  background: rgba(16, 185, 129, 0.06);
}

.role-out {
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
}
</style>
