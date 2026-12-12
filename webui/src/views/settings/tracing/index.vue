<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">系统链路追踪配置</h5>
        </div>
        <el-button type="primary" @click="onSave">保存</el-button>
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0"
        >保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >
      <el-tabs v-model="activeTab" @tab-change="onTabChange">
        <el-tab-pane label="追踪配置" name="otel">
          <div class="form" v-if="formData">
            <el-form
              ref="otelFormRef"
              :model="formData"
              :rules="otelRules"
              style="max-width: 70%"
              label-position="right"
              label-width="auto"
            >
              <div class="flex" style="flex-direction: column; row-gap: 10px">
                <div class="item">
                  <el-form-item label="启用链路追踪">
                    <div class="content-item">
                      <el-switch
                        v-model="formData.enabled"
                        inline-prompt
                        style="
                          --el-switch-on-color: var(--el-color-success);
                          --el-switch-off-color: #ff4949;
                        "
                        active-text="启用"
                        inactive-text="关闭"
                      />
                    </div>
                    <span class="form-item-desc"
                      >true：启用链路追踪；false：完全关闭、零开销。</span
                    >
                  </el-form-item>
                  <el-form-item label="导出器">
                    <div class="content-item">
                      <el-select
                        v-model="formData.exporter"
                        placeholder="请选择"
                      >
                        <el-option label="OTLP" value="otlp" />
                        <el-option label="Stdout" value="stdout" />
                      </el-select>
                    </div>
                    <span class="form-item-desc"
                      >OTLP：通过 OTLP gRPC 协议发送到
                      Jaeger/Collector；Stdout：Span 数据打印到终端。不填默认走
                      stdout。</span
                    >
                  </el-form-item>
                  <el-form-item label="采样率">
                    <div class="content-item">
                      <el-input-number
                        v-model="formData.sample_ratio"
                        :min="0"
                        :max="1"
                        :step="0.1"
                        controls-position="right"
                      />
                    </div>
                    <span class="form-item-desc"
                      >仅生产环境生效。1 = 全采样，0.1 = 采 10%，0 会自动修正为
                      0.1；开发环境忽略此配置，始终全采样。采样策略为
                      ParentBased：一条链路要么全采要么全不采。</span
                    >
                  </el-form-item>
                  <el-form-item label="MySQL 追踪" v-if="formData.enabled">
                    <div class="content-item">
                      <el-switch
                        v-model="formData.mysql_enabled"
                        inline-prompt
                        style="
                          --el-switch-on-color: var(--el-color-success);
                          --el-switch-off-color: #ff4949;
                        "
                        active-text="启用"
                        inactive-text="关闭"
                      />
                    </div>
                    <span class="form-item-desc"
                      >是否对 MySQL 查询生成
                      Span。关闭可减少追踪数据量与开销，仅在总开关启用时生效。</span
                    >
                  </el-form-item>
                  <el-form-item label="Redis 追踪" v-if="formData.enabled">
                    <div class="content-item">
                      <el-switch
                        v-model="formData.redis_enabled"
                        inline-prompt
                        style="
                          --el-switch-on-color: var(--el-color-success);
                          --el-switch-off-color: #ff4949;
                        "
                        active-text="启用"
                        inactive-text="关闭"
                      />
                    </div>
                    <span class="form-item-desc"
                      >是否对 Redis 操作生成
                      Span。关闭可减少追踪数据量与开销，仅在总开关启用时生效。</span
                    >
                  </el-form-item>
                  <el-form-item
                    label="OTLP 地址"
                    v-if="formData.exporter === 'otlp'"
                  >
                    <div class="content-item">
                      <el-input
                        v-model="formData.otlp.endpoint"
                        placeholder="请输入 IP:端口"
                      />
                    </div>
                    <span class="form-item-desc"
                      >Jaeger/Collector 的 OTLP gRPC
                      接收地址，格式：IP:端口（对应 Jaeger 容器的 4317
                      端口）。不填默认 localhost:4317。</span
                    >
                  </el-form-item>
                  <el-form-item label="UI 地址" prop="ui_url">
                    <div class="content-item">
                      <el-input
                        v-model="formData.ui_url"
                        placeholder="请输入 Jaeger UI 地址，如 http://127.0.0.1:16686"
                      />
                    </div>
                  </el-form-item>
                </div>
              </div>
            </el-form>
          </div>
        </el-tab-pane>

        <el-tab-pane label="受限用户" name="jaeger">
          <div class="jaeger-pane">
            <div class="jaeger-section">
              <div class="jaeger-section-title">添加用户</div>
              <el-select
                v-model="selectUserId"
                filterable
                remote
                clearable
                :remote-method="onSearch"
                :loading="searchLoading"
                placeholder="搜索登录账号添加用户"
                popper-class="tracing-user-popper"
                @change="onSelectUser"
                style="width: 360px"
              >
                <el-option
                  v-for="u in searchResults"
                  :key="u.id"
                  :label="u.nick_name || '未设置昵称'"
                  :value="u.id"
                >
                  <div class="search-option">
                    <img :src="u.avatar || emptyAvatar" class="search-avatar" />
                    <span class="search-name">{{
                      u.nick_name || "未设置昵称"
                    }}</span>
                    <span class="search-id">ID:{{ u.id }}</span>
                  </div>
                </el-option>
              </el-select>
              <span class="form-item-desc"
                >搜索后台用户账号，选中后添加到下方列表。仅列表中的用户可访问链路追踪后台服务。添加或移除后需点击右上角「保存」生效。</span
              >
            </div>

            <div class="jaeger-section">
              <div class="jaeger-section-title">
                已授权用户（{{ allowedUsers.length }}）
              </div>
              <div class="user-chips" v-if="allowedUsers.length > 0">
                <div class="user-chip" v-for="u in allowedUsers" :key="u.id">
                  <img :src="u.avatar || emptyAvatar" class="chip-avatar" />
                  <span class="chip-name">{{
                    u.nick_name || "未设置昵称"
                  }}</span>
                  <span class="chip-id">ID:{{ u.id }}</span>
                  <el-icon class="chip-close" @click="onRemoveUser(u.id)">
                    <Close />
                  </el-icon>
                </div>
              </div>
              <el-empty
                v-else
                description="暂未添加任何用户"
                :image-size="80"
              />
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>
<script setup lang="ts" name="tracing">
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";
import { batchUserInfo, searchAdminUser } from "@/api/user/userBrief";
import emptyAvatar from "@/assets/imgs/r/empty-avatar.jpg";

const loading = ref(false);
const formData = ref<any>(null);
let timeoutInstance: any = null;
const configKey = "otel";

const defaultConfig = {
  enabled: true,
  exporter: "otlp",
  sample_ratio: 0.1,
  mysql_enabled: true,
  redis_enabled: true,
  ui_url: "",
  otlp: {
    endpoint: "localhost:4317",
  },
};

const activeTab = ref<string>("otel");

const allowedUserIds = ref<any[]>([]);
const allowedUsers = ref<any[]>([]);
const selectUserId = ref<any>(null);
const searchResults = ref<any[]>([]);
const searchLoading = ref(false);
const jaegerLoaded = ref(false);
let searchTimer: any = null;

const isAdded = (id: any) =>
  allowedUserIds.value.some((x) => String(x) === String(id));

const isSuperAdmin = (id: any) => String(id) === "1";

const otelFormRef = ref();
const otelRules = {
  ui_url: [{ required: true, message: "请输入 UI 地址", trigger: "blur" }],
};

const submitForm = async () => {
  const valid = await otelFormRef.value?.validate().catch(() => false);
  if (!valid) return;
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({ key: configKey, config: { ...formData.value } });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};

function onSave() {
  if (activeTab.value === "jaeger") {
    submitJaeger();
  } else {
    submitForm();
  }
}

function buildConfig(result: any) {
  const otlp = result?.otlp || {};
  return {
    enabled: result?.enabled ?? defaultConfig.enabled,
    exporter: result?.exporter ?? defaultConfig.exporter,
    sample_ratio: result?.sample_ratio ?? defaultConfig.sample_ratio,
    mysql_enabled: result?.mysql_enabled ?? defaultConfig.mysql_enabled,
    redis_enabled: result?.redis_enabled ?? defaultConfig.redis_enabled,
    ui_url: result?.ui_url ?? defaultConfig.ui_url,
    otlp: {
      endpoint: otlp.endpoint ?? defaultConfig.otlp.endpoint,
    },
  };
}

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig(configKey);
    if (!response.result || Object.keys(response.result).length === 0) {
      formData.value = buildConfig(null);
      return;
    }

    formData.value = buildConfig(response.result);
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

async function loadJaeger() {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig("jaeger");
    const result = response.result || {};
    const ids = (
      Array.isArray(result.allowed_user_ids) ? result.allowed_user_ids : []
    ).filter((id: any) => !isSuperAdmin(id));
    allowedUserIds.value = ids;

    if (ids.length > 0) {
      const { data: resp } = await batchUserInfo(ids);
      const list = (Array.isArray(resp.result) ? resp.result : []).filter(
        (u: any) => !isSuperAdmin(u.id),
      );
      allowedUsers.value = list.map((u: any) => ({
        id: u.id,
        nick_name: u.nick_name,
        avatar: u.avatar,
      }));
    } else {
      allowedUsers.value = [];
    }
    jaegerLoaded.value = true;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

function onTabChange(name: string | number) {
  if (name === "jaeger" && !jaegerLoaded.value) {
    loadJaeger();
  }
}

function onSearch(query: string) {
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(async () => {
    searchLoading.value = true;
    try {
      const { data: resp } = await searchAdminUser({
        account: query,
        page: 1,
        page_size: 20,
      });
      searchResults.value = (resp.result?.rows || []).filter(
        (u: any) => !isSuperAdmin(u.id),
      );
    } catch (error: any) {
      searchResults.value = [];
    } finally {
      searchLoading.value = false;
    }
  }, 300);
}

function onSelectUser(id: any) {
  if (!id) return;
  if (isSuperAdmin(id)) {
    showToastFail("超级管理员拥有所有权限，无需添加");
    selectUserId.value = null;
    return;
  }
  if (isAdded(id)) {
    showToastFail("该用户已在列表中");
    selectUserId.value = null;
    return;
  }
  const u = searchResults.value.find((x) => String(x.id) === String(id));
  if (u) {
    allowedUsers.value.push({
      id: u.id,
      nick_name: u.nick_name,
      avatar: u.avatar,
    });
    allowedUserIds.value.push(id);
  }
  selectUserId.value = null;
}

function onRemoveUser(id: any) {
  allowedUserIds.value = allowedUserIds.value.filter(
    (x) => String(x) !== String(id),
  );
  allowedUsers.value = allowedUsers.value.filter(
    (u) => String(u.id) !== String(id),
  );
}

async function submitJaeger() {
  showLoading();
  try {
    await saveSettingConfig({
      key: "jaeger",
      config: { allowed_user_ids: allowedUserIds.value },
    });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
}

onUnmounted(() => {
  clearTimeout(timeoutInstance);
  if (searchTimer) clearTimeout(searchTimer);
});

getConfigRequest();
</script>
<style lang="scss" scoped>
.form {
  display: flex;
  flex-direction: column;

  .item {
    .content-item {
      width: 100%;
      display: flex;
      align-items: center;
    }

    .unit {
      font-size: 13px;
      margin: 0 10px;
    }
  }
  .item:nth-child(1) {
    margin-top: 0;
  }
}

.form-item-desc {
  display: flex;
  font-size: 12px;
  color: #a8a8a8;
  line-height: 1.5;
  margin-top: 5px;
}

.jaeger-pane {
  display: flex;
  flex-direction: column;
  gap: 24px;

  .jaeger-section-title {
    font-size: 14px;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }

  .user-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .user-chip {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    background: #f5f7fa;
    border-radius: 24px;

    .chip-avatar {
      width: 28px;
      height: 28px;
      border-radius: 50%;
      object-fit: cover;
      flex-shrink: 0;
    }

    .chip-name {
      font-size: 13px;
      color: #303133;
    }

    .chip-id {
      font-size: 12px;
      color: #909399;
    }

    .chip-close {
      cursor: pointer;
      color: #909399;
      margin-left: 2px;

      &:hover {
        color: var(--el-color-danger);
      }
    }
  }
}

.search-option {
  display: flex;
  align-items: center;
  gap: 8px;
  line-height: 1;

  .search-avatar {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .search-name {
    flex: 1;
  }

  .search-id {
    font-size: 12px;
    color: #909399;
  }
}
</style>

<style lang="scss">
.tracing-user-popper .el-select-dropdown__item {
  height: auto;
  line-height: 1.5;
  padding: 8px 12px;
}
</style>
