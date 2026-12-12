<template>
  <el-dialog
    :model-value="modelValue"
    :title="`${root?.name || '站点'} · 城市分站`"
    width="900px"
    append-to-body
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div v-loading="loading" class="city-stations">
      <div class="section-head">
        <span
          >城市站继承总站当前草稿与品牌设置；创建后可独立编辑、构建和发布。</span
        >
        <div>
          <el-button size="small" @click="loadStations()">刷新状态</el-button>
          <el-button type="primary" plain size="small" @click="openCreate"
            >添加城市分站</el-button
          >
        </div>
      </div>

      <el-table
        :data="stations"
        empty-text="尚未创建城市分站"
        max-height="360"
        @selection-change="selected = $event"
      >
        <el-table-column type="selection" width="42" />
        <el-table-column label="城市" min-width="110">
          <template #default="{ row }">{{ row.city_name }}</template>
        </el-table-column>
        <el-table-column label="分站" min-width="165">
          <template #default="{ row }">{{ row.project_name }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag
              :type="
                row.published_revision_id
                  ? 'success'
                  : row.build_status === 'failed'
                    ? 'danger'
                    : 'info'
              "
              size="small"
              >{{
                row.build_status === "failed"
                  ? "构建失败"
                  : row.build_status &&
                      !["completed", "cancelled"].includes(row.build_status)
                    ? "构建中"
                    : row.published_revision_id
                      ? "已发布"
                      : row.current_revision_id
                        ? "待发布"
                        : "未构建"
              }}</el-tag
            >
          </template>
        </el-table-column>
        <el-table-column
          label="操作"
          min-width="505"
          fixed="right"
          align="center"
          header-align="center"
        >
          <template #default="{ row }">
            <el-button link type="primary" @click="emit('edit', row.project_id)"
              >编辑站点</el-button
            >
            <el-tooltip
              content="请先完成构建，再使用 AI 站点优化"
              :disabled="!!row.current_revision_id"
            >
              <span class="refinement-entry">
                <el-button
                  class="refinement-action"
                  link
                  icon="MagicStick"
                  :disabled="!row.current_revision_id"
                  @click="emit('refine', row.project_id)"
                  >AI 站点优化</el-button
                >
              </span>
            </el-tooltip>
            <el-button link icon="DataAnalysis" @click="emit('analytics', row)"
              >访问统计</el-button
            >
            <el-button link @click="openFacts(row)">城市资料</el-button>
            <el-button
              link
              type="danger"
              icon="Delete"
              :loading="deletingId === row.project_id"
              :disabled="
                deletingId != null ||
                building ||
                publishing ||
                savingProfile ||
                loading
              "
              @click="deleteStation(row)"
              >删除</el-button
            >
            <el-button
              v-if="row.published_revision_id"
              link
              @click="openSite(row)"
              >访问</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="build-actions">
        <span
          >选中
          {{ selected.length }}
          个分站。构建按现有站点规则逐站计费，构建完成后才能发布。</span
        >
        <div>
          <el-button
            :loading="building"
            :disabled="!selected.length || publishing || deletingId != null"
            @click="buildSelected"
            >批量构建</el-button
          >
          <el-button
            type="primary"
            :loading="publishing"
            :disabled="
              !selected.some((item) => item.current_revision_id) ||
              building ||
              deletingId != null
            "
            @click="publishSelected"
            >批量发布已构建分站</el-button
          >
        </div>
      </div>
    </div>

    <CityPickerDialog
      v-model="cityPickerVisible"
      :cities="availableCities"
      :selected-code="selectedCityCode"
      :loading="cityLoading"
      :load-error="cityLoadError"
      @select="selectCity"
      @retry="loadCities"
    />

    <CityProfileEditor
      v-model="profileVisible"
      :title="
        profileStation
          ? `编辑 ${profileStation.city_name}分站资料`
          : '创建城市分站'
      "
      :profile="profileStation?.profile || draftProfile"
      :saving="savingProfile"
      :submit-text="profileStation ? '保存城市资料' : '创建城市分站'"
      @save="saveProfile"
    >
      <div v-if="!profileStation" class="create-city-field">
        <div class="create-city-label"
          >选择城市 <span>必选 · 每次创建一个城市分站</span></div
        >
        <button
          type="button"
          class="create-city-select"
          @click="cityPickerVisible = true"
        >
          <span>{{
            cityList.find((city) => city.code === selectedCityCode)?.name ||
            "选择城市"
          }}</span>
          <span class="city-select-arrow" aria-hidden="true"></span>
        </button>
        <p>将沿用总站当前草稿及品牌设置；创建后可以独立编辑、构建和发布。</p>
      </div>
    </CityProfileEditor>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { ElMessageBox } from "element-plus";
import { v4 as uuidv4 } from "uuid";
import { queryOpenCityList, type OpenCity } from "@/api/city";
import { getTenantUserAccountInfo } from "@/api/tenantAccount";
import CityPickerDialog from "@/views/biz/diagnosis/components/CityPickerDialog.vue";
import CityProfileEditor from "./CityProfileEditor.vue";
import { useProjectDeletion } from "../composables/useProjectDeletion";

import {
  createCityStations,
  createSiteBuild,
  emptyCityProfile,
  getSiteBuildQuote,
  publishSiteRevision,
  queryCityStations,
  updateCityStation,
  type CityProfile,
  type CityStation,
  type SiteProject,
} from "@/api/biz/siteBuilder";

const props = defineProps<{ modelValue: boolean; root: SiteProject | null }>();
const { deletingId, removeProject } = useProjectDeletion();
const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "edit", id: number): void;
  (event: "refine", id: number): void;
  (event: "changed", rootId: number): void;
  (event: "analytics", station: CityStation): void;
}>();
const cityList = ref<OpenCity[]>([]);
const cityLoading = ref(false);
const cityLoadError = ref(false);
const cityPickerVisible = ref(false);
const selectedCityCode = ref<number | null>(null);
const stations = ref<CityStation[]>([]);
const availableCities = computed(() =>
  cityList.value.filter(
    (city) =>
      !stations.value.some((station) => station.city_code === city.code),
  ),
);

const selected = ref<CityStation[]>([]);
const loading = ref(false);
const building = ref(false);
const publishing = ref(false);
const profileVisible = ref(false);
const draftProfile = ref<CityProfile>(emptyCityProfile());
const profileStation = ref<CityStation | null>(null);
const savingProfile = ref(false);
let stationsRequestSequence = 0;
onBeforeUnmount(() => {
  stationsRequestSequence++;
});

watch(
  () => props.root?.id,
  () => {
    selectedCityCode.value = null;
    cityPickerVisible.value = false;
    profileVisible.value = false;
    profileStation.value = null;
    draftProfile.value = emptyCityProfile();
  },
);
watch(
  () => [props.modelValue, props.root?.id],
  () => {
    stationsRequestSequence++;
    stations.value = [];
    selected.value = [];
    loading.value = false;
    if (props.modelValue && props.root?.id) {
      loadStations();
      if (!cityList.value.length && !cityLoading.value) loadCities();
    }
  },
);

async function loadCities() {
  cityLoading.value = true;
  cityLoadError.value = false;
  try {
    const { data: response } = await queryOpenCityList();
    if (response.code !== 0) throw response;
    cityList.value = response.result || [];
  } catch (error: any) {
    cityLoadError.value = true;
    showToastFail(error?.err_msg || "加载城市列表失败");
  } finally {
    cityLoading.value = false;
  }
}

function selectCity(code: number) {
  if (availableCities.value.some((city) => city.code === code))
    selectedCityCode.value = code;
}

async function loadStations(rootId = props.root?.id) {
  if (
    !rootId ||
    !props.modelValue ||
    props.root?.id !== rootId ||
    loading.value
  )
    return;
  const sequence = ++stationsRequestSequence;
  loading.value = true;
  try {
    const { data: response } = await queryCityStations(rootId);
    if (
      sequence !== stationsRequestSequence ||
      props.root?.id !== rootId ||
      !props.modelValue
    )
      return;
    if (response.code !== 0) throw response;
    stations.value = response.result || [];
    selected.value = [];
  } catch (error: any) {
    if (
      sequence === stationsRequestSequence &&
      props.root?.id === rootId &&
      props.modelValue
    ) {
      showToastFail(error?.err_msg || "加载城市分站失败");
    }
  } finally {
    if (sequence === stationsRequestSequence) loading.value = false;
  }
}

async function deleteStation(station: CityStation) {
  const rootId = props.root?.id;
  if (
    !rootId ||
    !props.modelValue ||
    loading.value ||
    building.value ||
    publishing.value ||
    savingProfile.value
  )
    return;
  const projectId = station.project_id;
  if (!(await removeProject({ id: projectId, name: station.project_name })))
    return;
  if (props.root?.id === rootId && props.modelValue) {
    stationsRequestSequence++;
    loading.value = false;
    stations.value = stations.value.filter(
      (item) => item.project_id !== projectId,
    );
    selected.value = selected.value.filter(
      (item) => item.project_id !== projectId,
    );
    if (profileStation.value?.project_id === projectId) {
      profileVisible.value = false;
      profileStation.value = null;
    }
  }
  emit("changed", rootId);
  await loadStations(rootId);
}

function openCreate() {
  profileStation.value = null;
  selectedCityCode.value = null;
  draftProfile.value = emptyCityProfile();
  profileVisible.value = true;
  if (!cityList.value.length && !cityLoading.value) loadCities();
}

function openFacts(station: CityStation) {
  profileStation.value = station;
  profileVisible.value = true;
}

async function saveProfile(profile: CityProfile) {
  if (savingProfile.value) return;
  if (new TextEncoder().encode(JSON.stringify(profile)).length > 32 * 1024) {
    showToastFail("城市资料超过 32 KB，请精简后保存");
    return;
  }
  const rootId = props.root?.id;
  if (!rootId) return;
  const station = profileStation.value;
  let city: OpenCity | undefined;
  if (!station) {
    city = availableCities.value.find(
      (item) => item.code === selectedCityCode.value,
    );
    if (!city) {
      showToastFail("请先选择城市");
      return;
    }
  }
  savingProfile.value = true;
  try {
    if (station) {
      const { data: response } = await updateCityStation(station.id, profile);
      if (response.code !== 0) throw response;
      showToastSuccess("城市资料已保存，下次构建生效");
    } else if (city) {
      const name = city.pinyin
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "");
      const slug = name
        .slice(0, 39 - String(city.code).length)
        .replace(/-+$/g, "");
      const { data: response } = await createCityStations(rootId, [
        {
          city_code: city.code,
          city_name: city.name,
          city_slug: `${/^[a-z]/.test(slug) ? slug : "city"}-${city.code}`,
          profile,
        },
      ]);
      if (response.code !== 0) throw response;
      showToastSuccess(`${city.name}分站已创建，可以继续编辑、构建和发布`);
    }
    emit("changed", rootId);
    if (props.root?.id === rootId && props.modelValue)
      profileVisible.value = false;
    await loadStations(rootId);
  } catch (error: any) {
    showToastFail(
      error?.err_msg || (station ? "保存城市资料失败" : "创建城市分站失败"),
    );
  } finally {
    savingProfile.value = false;
  }
}

function openSite(station: CityStation) {
  if (station.publication_url)
    window.open(station.publication_url, "_blank", "noopener,noreferrer");
}

async function publishSelected() {
  const rootId = props.root?.id;
  if (
    !rootId ||
    !props.modelValue ||
    publishing.value ||
    building.value ||
    loading.value ||
    deletingId.value != null
  )
    return;
  const targets = selected.value.filter(
    (station) =>
      station.current_revision_id &&
      station.current_revision_id !== station.published_revision_id,
  );
  if (!targets.length) {
    showToastFail("所选分站没有待发布的新版本");
    return;
  }
  publishing.value = true;
  let succeeded = 0;
  try {
    try {
      await ElMessageBox.confirm(
        `确认发布 ${targets.length} 个城市分站的最新构建版本？各分站会分别上线。`,
        "批量发布",
        { type: "warning" },
      );
    } catch {
      return;
    }
    if (props.root?.id !== rootId || !props.modelValue) return;
    for (const station of targets) {
      try {
        const { data: response } = await publishSiteRevision(
          station.project_id,
          station.current_revision_id!,
        );
        if (response.code !== 0) throw response;
        succeeded++;
      } catch (error: any) {
        showToastFail(
          `${station.city_name}发布失败：${error?.err_msg || "请重试"}`,
        );
      }
    }
    if (succeeded) {
      showToastSuccess(`已发布 ${succeeded}/${targets.length} 个城市分站`);
      emit("changed", rootId);
    }
    await loadStations(rootId);
  } finally {
    publishing.value = false;
  }
}

async function buildSelected() {
  const rootId = props.root?.id;
  if (
    !rootId ||
    !props.modelValue ||
    building.value ||
    publishing.value ||
    loading.value ||
    deletingId.value != null ||
    !selected.value.length
  )
    return;
  building.value = true;
  try {
    const targets = selected.value.filter(
      (station) =>
        !station.build_status ||
        ["completed", "failed", "cancelled"].includes(station.build_status),
    );
    if (!targets.length) {
      showToastFail("所选分站正在构建中");
      return;
    }
    let amount = 0;
    for (const station of targets) {
      const { data: response } = await getSiteBuildQuote(station.project_id);
      if (response.code !== 0) throw response;
      amount += Number(response.result?.amount || 0);
    }
    const { data: account } = await getTenantUserAccountInfo();
    if (account.code !== 0) throw account;
    if (Number(account.result?.balance || 0) < amount) {
      showToastFail(`可用算力不足，预计需要 ${amount} 算力`);
      return;
    }
    if (props.root?.id !== rootId || !props.modelValue) return;
    try {
      await ElMessageBox.confirm(
        `确认提交 ${targets.length} 个城市分站构建？预计消耗 ${amount} 算力。构建完成后需分别发布。`,
        "批量构建",
        { type: "warning" },
      );
    } catch {
      return;
    }
    if (props.root?.id !== rootId || !props.modelValue) return;
    let succeeded = 0;
    for (const station of targets) {
      try {
        const { data: response } = await createSiteBuild(
          station.project_id,
          {},
          uuidv4(),
        );
        if (response.code !== 0) throw response;
        succeeded++;
      } catch (error: any) {
        showToastFail(
          `${station.city_name}构建提交失败：${error?.err_msg || "请重试"}`,
        );
      }
    }
    if (succeeded) {
      showToastSuccess(
        `已提交 ${succeeded}/${targets.length} 个城市分站构建任务`,
      );
      emit("changed", rootId);
    }
    await loadStations(rootId);
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取构建报价失败");
  } finally {
    building.value = false;
  }
}
</script>

<style scoped lang="scss">
.city-stations {
  min-height: 180px;
}
.refinement-entry {
  display: inline-flex;
  margin: 0 12px;
}
.refinement-action {
  color: #ff2442;

  &:hover:not(:disabled),
  &:focus-visible:not(:disabled) {
    color: #e51f3b;
  }

  &.is-disabled {
    color: var(--el-text-color-disabled);
  }
}
.section-head,
.build-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.create-city-field {
  padding: 18px 20px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-fill-color-light);
  .create-city-label {
    margin-bottom: 10px;
    color: var(--el-text-color-primary);
    font-size: 14px;
    font-weight: 600;
    span {
      margin-left: 8px;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      font-weight: 400;
    }
  }
  .create-city-select {
    display: flex;
    width: min(100%, 420px);
    height: 42px;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 14px;
    border: 1px solid var(--el-border-color);
    border-radius: var(--el-border-radius-base);
    background: var(--el-bg-color);
    color: var(--el-text-color-primary);
    font: inherit;
    text-align: left;
    cursor: pointer;
    transition:
      border-color 0.2s,
      color 0.2s;
    &:hover,
    &:focus-visible {
      border-color: var(--el-color-primary);
    }
    &:focus-visible {
      outline: 2px solid var(--el-color-primary-light-7);
      outline-offset: 2px;
    }
    span:first-child {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .city-select-arrow {
      width: 7px;
      height: 7px;
      flex: none;
      margin-right: 2px;
      border-right: 1px solid var(--el-text-color-placeholder);
      border-bottom: 1px solid var(--el-text-color-placeholder);
      transform: translateY(-2px) rotate(45deg);
    }
  }
  p {
    margin: 12px 0 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.build-actions {
  margin: 16px 0 0;
}
@media (max-width: 720px) {
  .section-head,
  .build-actions {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
