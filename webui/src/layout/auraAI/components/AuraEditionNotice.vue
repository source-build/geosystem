<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    title="意境AI版本说明"
    class="aura-edition-dialog"
    modal-class="aura-edition-overlay"
    transition="aura-edition-motion"
    width="min(780px, calc(100vw - 32px))"
    align-center
    append-to-body
    :close-on-click-modal="false"
  >
    <template #header>
      <div class="edition-hero">
        <div class="edition-brand">
          <img :src="logoSrc" alt="" width="36" height="36" />
          <span>意境AI · 创作工坊</span>
        </div>
        <h2>欢迎进入意境AI</h2>
        <p>你正在体验开源版。开源版仅提供简单的功能示例；正式商业版功能更丰富，创作更优惠。</p>
      </div>
    </template>

    <div class="edition-content">
      <div class="edition-list">
        <section class="edition-card">
          <header class="edition-card-header">
            <span class="edition-icon" aria-hidden="true"><el-icon><View /></el-icon></span>
            <div><h3>开源版</h3><p>简单功能示例 · 仅供预览</p></div>
            <span class="edition-badge">当前正在体验</span>
          </header>
          <ul class="edition-features">
            <li>可浏览工作台、商品套图、服饰套图，以及作品和算力演示页面。</li>
            <li>可筛选案例、查看成片详情，并体验部分创作配置。</li>
            <li>案例、作品和算力均为演示数据；不会实际生成、上传、充值或扣费。</li>
          </ul>
        </section>
        <section class="edition-card edition-card--full">
          <header class="edition-card-header">
            <span class="edition-icon edition-icon--full" aria-hidden="true"><el-icon><MagicStick /></el-icon></span>
            <div><h3>正式商业版</h3><p>更多创作功能 · 更优惠的创作方案</p></div>
            <span class="edition-badge">需单独咨询</span>
          </header>
          <ul class="edition-features">
            <li>提供更丰富的 AI 创作能力，可按开通范围实际提交创作任务并获取生成结果。</li>
            <li>从配置创作方案、查看任务进度，到管理和导出作品，支持更完整的使用流程。</li>
            <li>提供更优惠的创作方案，具体功能、计费及优惠以咨询确认为准。</li>
          </ul>
        </section>
      </div>
      <aside class="edition-consult">
        <strong>版本咨询</strong>
        <p>如需了解正式商业版的功能、创作优惠、开通方式或部署安排，请单独咨询。</p>
      </aside>
      <div class="edition-actions">
        <button type="button" @click="emit('update:modelValue', false)">
          继续体验开源版<el-icon aria-hidden="true"><ArrowRight /></el-icon>
        </button>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { ArrowRight, MagicStick, View } from "@element-plus/icons-vue";

defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ (event: "update:modelValue", value: boolean): void }>();
const logoSrc = `${import.meta.env.BASE_URL}auraLogo.svg`;
</script>

<style lang="scss" scoped>
:global(.aura-edition-overlay) {
  background: rgba(28, 21, 57, .48);
  backdrop-filter: blur(5px);
}

:global(.aura-edition-dialog.el-dialog) {
  --el-dialog-padding-primary: 0;
  --el-dialog-bg-color: #fff;
  max-height: calc(100dvh - 32px);
  overflow-y: auto;
  border: 1px solid rgba(124, 58, 237, .16);
  border-radius: 22px;
  box-shadow: 0 24px 70px rgba(40, 24, 84, .28);
  font-family: "PingFang SC", "Microsoft YaHei", system-ui, sans-serif;
}

:global(.aura-edition-dialog .el-dialog__header) { margin: 0; padding: 0; }
:global(.aura-edition-dialog .el-dialog__body) { padding: 0; }
:global(.aura-edition-dialog .el-dialog__headerbtn .el-dialog__close) { color: #fff; }
:global(.aura-edition-dialog .el-dialog__headerbtn:hover .el-dialog__close) { color: #f5d0fe; }
:global(.aura-edition-dialog .el-dialog__headerbtn:focus-visible) { outline: 2px solid #fff; outline-offset: -8px; border-radius: 14px; }

.edition-hero {
  padding: 30px 34px 29px;
  color: #fff;
  background: radial-gradient(ellipse at 92% 10%, rgba(244, 114, 182, .24), transparent 55%),
    linear-gradient(135deg, #312e81, #6d28d9 72%, #7c3aed);

  h2 { margin: 16px 0 8px; font-size: clamp(23px, 4vw, 30px); font-weight: 700; line-height: 1.25; }
  p { max-width: 590px; margin: 0; color: #eee5ff; font-size: 14px; line-height: 1.65; }
}

.edition-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-right: 32px;
  color: #f3e8ff;
  font-size: 13px;
  font-weight: 600;

  img { flex: none; width: 36px; height: 36px; border-radius: 10px; }
}

.edition-content { padding: 26px 34px 26px; color: #202237; }
.edition-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.edition-card {
  min-width: 0;
  padding: 18px;
  border: 1px solid #dcd8e8;
  border-radius: 16px;
  background: #fff;
}
.edition-badge {
  display: inline-flex;
  align-items: center;
  flex: none;
  margin-left: auto;
  padding: 3px 9px;
  border: 1px solid #dfdae9;
  border-radius: 6px;
  color: #41455c;
  background: #f3f1f7;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.4;
  white-space: nowrap;
}
.edition-card--full {
  border-color: #4d278e;
  color: #fff;
  background: linear-gradient(135deg, #2c205d, #5629a6);
  box-shadow: 0 7px 16px rgba(63, 31, 113, .16);

  .edition-badge {
    border-color: #decaff;
    color: #4f238a;
    background: #eee1ff;
  }
  .edition-card-header p, .edition-features { color: #eee7ff; }
  .edition-features li::marker { color: #dbc8ff; }
}
.edition-card-header {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-bottom: 14px;

  > div { flex: 1; min-width: 0; }
  h3 { margin: 0 0 3px; font-size: 17px; font-weight: 700; line-height: 1.35; }
  p { margin: 0; color: #53566a; font-size: 12px; line-height: 1.45; }
}
.edition-features {
  display: grid;
  gap: 9px;
  margin: 0;
  padding: 0 0 0 17px;
  list-style: disc;
  color: #53566a;
  font-size: 14px;
  line-height: 1.6;

  li::marker { color: #7c3aed; }
}
.edition-consult {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid #eee6fb;
  border-radius: 12px;
  background: #faf8fd;
  font-size: 13px;
  line-height: 1.6;

  strong { flex: none; color: #5b21b6; }
  p { margin: 0; color: #53566a; }
}

.edition-icon {
  display: grid;
  width: 34px;
  height: 34px;
  flex: none;
  place-items: center;
  border-radius: 10px;
  color: #6d28d9;
  background: #ede9fe;
  font-size: 17px;
}
.edition-icon--full { color: #a21caf; background: #fae8ff; }

.edition-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;

  button {
    display: inline-flex;
    min-height: 42px;
    align-items: center;
    justify-content: center;
    gap: 7px;
    padding: 0 16px;
    border: 0;
    border-radius: 10px;
    color: #fff;
    background: #6d28d9;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color .16s ease;

    &:hover { background: #5b21b6; }
    &:focus-visible { outline: 2px solid #6d28d9; outline-offset: 3px; }
  }
}

:global(.aura-edition-overlay.aura-edition-motion-enter-active) { transition: opacity .28s ease-out; }
:global(.aura-edition-overlay.aura-edition-motion-leave-active) { transition: opacity .18s ease-in; }
:global(.aura-edition-overlay.aura-edition-motion-enter-from),
:global(.aura-edition-overlay.aura-edition-motion-leave-to) { opacity: 0; }
:global(.aura-edition-motion-enter-active .aura-edition-dialog) { transition: transform .28s cubic-bezier(.2, .75, .3, 1); }
:global(.aura-edition-motion-leave-active .aura-edition-dialog) { transition: transform .18s ease-in; }
:global(.aura-edition-motion-enter-from .aura-edition-dialog) { transform: translateY(14px) scale(.98); }
:global(.aura-edition-motion-leave-to .aura-edition-dialog) { transform: translateY(6px) scale(.99); }

@media (max-width: 700px) {
  .edition-hero { padding: 22px 22px 20px; }
  .edition-content { padding: 18px; }
  .edition-list { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .edition-card { padding: 14px; }
  .edition-consult { flex-direction: column; gap: 4px; }
  .edition-actions button { width: 100%; }
}

@media (prefers-reduced-motion: reduce) {
  :global(.aura-edition-overlay.aura-edition-motion-enter-active),
  :global(.aura-edition-overlay.aura-edition-motion-leave-active),
  :global(.aura-edition-motion-enter-active .aura-edition-dialog),
  :global(.aura-edition-motion-leave-active .aura-edition-dialog) { transition: none; }
  :global(.aura-edition-motion-enter-from .aura-edition-dialog),
  :global(.aura-edition-motion-leave-to .aura-edition-dialog) { transform: none; }
  .edition-actions button { transition: none; }
}
</style>
