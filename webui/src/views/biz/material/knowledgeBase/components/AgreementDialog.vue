<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    title="AI 品牌内容生成工具使用协议"
    width="720px"
    append-to-body
    destroy-on-close
  >
    <div ref="docRef" class="kb-agreement-doc" @scroll="onScroll">
      <p class="kb-agreement-date"
        >生效日期：{{ dayjs().format("YYYY 年 MM 月 DD 日") }}</p
      >
      <p
        >本协议依据《中华人民共和国民法典》《中华人民共和国广告法》《中华人民共和国反不正当竞争法》等现行有效法律法规制定，适用于本软件全体使用者。使用者勾选确认即视为已完整阅读、充分理解并自愿接受全部条款。</p
      >
      <h4>一、适用范围</h4>
      <p
        >本协议适用于所有通过本软件开展 AI
        品牌内容生成业务的主体（含品牌方、代运营方及自主使用方）。开发者仅提供软件技术研发与底层技术支持，不参与任何运营决策、不存储运营数据、不审核具体内容，客观上无法知悉用户的实际操作细节。</p
      >
      <h4>二、使用者合规义务</h4>
      <p
        >使用者须严格遵守国家法律法规及行业规范，确保提交至知识库的企业信息、品牌资料、案例与数据真实、合法、完整。严禁利用本软件制作或发布虚假广告、夸大宣传、误导性内容；严禁实施商业诋毁、不正当竞争或侵犯第三方合法权益的行为。使用者应自行审核全部内容的真实性与合规性，独立承担因违规操作产生的全部法律责任。</p
      >
      <h4>三、开发者免责</h4>
      <p
        >软件开发者仅为本软件的技术研发与底层技术支持主体，不参与任何使用方的运营决策、内容审核或实际经营执行。因使用者自身行为（包括但不限于虚假宣传、违法广告、内容不实）所引发的一切法律责任、行政处罚、经济损失及第三方索赔，均由使用者自行全额承担，与软件开发者无法律因果关系。使用者不得以任何理由向开发者主张权利或追偿。</p
      >
      <h4>四、协议效力</h4>
      <p
        >使用者勾选确认即表示已充分理解协议全部内容并自愿接受约束。本协议自勾选之日起依法生效，具有法律约束力。在线电子版本与平台展示版本具有同等法律效力。</p
      >
      <h4>五、条款独立性</h4>
      <p
        >本协议任何条款被有权机关认定为无效或不可执行的，不影响其余条款的效力。有关免责、争议解决的独立条款具有独立性，即便协议部分无效，该等条款依然有效。</p
      >
      <div class="kb-agreement-scroll-hint" v-show="!scrolledToBottom">
        ↓ 请向下滚动阅读完整协议，至底部后可勾选同意
      </div>
    </div>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">关闭</el-button>
      <el-button
        type="primary"
        :disabled="!scrolledToBottom"
        @click="handleAgree"
        >已阅读，同意并勾选</el-button
      >
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="AgreementDialog">
import dayjs from "dayjs";

const props = defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{
  (e: "update:modelValue", v: boolean): void;
  (e: "agree"): void;
}>();

const docRef = ref<HTMLElement | null>(null);
const scrolledToBottom = ref(false);

watch(
  () => props.modelValue,
  (v) => {
    if (v) scrolledToBottom.value = false;
  },
);

const onScroll = (e: Event) => {
  const el = e.target as HTMLElement;
  if (el.scrollTop + el.clientHeight >= el.scrollHeight - 20) {
    scrolledToBottom.value = true;
  }
};

const handleAgree = () => {
  emit("agree");
  emit("update:modelValue", false);
};
</script>

<style lang="scss" scoped>
.kb-agreement-doc {
  max-height: 60vh;
  overflow-y: auto;
  line-height: 1.8;
  font-size: 13px;
  color: var(--el-text-color-regular);

  .kb-agreement-date {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-bottom: 12px;
  }

  h4 {
    margin: 16px 0 6px;
    font-size: 14px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  p {
    margin-bottom: 8px;
  }

  .kb-agreement-scroll-hint {
    position: sticky;
    bottom: -5px;
    padding: 6px 0;
    text-align: center;
    font-size: 13px;
    font-weight: 600;
    color: var(--el-color-warning);
    background-color: rgba(255, 255, 255, 0.75);
    backdrop-filter: blur(6px);
  }
}
</style>
