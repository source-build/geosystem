<template>
  <el-dialog
    :model-value="modelValue"
    :title="title"
    class="city-profile-dialog"
    fullscreen
    append-to-body
    :close-on-click-modal="false"
    :close-on-press-escape="!saving"
    :show-close="!saving"
    @update:model-value="!saving && emit('update:modelValue', $event)"
  >
    <div class="profile-shell">
      <slot />
      <div class="profile-editor">
        <div class="profile-heading">
          <div>
            <h3>城市资料</h3>
            <p class="profile-hint"
              >所有字段都可不填。只填写真实的本地事实；空白内容不会作为当地门店、案例或服务的依据。保存后，下次构建才会使用新资料。</p
            >
          </div>
          <span class="filled-count">已填写 {{ filledFieldCount }} 项</span>
        </div>
        <el-collapse v-model="activePanels">
          <el-collapse-item name="intro" title="城市定位与介绍">
            <div class="field-grid">
              <label
                >城市站定位<el-input
                  v-model="form.positioning"
                  maxlength="600"
                  type="textarea"
                  :rows="3"
                  placeholder="在这座城市提供什么、面向谁"
              /></label>
              <label
                >城市简介<el-input
                  v-model="form.overview"
                  maxlength="1200"
                  type="textarea"
                  :rows="3"
                  placeholder="真实的本地业务概况"
              /></label>
              <label
                >目标客户<el-input
                  v-model="form.audience"
                  maxlength="600"
                  type="textarea"
                  :rows="3"
                  placeholder="本地客户群体与需求"
              /></label>
              <label
                >本地优势<el-input
                  v-model="form.advantages"
                  maxlength="800"
                  type="textarea"
                  :rows="3"
                  placeholder="能够核实的城市特色与服务优势"
              /></label>
            </div>
          </el-collapse-item>

          <el-collapse-item name="coverage" title="服务覆盖与方式">
            <div class="field-grid">
              <label
                >服务区域<el-input
                  v-model="form.service_areas"
                  maxlength="1000"
                  type="textarea"
                  :rows="2"
                  placeholder="实际覆盖的区县、商圈或服务范围"
              /></label>
              <label
                >服务方式<el-input
                  v-model="form.service_methods"
                  maxlength="600"
                  type="textarea"
                  :rows="2"
                  placeholder="上门、到店、远程等实际支持的方式"
              /></label>
              <label
                >服务时间<el-input
                  v-model="form.service_hours"
                  maxlength="400"
                  placeholder="实际服务时段"
              /></label>
              <label
                >响应说明<el-input
                  v-model="form.response_time"
                  maxlength="400"
                  placeholder="真实可兑现的响应安排"
              /></label>
            </div>
          </el-collapse-item>

          <el-collapse-item name="services" title="本地服务项目">
            <div
              v-for="(item, index) in form.services"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>服务 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.services.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >服务名称<el-input
                    v-model="item.name"
                    maxlength="200"
                    placeholder="本地实际提供的服务"
                /></label>
                <label
                  >适用人群<el-input
                    v-model="item.audience"
                    maxlength="300"
                    placeholder="适用客户或场景"
                /></label>
                <label class="field-wide"
                  >服务内容<el-input
                    v-model="item.description"
                    maxlength="1200"
                    type="textarea"
                    :rows="2"
                    placeholder="实际服务范围与内容"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.services.length >= 20"
              @click="
                form.services.push({ name: '', description: '', audience: '' })
              "
              >添加服务</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="outlets" title="本地网点与办公地点">
            <div
              v-for="(item, index) in form.outlets"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>网点 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.outlets.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >网点名称<el-input
                    v-model="item.name"
                    maxlength="200"
                    placeholder="门店或服务点名称"
                /></label>
                <label
                  >所在区域<el-input
                    v-model="item.district"
                    maxlength="200"
                    placeholder="区县或商圈"
                /></label>
                <label class="field-wide"
                  >详细地址<el-input
                    v-model="item.address"
                    maxlength="600"
                    placeholder="可公开的真实地址"
                /></label>
                <label
                  >营业时间<el-input
                    v-model="item.business_hours"
                    maxlength="300"
                    placeholder="实际营业时间"
                /></label>
                <label
                  >网点电话<el-input
                    v-model="item.phone"
                    maxlength="100"
                    placeholder="可公开的电话"
                /></label>
                <label class="field-wide"
                  >网点说明<el-input
                    v-model="item.description"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="网点服务与特色"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.outlets.length >= 20"
              @click="
                form.outlets.push({
                  name: '',
                  district: '',
                  address: '',
                  business_hours: '',
                  phone: '',
                  description: '',
                })
              "
              >添加网点</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="team" title="本地团队">
            <div
              v-for="(item, index) in form.team"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>成员 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.team.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >姓名<el-input
                    v-model="item.name"
                    maxlength="200"
                    placeholder="可公开的成员姓名"
                /></label>
                <label
                  >职责<el-input
                    v-model="item.role"
                    maxlength="300"
                    placeholder="负责的岗位或服务"
                /></label>
                <label class="field-wide"
                  >介绍<el-input
                    v-model="item.description"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="真实经验与职责"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.team.length >= 20"
              @click="form.team.push({ name: '', role: '', description: '' })"
              >添加成员</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="cases" title="本地项目案例">
            <div
              v-for="(item, index) in form.cases"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>案例 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.cases.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >案例标题<el-input
                    v-model="item.title"
                    maxlength="200"
                    placeholder="可公开的项目名称"
                /></label>
                <label
                  >行业<el-input
                    v-model="item.industry"
                    maxlength="200"
                    placeholder="客户行业"
                /></label>
                <label class="field-wide"
                  >项目背景<el-input
                    v-model="item.background"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="客户需求与项目情况"
                /></label>
                <label class="field-wide"
                  >实施做法<el-input
                    v-model="item.approach"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="实际采取的措施"
                /></label>
                <label class="field-wide"
                  >真实结果<el-input
                    v-model="item.result"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="有依据的成果；没有可留空"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.cases.length >= 20"
              @click="
                form.cases.push({
                  title: '',
                  industry: '',
                  background: '',
                  approach: '',
                  result: '',
                })
              "
              >添加案例</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="events" title="城市活动与动态">
            <div
              v-for="(item, index) in form.events"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>动态 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.events.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >标题<el-input
                    v-model="item.title"
                    maxlength="200"
                    placeholder="活动或动态名称"
                /></label>
                <label
                  >日期<el-input
                    v-model="item.date"
                    maxlength="100"
                    placeholder="例如 2026-10-07"
                /></label>
                <label class="field-wide"
                  >内容<el-input
                    v-model="item.description"
                    maxlength="1200"
                    type="textarea"
                    :rows="2"
                    placeholder="已发生或确定的信息"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.events.length >= 20"
              @click="
                form.events.push({ title: '', date: '', description: '' })
              "
              >添加动态</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="certifications" title="本地资质与证明">
            <div
              v-for="(item, index) in form.certifications"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>资质 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.certifications.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label
                  >名称<el-input
                    v-model="item.name"
                    maxlength="200"
                    placeholder="可核实的资质或荣誉"
                /></label>
                <label
                  >适用范围<el-input
                    v-model="item.scope"
                    maxlength="300"
                    placeholder="适用城市、机构或业务"
                /></label>
                <label class="field-wide"
                  >说明<el-input
                    v-model="item.description"
                    maxlength="1000"
                    type="textarea"
                    :rows="2"
                    placeholder="证明内容与限制"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.certifications.length >= 20"
              @click="
                form.certifications.push({
                  name: '',
                  scope: '',
                  description: '',
                })
              "
              >添加资质</el-button
            >
          </el-collapse-item>

          <el-collapse-item name="contact" title="本地联系方式">
            <div class="field-grid">
              <label
                >联系电话<el-input
                  v-model="form.contact.phone"
                  maxlength="200"
                  placeholder="仅填写真实可公开的电话"
              /></label>
              <label
                >电子邮箱<el-input
                  v-model="form.contact.email"
                  maxlength="200"
                  placeholder="本地联系邮箱"
              /></label>
              <label
                >微信或其他联系号<el-input
                  v-model="form.contact.wechat"
                  maxlength="200"
                  placeholder="可公开的联系号"
              /></label>
              <label
                >联系地址<el-input
                  v-model="form.contact.address"
                  maxlength="600"
                  placeholder="真实的本地联系地址"
              /></label>
              <label class="field-wide"
                >联系说明<el-input
                  v-model="form.contact.notes"
                  maxlength="1000"
                  type="textarea"
                  :rows="2"
                  placeholder="预约、接待等说明"
              /></label>
            </div>
          </el-collapse-item>

          <el-collapse-item name="faqs" title="本地常见问题">
            <div
              v-for="(item, index) in form.faqs"
              :key="index"
              class="entry-card"
            >
              <div class="entry-head"
                ><strong>问答 {{ index + 1 }}</strong
                ><el-button
                  link
                  type="danger"
                  @click="form.faqs.splice(index, 1)"
                  >移除</el-button
                ></div
              >
              <div class="field-grid">
                <label class="field-wide"
                  >问题<el-input
                    v-model="item.question"
                    maxlength="400"
                    placeholder="真实客户常问的问题"
                /></label>
                <label class="field-wide"
                  >回答<el-input
                    v-model="item.answer"
                    maxlength="1200"
                    type="textarea"
                    :rows="2"
                    placeholder="基于真实服务规则回答"
                /></label>
              </div>
            </div>
            <el-button
              :disabled="form.faqs.length >= 20"
              @click="form.faqs.push({ question: '', answer: '' })"
              >添加问答</el-button
            >
          </el-collapse-item>
        </el-collapse>
      </div>
    </div>
    <template #footer>
      <div class="profile-footer">
        <el-button :disabled="saving" @click="emit('update:modelValue', false)"
          >取消</el-button
        >
        <el-button
          type="primary"
          :loading="saving"
          @click="emit('save', JSON.parse(JSON.stringify(form)))"
          >{{ submitText || "保存城市资料" }}</el-button
        >
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { emptyCityProfile, type CityProfile } from "@/api/biz/siteBuilder";

type EditableProfile = CityProfile & {
  services: NonNullable<CityProfile["services"]>;
  outlets: NonNullable<CityProfile["outlets"]>;
  team: NonNullable<CityProfile["team"]>;
  cases: NonNullable<CityProfile["cases"]>;
  events: NonNullable<CityProfile["events"]>;
  certifications: NonNullable<CityProfile["certifications"]>;
  contact: NonNullable<CityProfile["contact"]>;
  faqs: NonNullable<CityProfile["faqs"]>;
};

const props = defineProps<{
  modelValue: boolean;
  title: string;
  profile: CityProfile;
  saving?: boolean;
  submitText?: string;
}>();
const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "save", value: CityProfile): void;
}>();
const profileSections = [
  "intro",
  "coverage",
  "services",
  "outlets",
  "team",
  "cases",
  "events",
  "certifications",
  "contact",
  "faqs",
];
const activePanels = ref<string[]>([...profileSections]);
const form = ref<EditableProfile>(editableProfile(emptyCityProfile()));
const filledFieldCount = computed(() => countFilledFields(form.value));

function countFilledFields(value: unknown): number {
  if (typeof value === "string") return value.trim() ? 1 : 0;
  if (Array.isArray(value))
    return value.reduce(
      (count: number, item: unknown) => count + countFilledFields(item),
      0,
    );
  if (value && typeof value === "object") {
    return Object.entries(value).reduce(
      (count, [key, item]) =>
        count + (key === "schema_version" ? 0 : countFilledFields(item)),
      0,
    );
  }
  return 0;
}

function editableProfile(source: CityProfile): EditableProfile {
  const data = JSON.parse(JSON.stringify(source)) as CityProfile;
  return {
    ...emptyCityProfile(),
    ...data,
    services: data.services || [],
    outlets: data.outlets || [],
    team: data.team || [],
    cases: data.cases || [],
    events: data.events || [],
    certifications: data.certifications || [],
    contact: {
      phone: "",
      email: "",
      wechat: "",
      address: "",
      notes: "",
      ...data.contact,
    },
    faqs: data.faqs || [],
  } as EditableProfile;
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      form.value = editableProfile(props.profile);
      activePanels.value = [...profileSections];
    }
  },
);
</script>

<style lang="scss" scoped>
:global(.city-profile-dialog.el-dialog) {
  display: flex;
  height: 100dvh;
  flex-direction: column;
  overflow: hidden;
  margin: 0;
}
:global(.city-profile-dialog .el-dialog__header) {
  flex: none;
  padding: 18px 28px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
:global(.city-profile-dialog .el-dialog__body) {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 26px 28px 40px;
  background: var(--el-fill-color-lighter);
}
:global(.city-profile-dialog .el-dialog__footer) {
  flex: none;
  padding: 14px 28px;
  border-top: 1px solid var(--el-border-color-lighter);
}
.profile-shell {
  width: 100%;
}
.profile-editor {
  margin-top: 18px;
  padding: 22px 26px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-bg-color);
}
.profile-footer {
  display: flex;
  width: 100%;
  justify-content: flex-end;
  gap: 8px;
}
.profile-footer .el-button {
  margin: 0;
}
.profile-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;
  h3 {
    margin: 0 0 6px;
    color: var(--el-text-color-primary);
    font-size: 17px;
  }
}
.profile-hint {
  margin: 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.6;
}
.filled-count {
  flex: none;
  padding: 6px 12px;
  border-radius: 6px;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 13px;
  font-weight: 600;
}
.field-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 12px;

  label {
    display: flex;
    min-width: 0;
    flex-direction: column;
    gap: 5px;
    color: var(--el-text-color-regular);
    font-size: 13px;
  }
  .field-wide {
    grid-column: span 2;
  }
}
.entry-card {
  margin-bottom: 12px;
  padding: 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-fill-color-lighter);

  .entry-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
    font-size: 13px;
  }
  .field-grid {
    margin-bottom: 0;
  }
}
@media (max-width: 1100px) {
  .field-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 600px) {
  :global(.city-profile-dialog .el-dialog__body) {
    padding: 16px;
  }
  :global(.city-profile-dialog .el-dialog__header),
  :global(.city-profile-dialog .el-dialog__footer) {
    padding: 14px 16px;
  }
  .profile-editor {
    padding: 16px;
  }
  .field-grid {
    grid-template-columns: 1fr;
    .field-wide {
      grid-column: 1;
    }
  }
}
</style>
