<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true">
        <el-form-item label="用户名">
          <el-input
            placeholder="请输入用户名"
            v-model="queryParams.nick_name"
            :clearable="true"
            style="width: 200px"
            @clear="queryListData"
            @keyup.enter.native="queryListData"
          />
        </el-form-item>
        <el-form-item label="账号">
          <el-input
            placeholder="请输入账号"
            v-model="queryParams.account"
            :clearable="true"
            style="width: 180px"
            @clear="queryListData"
            @keyup.enter.native="queryListData"
          />
        </el-form-item>
        <el-form-item label="平台ID">
          <el-input
            placeholder="请输入平台ID"
            v-model="queryParams.platform_id"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
            @keyup.enter.native="queryListData"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData">
            搜索
          </el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[6px]">
          <el-segmented
            v-model="statusActive"
            :options="statusOptions"
            @change="handleStatusChange"
          />
          <div class="container-head-actions">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openUserDialog()"
              >新增用户</el-button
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
          :cell-style="{ padding: '4px 0' }"
        >
          <el-table-column label="用户信息" width="270" fixed="left">
            <template #default="{ row }">
              <div class="user-info-cell">
                <div class="avatar-wrapper">
                  <f-image
                    v-if="row.avatar"
                    class="user-avatar"
                    :src="row.avatar"
                    fit="cover"
                    preview
                  />
                  <f-image adminAvatar v-else class="user-avatar-empty" />
                  <div
                    class="online-indicator"
                    :class="row.online_class"
                    v-if="!row.platform_id.startsWith('2') && row.online_at"
                  ></div>
                </div>
                <div class="user-detail">
                  <div class="user-name-row">
                    <span class="user-name">{{
                      row.nick_name || "未设置昵称"
                    }}</span>
                  </div>
                  <div class="user-meta" v-if="row.tenant_name">
                    <span class="platform-id">租户：{{ row.tenant_name }}</span>
                  </div>
                  <div class="user-meta" v-else-if="row.tenant_id">
                    <span class="platform-id">租户ID：{{ row.tenant_id }}</span>
                  </div>
                  <div class="user-meta">
                    <span class="platform-id">PID：{{ row.platform_id }}</span>
                  </div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="账号信息" min-width="200" align="left">
            <template #default="{ row }">
              <div class="compact-info">
                <div class="info-row">
                  <span class="info-label">状态</span>
                  <span :style="{ color: getStatusColor(row) }">{{
                    getStatusText(row)
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">角色</span>
                  <div class="role-tags">
                    <span v-if="!row.roles" style="font-size: 12px"
                      >普通用户</span
                    >
                    <span
                      v-else
                      v-for="item in getRoleList(row.roles)"
                      style="font-size: 12px"
                      :class="{
                        '!text-[#ff0000]': item.role === 'root',
                        '!text-[#007bff]': item.role === 'tenant',
                        '!text-[#e68f05]': item.role.includes('superTenant'),
                      }"
                    >
                      {{ item.text }}
                    </span>
                  </div>
                </div>
                <div class="info-row">
                  <span class="info-label">实名</span>
                  <span
                    style="font-size: 12px"
                    :style="
                      row.identification === 1
                        ? 'color: var(--el-color-success)'
                        : ''
                    "
                  >
                    {{ row.identification === 1 ? "已实名" : "未实名" }}
                  </span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="账户资产" min-width="160" align="left">
            <template #default="{ row }">
              <div class="compact-info" v-if="row.user_account">
                <div class="info-row">
                  <span class="info-label">算力</span>
                  <span
                    class="info-value"
                    style="color: var(--el-color-primary)"
                    >{{ row.user_account.balance?.toFixed(2) ?? "0.00" }}</span
                  >
                </div>
                <div class="info-row">
                  <span class="info-label">总充值</span>
                  <span
                    class="info-value"
                    style="color: var(--el-color-success)"
                    >{{ row.user_account.income?.toFixed(2) ?? "0.00" }}</span
                  >
                </div>
                <div class="info-row">
                  <span class="info-label">总消耗</span>
                  <span
                    class="info-value"
                    style="color: var(--el-color-danger)"
                    >{{ row.user_account.outcome?.toFixed(2) ?? "0.00" }}</span
                  >
                </div>
                <div class="info-row" v-if="row.user_account.freeze_amount > 0">
                  <span class="info-label">冻结</span>
                  <span
                    class="info-value"
                    style="color: var(--el-color-warning)"
                    >{{ row.user_account.freeze_amount?.toFixed(2) }}</span
                  >
                </div>
                <div
                  class="info-row"
                  v-if="row.user_account.withdraw_amount > 0"
                >
                  <span class="info-label">提现中</span>
                  <span
                    class="info-value"
                    style="color: var(--el-color-info)"
                    >{{ row.user_account.withdraw_amount?.toFixed(2) }}</span
                  >
                </div>
              </div>
              <div class="compact-info" v-else>
                <div class="info-row">
                  <span class="info-value" style="color: #9ca3af"
                    >暂无数据</span
                  >
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="基本信息" width="200" align="left">
            <template #default="{ row }">
              <div class="compact-info">
                <div class="info-row">
                  <span class="info-label">性别</span>
                  <span class="info-value">{{
                    getGenderText(row.gender)
                  }}</span>
                </div>
                <div class="info-row" v-if="hasBirthday(row)">
                  <span class="info-label">生日</span>
                  <span class="info-value">{{ formatBirthday(row) }}</span>
                </div>
                <div
                  class="info-row"
                  v-if="row.province || row.city || row.area"
                >
                  <span class="info-label">地区</span>
                  <span class="info-value">{{
                    [row.province, row.city, row.area].filter(Boolean).join("/")
                  }}</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="最后登录信息" min-width="260" align="left">
            <template #default="{ row }">
              <div class="compact-info" v-if="row.last_login_record">
                <div class="info-row">
                  <span class="info-label">登录地点</span>
                  <span class="info-value">{{
                    row.last_login_record.place || "-"
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">IP地址</span>
                  <span class="info-value">{{
                    row.last_login_record.ip || "-"
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">登录方式</span>
                  <span class="info-value">{{
                    getLoginMethodText(row.last_login_record.login_method)
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">登录环境</span>
                  <span class="info-value">{{
                    getDeviceTypeText(row.last_login_record.device_type)
                  }}</span>
                </div>
              </div>
              <div class="compact-info" v-else>
                <div class="info-row">
                  <span class="info-value" style="color: #9ca3af"
                    >暂无登录记录</span
                  >
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            label="最后登录设备信息"
            min-width="260"
            align="left"
          >
            <template #default="{ row }">
              <div class="compact-info" v-if="row.last_login_device">
                <div class="info-row">
                  <span class="info-label">设备ID</span>
                  <span class="info-value">{{
                    row.last_login_device.device_id || "-"
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">设备名称</span>
                  <span class="info-value" style="line-height: 1.3">{{
                    row.last_login_device.device_name || "-"
                  }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">登录次数</span>
                  <span class="info-value">{{
                    row.last_login_device.login_count || 0
                  }}</span>
                </div>
              </div>
              <div class="compact-info" v-else>
                <div class="info-row">
                  <span class="info-value" style="color: #9ca3af"
                    >暂无登录设备信息</span
                  >
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="时间信息" width="280">
            <template #default="{ row }">
              <div class="compact-active">
                <div class="active-row !justify-start">
                  <span class="active-label">创建时间</span>
                  <span class="active-value">{{
                    dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
                  }}</span>
                </div>
                <div class="active-row !justify-start" v-if="row.last_login">
                  <span class="active-label">最后登录</span>
                  <span class="active-value">{{
                    dayjs(row.last_login).format("YYYY-MM-DD HH:mm")
                  }}</span>
                  <span class="active-value !text-[#e13e07]"
                    >({{ dayjs(row.last_login).fromNow() }})</span
                  >
                </div>
                <div class="active-row !justify-start" v-if="row.online_at">
                  <span class="active-label">上线时间</span>
                  <span class="active-value active-recent">{{
                    dayjs(row.online_at).format("HH:mm:ss")
                  }}</span>
                  <span class="active-value active-recent"
                    >({{ dayjs(row.online_at).fromNow() }})</span
                  >
                </div>
                <div class="active-row !justify-start" v-if="row.exp">
                  <span class="active-label">账号过期</span>
                  <span class="active-value">{{
                    dayjs(row.exp * 1000).format("YYYY-MM-DD HH:mm:ss")
                  }}</span>
                  <span class="active-value"
                    >({{ dayjs(row.exp * 1000).fromNow() }})</span
                  >
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="账号授权方式" min-width="530">
            <template #default="{ row }">
              <div class="auth-methods">
                <div
                  v-if="!row.user_auths || row.user_auths.length === 0"
                  class="no-auth"
                >
                  <span class="no-auth-text">未绑定任何授权方式</span>
                </div>
                <div v-else class="auth-list">
                  <div
                    v-for="auth in row.user_auths"
                    :key="auth.id"
                    class="auth-item"
                  >
                    <span class="auth-type">{{ auth.typeText }}</span>
                    <el-tooltip
                      v-if="auth.identity_type.includes('MP')"
                      effect="dark"
                      :content="auth.identifier"
                      placement="top"
                    >
                      <span class="auth-identifier">{{ auth.identifier }}</span>
                    </el-tooltip>
                    <span class="auth-identifier" v-else>{{
                      auth.identifier
                    }}</span>
                  </div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="120"
            fixed="right"
          >
            <template #default="{ row }">
              <div class="flex items-center justify-center gap-[5px]">
                <el-button
                  size="small"
                  icon="Edit"
                  link
                  type="warning"
                  @click="openUserDialog(row)"
                  >编辑</el-button
                >
                <el-dropdown trigger="click" v-if="row.roles != 'root'">
                  <el-button size="small" icon="Files" link type="primary"
                    >更多</el-button
                  >
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item
                        v-if="row.status !== 1"
                        @click="openBanDialog(row)"
                        >账号封禁</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-if="row.status === 1"
                        @click="handleUnban(row)"
                        >取消封禁</el-dropdown-item
                      >
                      <el-dropdown-item @click="handleForceLogout(row)"
                        >强制登退</el-dropdown-item
                      >
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="() => queryListData(false)"
            @current-change="() => queryListData(false)"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="userDialogShow"
      :title="userDialogIsEdit ? '编辑用户' : '新增用户'"
      destroy-on-close
      append-to-body
      width="480px"
    >
      <el-form
        ref="userFormRef"
        :model="userFormData"
        :rules="userFormRules"
        label-position="top"
      >
        <el-form-item label="用户昵称" prop="nick_name">
          <el-input
            v-model="userFormData.nick_name"
            placeholder="请输入昵称"
            :maxlength="16"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="登录账号" prop="account" v-if="!userDialogIsEdit">
          <div class="w-full flex gap-[8px]">
            <el-input
              v-model="userFormData.account"
              placeholder="11位纯数字账号"
              :maxlength="16"
              class="flex-1"
            />
            <el-button @click="generateAccount">随机生成</el-button>
          </div>
        </el-form-item>
        <el-form-item
          :label="userDialogIsEdit ? '重置密码（留空则不修改）' : '初始密码'"
          :prop="userDialogIsEdit ? '' : 'init_password'"
        >
          <div class="w-full flex gap-[8px]">
            <el-input
              v-model="userFormData.init_password"
              :placeholder="
                userDialogIsEdit ? '填写则重置密码' : '11位，含大小写字母和数字'
              "
              :maxlength="16"
              class="flex-1"
            />
            <el-button @click="generatePassword">随机生成</el-button>
          </div>
        </el-form-item>
        <el-form-item label="账号过期时间（留空则永不过期）">
          <el-date-picker
            v-model="userFormData.exp_date"
            type="datetime"
            placeholder="请选择过期时间"
            :shortcuts="expShortcuts"
            :disabled-date="(d: Date) => d.getTime() < Date.now() - 86400000"
            :disabled-hours="() => getDisabledHours()"
            :disabled-minutes="() => getDisabledMinutes()"
            :disabled-seconds="() => getDisabledSeconds()"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="generateAccountAndPassword" v-if="!userDialogIsEdit"
          >一键生成账号密码</el-button
        >
        <el-button @click="userDialogShow = false">取消</el-button>
        <el-button
          type="primary"
          @click="submitUserForm"
          :loading="userDialogLoading"
          >确定</el-button
        >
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
        <span class="font-bold text-sm">{{
          banTarget.nick_name || "未设置昵称"
        }}</span>
        <span class="text-xs text-gray-400">ID：{{ banTarget.id }}</span>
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
            :shortcuts="banReleaseShortcuts"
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
        <el-button @click="banDialogShow = false">取 消</el-button>
        <el-button type="danger" @click="submitBan" :loading="banSubmitLoading"
          >确认封禁</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="userManage">
import {
  queryTenantUserList,
  createTenantUser,
  updateTenantUser,
  banTenantUser,
  unbanTenantUser,
  forceLogoutTenantUser,
} from "@/api/userManage";
import {
  showToastOk,
  showToastFail,
  showToastError,
  showLoading,
} from "@/components/f-toast";
import dayjs from "dayjs";
import { ElMessageBox } from "element-plus";

const router = useRoute();

const roleMap: Record<string, string> = {
  root: "超级管理员",
  tenant: "租户管理员",
  superTenant: "总租户",
  admUser: "管理端用户",
  regularuser: " 租户C端用户",
};

const authTypeMap: Record<string, string> = {
  ADMIN: "总后台登录",
  TENANT: "租户端账号",

  USER_PHONE: "用户绑定手机号",
  USER_WX_MP: "用户微信小程序",
  USER_ALIPAY_MP: "用户支付宝小程序",
  USER_WX_C: "用户微信公众号",
};

const loginMethodMap: Record<string, string> = {
  WX_H5: "微信公众号",
  WX_MP: "微信小程序",
  ALIPAY_MP: "支付宝小程序",
  PHONE_CAPT: "手机验证码",
  ADMIN: "管理端登录",
};

const deviceTypeMap: Record<string, string> = {
  WEB: "PC浏览器",
  H5: "手机浏览器",
  WX_H5: "微信公众号",
  WX_MP: "微信小程序",
  ALIPAY_MP: "支付宝小程序",
};

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const statusOptionsSource = [
  { label: "全部", value: -1 },
  { label: "正常", value: 0 },
  { label: "禁用中", value: 1 },
  { label: "已注销", value: 2 },
  { label: "锁定中", value: 3 },
];
const statusOptions = ref(Object.assign([], statusOptionsSource));
const statusActive = ref(-1);

const queryParams = ref({
  page: 1,
  page_size: 20,
  nick_name: "",
  account: "",
  platform_id: "",
});

const getGenderText = (gender: number) => {
  const map: Record<number, string> = {
    0: "未知",
    1: "女",
    2: "男",
  };
  return map[gender] || "未知";
};

const hasBirthday = (row: any) => {
  return row.birth_year || row.birth_month || row.birth_day;
};

const formatBirthday = (row: any) => {
  const parts = [];
  if (row.birth_year) parts.push(row.birth_year + "年");
  if (row.birth_month) parts.push(row.birth_month + "月");
  if (row.birth_day) parts.push(row.birth_day + "日");
  return parts.join("") || "未设置";
};

const getStatusText = (row: any) => {
  if (row.exp && Date.now() > row.exp * 1000) {
    return "账号已过期";
  }
  const map: Record<number, string> = {
    0: "正常",
    1: "禁用",
    2: "已注销",
    3: "锁定",
    4: "账号未绑定任何部门成员",
  };
  return map[row.status] || "未知";
};

const getStatusColor = computed(() => {
  return (row: any) => {
    if (row.exp && Date.now() > row.exp * 1000) {
      return "var(--el-color-danger)";
    }
    const map: Record<number, string> = {
      0: "var(--el-color-success)",
      1: "var(--el-color-danger)",
      2: "var(--el-color-info)",
      3: "var(--el-color-warning)",
      4: "var(--el-color-danger)",
    };
    return map[row.status] || "info";
  };
});

const getLoginMethodText = (loginMethod: string) => {
  return loginMethodMap[loginMethod] || loginMethod || "-";
};

const getDeviceTypeText = (deviceType: string) => {
  return deviceTypeMap[deviceType] || deviceType || "-";
};

const getRoleList = (roles: string) => {
  if (!roles) return [];

  return roles
    .split(",")
    .filter((r) => r.trim())
    .map((r) => {
      return { text: roleMap[r] || r, role: r };
    });
};

const handleReset = () => {
  statusActive.value = -1;
  queryParams.value = {
    page: 1,
    page_size: 20,
    nick_name: "",
    account: "",
    platform_id: "",
    status: -1,
  };
  queryListData();
};

const userDialogShow = ref(false);
const userDialogIsEdit = ref(false);
const userDialogLoading = ref(false);
const userFormRef = ref<any>(null);
const userFormData = ref<any>({
  id: "",
  nick_name: "",
  account: "",
  init_password: "",
  exp_date: "",
});

const expShortcuts = [
  { text: "1天", value: () => dayjs().add(1, "day").toDate() },
  { text: "3天", value: () => dayjs().add(3, "day").toDate() },
  { text: "7天", value: () => dayjs().add(7, "day").toDate() },
  { text: "30天", value: () => dayjs().add(30, "day").toDate() },
  { text: "90天", value: () => dayjs().add(90, "day").toDate() },
  { text: "1年", value: () => dayjs().add(1, "year").toDate() },
];

const userFormRules = reactive({
  nick_name: [{ max: 16, message: "昵称最多16个字符", trigger: "blur" }],
  account: [
    { required: true, message: "请输入登录账号", trigger: "blur" },
    { min: 11, max: 16, message: "账号长度为11-16位", trigger: "blur" },
    { pattern: /^\d+$/, message: "账号只能为纯数字", trigger: "blur" },
  ],
  init_password: [
    { required: true, message: "请输入初始密码", trigger: "blur" },
    { min: 11, max: 16, message: "密码长度为11-16位", trigger: "blur" },
  ],
});

const getDisabledHours = () => {
  const d = userFormData.value.exp_date
    ? dayjs(userFormData.value.exp_date)
    : null;
  if (!d || !d.isSame(dayjs(), "day")) return [];
  const now = new Date();
  return Array.from({ length: now.getHours() }, (_, i) => i);
};
const getDisabledMinutes = () => {
  const d = userFormData.value.exp_date
    ? dayjs(userFormData.value.exp_date)
    : null;
  if (!d || !d.isSame(dayjs(), "hour")) return [];
  const now = new Date();
  return Array.from({ length: now.getMinutes() }, (_, i) => i);
};
const getDisabledSeconds = () => {
  const d = userFormData.value.exp_date
    ? dayjs(userFormData.value.exp_date)
    : null;
  if (!d || !d.isSame(dayjs(), "minute")) return [];
  const now = new Date();
  return Array.from({ length: now.getSeconds() }, (_, i) => i);
};

const generateAccountAndPassword = () => {
  generateAccount();
  generatePassword();
};

const generateAccount = () => {
  let account = "";
  for (let i = 0; i < 11; i++) {
    account += Math.floor(Math.random() * 10).toString();
  }
  userFormData.value.account = account;
};

const generatePassword = () => {
  const lower = "abcdefghijklmnopqrstuvwxyz";
  const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  const digits = "0123456789";
  const all = lower + upper + digits;
  let pwd = "";
  pwd += lower[Math.floor(Math.random() * lower.length)];
  pwd += upper[Math.floor(Math.random() * upper.length)];
  pwd += digits[Math.floor(Math.random() * digits.length)];
  for (let i = 3; i < 11; i++) {
    pwd += all[Math.floor(Math.random() * all.length)];
  }
  userFormData.value.init_password = pwd
    .split("")
    .sort(() => Math.random() - 0.5)
    .join("");
};

const openUserDialog = (row?: any) => {
  if (row) {
    userDialogIsEdit.value = true;
    userFormData.value = {
      id: row.id,
      nick_name: row.nick_name || "",
      account: row.account || "",
      init_password: "",
      exp_date: row.exp
        ? dayjs(row.exp * 1000).format("YYYY-MM-DD HH:mm:ss")
        : "",
    };
  } else {
    userDialogIsEdit.value = false;
    userFormData.value = {
      id: "",
      nick_name: "",
      account: "",
      init_password: "",
      exp_date: "",
    };
  }
  userDialogShow.value = true;
};

const submitUserForm = async () => {
  if (!userFormRef.value) return;
  await userFormRef.value.validate();
  userDialogLoading.value = true;
  try {
    const expTimestamp = userFormData.value.exp_date
      ? Math.floor(dayjs(userFormData.value.exp_date).valueOf() / 1000)
      : undefined;

    if (userDialogIsEdit.value) {
      const editData: any = {
        nick_name: userFormData.value.nick_name,
      };
      if (userFormData.value.init_password) {
        editData.init_password = userFormData.value.init_password;
      }
      if (expTimestamp) {
        editData.exp = expTimestamp;
      }
      await updateTenantUser(userFormData.value.id, editData);
      showToastOk("编辑成功");
    } else {
      await createTenantUser({
        nick_name: userFormData.value.nick_name,
        account: userFormData.value.account,
        init_password: userFormData.value.init_password,
        exp: expTimestamp,
      });
      showToastOk("新增成功");
    }
    userDialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    userDialogLoading.value = false;
  }
};

const banDialogShow = ref(false);
const banTarget = ref<any>(null);
const banSubmitLoading = ref(false);
const banFormRef = ref<any>(null);
const banFormInit = {
  grade: "TEMP",
  release_time: "",
  describe: "",
};
const banForm = reactive({ ...banFormInit });
const banReleaseShortcuts = [
  { text: "30分钟", value: () => dayjs().add(30, "minute").toDate() },
  { text: "1小时", value: () => dayjs().add(1, "hour").toDate() },
  { text: "3小时", value: () => dayjs().add(3, "hour").toDate() },
  { text: "12小时", value: () => dayjs().add(12, "hour").toDate() },
  { text: "1天", value: () => dayjs().add(1, "day").toDate() },
  { text: "3天", value: () => dayjs().add(3, "day").toDate() },
  { text: "7天", value: () => dayjs().add(7, "day").toDate() },
  { text: "30天", value: () => dayjs().add(30, "day").toDate() },
];

const banRules = reactive({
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

const openBanDialog = (row: any) => {
  banTarget.value = row;
  Object.assign(banForm, { ...banFormInit });
  banDialogShow.value = true;
};

const submitBan = async () => {
  if (!banFormRef.value) return;
  const valid = await banFormRef.value.validate((v: boolean) => v);
  if (!valid) return;

  try {
    await ElMessageBox.confirm(
      `确认封禁用户「${banTarget.value.nick_name || "未设置昵称"}」？封禁后该账号将立即下线。`,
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
      user_id: banTarget.value.id,
      grade: banForm.grade,
      describe: banForm.describe,
    };
    if (banForm.grade === "TEMP") {
      payload.release_time = banForm.release_time;
    }
    await banTenantUser(payload);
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
      `确认解封用户「${row.nick_name || "未设置昵称"}」？解封后该账号可正常登录。`,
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
    await unbanTenantUser({ user_id: row.id });
    showToastOk("解封成功");
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "解封失败");
  }
};

const handleForceLogout = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认强制登退用户「${row.nick_name || "未设置昵称"}」？该用户将立即下线。`,
      "确认登退",
      {
        confirmButtonText: "确认登退",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }
  showLoading("正在处理");
  try {
    await forceLogoutTenantUser({ user_id: row.id });
    showToastOk("已强制登退");
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "操作失败");
  }
};

const handleStatusChange = (value: number) => {
  statusActive.value = value;
  queryParams.value.status = value;
  queryParams.value.page = 1;
  queryListData(false);
};

async function queryListData(isRefresh: boolean = true) {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") {
        delete params[key];
      }
    });

    if (params.status == undefined) {
      params.status = -1;
    }

    const { data: response } = await queryTenantUserList(params);
    console.log(response.result);
    const rows = response.result.rows || [];

    for (let i = 0; i < rows.length; i++) {
      const item = rows[i];
      if (item.online_at) {
        item.online_at = item.online_at * 1000;
        item.online_class = `online-indicator--online`;
      } else {
        item.online_class = `online-indicator--offline`;
      }

      if (item.user_auths) {
        try {
          const authList = JSON.parse(item.user_auths);
          item.user_auths = authList.map((auth: any) => ({
            ...auth,
            typeText: authTypeMap[auth.identity_type] || auth.identity_type,
          }));
        } catch {
          item.user_auths = [];
        }
      } else {
        item.user_auths = [];
      }

      if (item.last_login_record) {
        try {
          item.last_login_record = JSON.parse(item.last_login_record);
        } catch (error) {
          console.error("解析用户登录信息失败", error);
        }
      }

      if (item.user_account) {
        try {
          item.user_account = JSON.parse(item.user_account);
        } catch (error) {
          console.error("解析用户账号信息失败", error);
        }
      }

      if (item.last_login_device) {
        try {
          item.last_login_device = JSON.parse(item.last_login_device);
        } catch (error) {
          console.error("解析用户登录设备信息失败", error);
        }
      }
    }

    dataList.value = rows;
    dataListTotal.value = response.result.total || 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  if (router.query.platform_id) {
    queryParams.value.platform_id = String(router.query.platform_id);
  }

  queryListData();
});

watch(
  () => router.query.platform_id,
  (platformId) => {
    statusActive.value = -1;
    queryParams.value = {
      page: 1,
      page_size: queryParams.value.page_size,
      nick_name: "",
      account: "",
      platform_id: platformId ? String(platformId) : "",
    };
    queryListData();
  },
);
</script>

<style lang="scss" scoped>
.container-head {
  .el-segmented {
    --el-segmented-item-selected-color: #fff;
    --el-segmented-item-selected-bg-color: var(--el-color-primary);
    --el-border-radius-base: 14px;
  }
}

.user-info-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0;

  .avatar-wrapper {
    position: relative;
    flex-shrink: 0;
    width: 50px;
    height: 50px;

    .user-avatar {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      overflow: hidden;
      border: 2px solid transparent;
    }

    .user-avatar-empty {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #8a8e99;
      font-size: 16px;
      border: 2px solid transparent;
    }

    .online-indicator {
      position: absolute;
      bottom: -2px;
      right: -2px;
      width: 15px;
      height: 15px;
      border-radius: 50%;
      border: 2px solid #fff;

      &--online {
        background-color: #52c41a;
      }

      &--offline {
        background-color: #d9d9d9;
      }

      &--away {
        background-color: #faad14;
      }
    }
  }

  .user-detail {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    margin-left: 5px;

    .user-name-row {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 2px;
    }

    .user-name {
      font-size: 13px;
      font-weight: 500;
      color: #1f2937;
      line-height: 1.2;
    }

    .user-type-badge {
      font-size: 10px;
      padding: 3px 5px;
      line-height: 1;
      border-radius: 4px;
    }

    .user-meta {
      display: flex;
      align-items: center;
      font-size: 12px;
      column-gap: 8px;
      line-height: 1.2;
      margin-top: 5px;

      .platform-id {
        color: #6b7280;
      }

      .online-dot {
        font-size: 12px;
        line-height: 1;
        white-space: nowrap;

        &.online {
          color: #52c41a !important;
        }

        &.offline {
          color: #9ca3af;
        }
      }
    }
  }
}

.compact-info {
  display: flex;
  flex-direction: column;

  .info-row {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;

    .info-label {
      color: #9ca3af;
      min-width: 28px;
    }

    .info-value {
      color: #374151;
      flex: 1;
    }

    .role-tags {
      display: flex;
      gap: 4px;
      flex-wrap: wrap;
    }
  }
}

.compact-active {
  display: flex;
  flex-direction: column;
  gap: 2px;

  .active-row {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    font-size: 12px;

    .active-label {
      color: #9ca3af;
      min-width: 28px;
    }

    .active-value {
      color: #374151;

      &.active-recent {
        color: #52c41a;
      }
    }
  }
}

.id-text {
  font-size: 12px;
  color: #6b7280;
  font-weight: 500;
}

.auth-methods {
  .no-auth {
    display: flex;
    align-items: center;

    .no-auth-text {
      font-size: 12px;
      color: #9ca3af;
    }
  }

  .auth-list {
    display: flex;
    flex-direction: column;
    gap: 2px;

    .auth-item {
      display: flex;
      align-items: center;
      gap: 6px;
      font-size: 12px;

      .auth-type {
        color: #6b7280;
        min-width: 90px;
        flex-shrink: 0;
        text-align: right;
      }

      .auth-identifier {
        color: #374151;
        font-size: 12px;
        font-family: monospace;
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
</style>
