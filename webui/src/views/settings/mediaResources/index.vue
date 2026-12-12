<template>
  <div class="full-layout media-resource-settings">
    <div class="card m-15" v-loading="loading">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">媒体资源配置</h5>
        </div>
        <div class="settings-actions">
          <span v-if="saved" role="status">已保存</span>
          <el-button
            type="primary"
            :loading="saving"
            :disabled="!token.trim() || loading || balanceLoading"
            @click="save"
          >
            保存
          </el-button>
        </div>
      </div>

      <el-alert
        v-if="error"
        :title="error"
        type="error"
        :closable="false"
        show-icon
        class="settings-alert"
      />

      <div class="settings-data">
        <el-form label-position="top" :disabled="loading || saving" @submit.prevent="save">
          <section class="settings-section">
            <h6>访问凭证</h6>
            <el-form-item label="主系统媒体资源 Token">
              <el-input
                v-model="token"
                type="password"
                show-password
                autocomplete="new-password"
                :placeholder="configured ? '输入新 Token 以更换' : '粘贴主系统签发的 Token'"
                @input="saved = false"
              />
              <p v-if="configured" class="form-item-desc token-configured">
                已配置 Token。为保护凭证，输入框默认留空。更换时填写新 Token 并保存。
              </p>
              <p v-else class="form-item-desc">填写开通账号后收到的 Token。</p>
            </el-form-item>
          </section>
        </el-form>

        <section class="settings-section">
          <h6>账户余额</h6>
          <div v-if="configured" class="balance-row">
            <span>人民币余额</span>
            <strong role="status">{{ balanceLoading ? "查询中…" : formattedBalance }}</strong>
            <el-button
              size="small"
              icon="RefreshRight"
              :loading="balanceLoading"
              :disabled="loading || saving || balanceCoolingDown"
              @click="refreshBalance"
            >
              {{ balanceCoolingDown ? "请稍后刷新" : "刷新余额" }}
            </el-button>
          </div>
          <p v-else class="balance-placeholder">保存 Token 后可查询余额。</p>
          <el-alert
            v-if="balanceError"
            :title="balanceError"
            type="warning"
            :closable="false"
            show-icon
            class="settings-alert"
          />
        </section>
      </div>

      <section class="configuration-guide" aria-label="媒体资源使用说明">
        <div class="guide-details">
          <h6>开通与使用</h6>
          <dl>
            <dt>开通账号</dt>
            <dd>扫码联系源构互联开通媒体资源并获取 Token，然后在本页填写并保存。</dd>
            <dt>报价与投稿</dt>
            <dd>在「文章发布 → 媒体资源发布」选择媒体、获取报价并投稿，在「投稿订单」查询进度。</dd>
            <dt>计费与充值</dt>
            <dd>投稿费用按确认的报价从主系统媒体资源账号的人民币余额扣除。余额不足时，可扫码联系充值，到账后点击「刷新余额」。</dd>
          </dl>
        </div>
        <figure class="support-contact">
          <img :src="supportQR" alt="GRXC2312 联系二维码" width="160" height="161" />
          <figcaption>
            <strong>GRXC2312</strong>
            <span>开通、充值或遇到问题，扫码添加好友，备注「媒体资源」。</span>
          </figcaption>
        </figure>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";

const configKey = "media_resources";
const balanceRefreshCooldownMs = 30_000;
const supportQR = `${import.meta.env.BASE_URL}qrcode.jpg`;
const configured = ref(false);
const token = ref("");
const loading = ref(false);
const saving = ref(false);
const saved = ref(false);
const error = ref("");
const balanceFen = ref<number | null>(null);
const balanceLoading = ref(false);
const balanceCoolingDown = ref(false);
let balanceCooldownTimer: ReturnType<typeof setTimeout> | undefined;
const balanceError = ref("");
const currency = new Intl.NumberFormat("zh-CN", {
  style: "currency",
  currency: "CNY",
});
const formattedBalance = computed(() =>
  balanceFen.value === null ? "—" : currency.format(balanceFen.value / 100),
);

function message(value: unknown) {
  const data = value as { message?: string; msg?: string; err_msg?: string };
  return data?.message || data?.msg || data?.err_msg || "媒体资源配置请求失败";
}

function refreshBalance() {
  if (loading.value || saving.value || balanceCoolingDown.value) return;
  void loadBalance();
}

async function readConfig() {
  clearTimeout(balanceCooldownTimer);
  balanceCoolingDown.value = true;
  balanceCooldownTimer = setTimeout(() => {
    balanceCoolingDown.value = false;
  }, balanceRefreshCooldownMs);

  const { data } = await getSettingConfig(configKey);
  const result = data.result;
  configured.value = Boolean(result?.configured);
  const amount = result?.balance_fen;
  balanceFen.value = Number.isSafeInteger(amount) && amount >= 0 ? amount : null;
  balanceError.value = result?.balance_error || "";
}

async function loadBalance() {
  if (balanceLoading.value) return;
  balanceLoading.value = true;
  balanceError.value = "";
  try {
    await readConfig();
  } catch (value) {
    balanceError.value = "余额查询失败：" + message(value);
  } finally {
    balanceLoading.value = false;
  }
}

async function load() {
  loading.value = true;
  try {
    await readConfig();
  } catch (value) {
    error.value = message(value);
  } finally {
    loading.value = false;
  }
}

async function save() {
  if (saving.value || loading.value || balanceLoading.value || !token.value.trim()) return;
  saving.value = true;
  saved.value = false;
  error.value = "";
  try {
    await saveSettingConfig({ key: configKey, config: { token: token.value.trim() } });
    configured.value = true;
    token.value = "";
    saved.value = true;
    balanceError.value = "";
    void loadBalance();
  } catch (value) {
    error.value = message(value);
  } finally {
    saving.value = false;
  }
}

onMounted(() => void load());
onUnmounted(() => clearTimeout(balanceCooldownTimer));
</script>

<style scoped>
.media-resource-settings {
  overflow-y: auto;
}

.media-resource-settings > .card {
  padding: clamp(16px, 3vw, 28px);
  background: var(--el-bg-color, #fff);
}

.media-resource-settings .container-head {
  align-items: baseline;
  gap: 12px;
  margin-bottom: 28px;
}

.media-resource-settings .container-label {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 20px;
  font-weight: 600;
}

.media-resource-settings .container-label::after {
  display: none;
}

.settings-actions,
.balance-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
}

.settings-actions span {
  color: var(--el-color-success);
}

.settings-data {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: clamp(24px, 5vw, 64px);
}

.settings-section h6 {
  margin: 0 0 10px;
  font-size: 15px;
}

.settings-section :deep(.el-form-item) {
  margin-bottom: 0;
}

.settings-section :deep(.el-input) {
  max-width: 480px;
}

.token-configured {
  color: var(--el-color-danger);
  font-weight: 600;
}

.balance-row strong {
  color: var(--el-color-primary);
}

.balance-row strong {
  font-size: 28px;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.balance-row span,
.balance-placeholder {
  color: var(--el-text-color-secondary);
}

.balance-row span {
  flex-basis: 100%;
}

.balance-placeholder {
  margin: 0;
}

.settings-alert {
  margin-block: 12px;
}

.configuration-guide {
  display: flex;
  flex-wrap: wrap;
  gap: 24px clamp(24px, 5vw, 64px);
  margin-top: 40px;
}

.guide-details {
  flex: 1 1 380px;
  min-width: 0;
}

.guide-details h6 {
  margin: 0 0 16px;
  color: var(--el-text-color-primary);
  font-size: 16px;
}

.guide-details dl {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  align-items: baseline;
  gap: 12px 16px;
  margin: 0;
  line-height: 1.65;
}

.guide-details dt {
  color: var(--el-color-primary);
  font-weight: 600;
  text-align: start;
}

.guide-details dt:nth-of-type(2) {
  color: var(--el-color-success-dark-2);
}

.guide-details dt:nth-of-type(3) {
  color: var(--el-color-warning-dark-2);
}

.guide-details dd {
  margin: 0;
  color: var(--el-text-color-regular);
}

.support-contact {
  width: 190px;
  max-width: 100%;
  box-sizing: border-box;
  align-self: flex-start;
  margin: 0;
  text-align: center;
}

.support-contact img {
  display: block;
  width: min(160px, 100%);
  height: auto;
  margin: 0 auto 8px;
}

.support-contact figcaption {
  display: grid;
  gap: 4px;
}

.support-contact figcaption strong {
  color: var(--el-color-primary);
  font-size: 16px;
  letter-spacing: 0.04em;
}

.support-contact figcaption span {
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}

@media (max-width: 720px) {
  .settings-data {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 440px) {
  .guide-details dl {
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
  }

  .guide-details dt {
    justify-self: start;
  }

  .guide-details dd + dt {
    margin-top: 6px;
  }
}
</style>
