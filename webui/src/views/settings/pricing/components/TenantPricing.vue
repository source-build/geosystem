<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="sp m-15">
      <div class="sp-head">
        <h5 class="sp-title">租户定价配置</h5>
        <el-button type="primary" @click="submitForm">保存配置</el-button>
      </div>
      <p class="sp-sub">为本租户自定义各功能的消耗算力，保存后即时生效</p>

      <div class="sp-rate">
        <span class="sp-rate-label">标准算力换算</span>
        <span class="sp-rate-val">1 元 = 100 算力</span>
        <span class="sp-rate-eg"
          >50 算力 ≈ 0.5 元 · 100 算力 ≈ 1 元 · 1000 算力 ≈ 10 元</span
        >
      </div>

      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-position="top"
      >
        <div class="sp-grid">
          <div class="sp-item sp-item--blue">
            <div class="sp-item-top">
              <div class="sp-item-icon"
                ><el-icon><Aim /></el-icon
              ></div>
              <div class="sp-item-info">
                <div class="sp-item-name">AI 品牌诊断</div>
                <div class="sp-item-hint">发起一次品牌诊断的基础消耗</div>
              </div>
              <span class="sp-item-unit">算力/次</span>
            </div>
            <div
              class="sp-item-floor"
              v-if="systemPrice.ai_diagnose_task_price !== undefined"
            >
              底价 {{ systemPrice.ai_diagnose_task_price }} 算力
            </div>
            <el-form-item prop="ai_diagnose_task_price">
              <el-input-number
                v-model="formData.ai_diagnose_task_price"
                :min="systemPrice.ai_diagnose_task_price ?? 0"
                :max="999900"
                :precision="0"
                :step="1"
                step-strictly
                controls-position="right"
                placeholder="0"
                style="width: 100%"
              />
            </el-form-item>
            <div class="sp-quick">
              <span
                v-for="y in [1, 5, 10, 50, 100]"
                :key="y"
                class="sp-quick-chip"
                @click="formData.ai_diagnose_task_price = y * 100"
                >{{ y }}元</span
              >
              <el-input-number
                :model-value="(formData.ai_diagnose_task_price || 0) / 100"
                @update:model-value="
                  (v: number) =>
                    (formData.ai_diagnose_task_price = Math.round(v * 100))
                "
                :min="0"
                :precision="1"
                :step="0.5"
                size="small"
                controls-position="right"
                style="width: 90px"
              />
              <span class="sp-quick-label">元</span>
            </div>
          </div>

          <div class="sp-item sp-item--blue">
            <div class="sp-item-top">
              <div class="sp-item-icon"
                ><el-icon><Aim /></el-icon
              ></div>
              <div class="sp-item-info">
                <div class="sp-item-name">SEO 检测</div>
                <div class="sp-item-hint">每个搜索引擎单独计费</div>
              </div>
              <span class="sp-item-unit">算力/次</span>
            </div>
            <div
              class="sp-item-floor"
              v-if="systemPrice.seo_diagnose_task_price !== undefined"
            >
              底价 {{ systemPrice.seo_diagnose_task_price }} 算力
            </div>
            <el-form-item prop="seo_diagnose_task_price">
              <el-input-number
                v-model="formData.seo_diagnose_task_price"
                :min="systemPrice.seo_diagnose_task_price ?? 0"
                :max="999900"
                :precision="0"
                :step="1"
                step-strictly
                controls-position="right"
                placeholder="0"
                style="width: 100%"
              />
            </el-form-item>
            <div class="sp-quick">
              <span
                v-for="y in [1, 5, 10, 50, 100]"
                :key="y"
                class="sp-quick-chip"
                @click="formData.seo_diagnose_task_price = y * 100"
                >{{ y }}元</span
              >
              <el-input-number
                :model-value="(formData.seo_diagnose_task_price || 0) / 100"
                @update:model-value="
                  (v: number) =>
                    (formData.seo_diagnose_task_price = Math.round(v * 100))
                "
                :min="0"
                :precision="1"
                :step="0.5"
                size="small"
                controls-position="right"
                style="width: 90px"
              />
              <span class="sp-quick-label">元</span>
            </div>
          </div>

          <div class="sp-item sp-item--blue">
            <div class="sp-item-top">
              <div class="sp-item-icon"
                ><el-icon><Aim /></el-icon
              ></div>
              <div class="sp-item-info">
                <div class="sp-item-name">专项诊断</div>
                <div class="sp-item-hint">每个关键词、每个平台单独计费</div>
              </div>
              <span class="sp-item-unit">算力/次</span>
            </div>
            <div
              class="sp-item-floor"
              v-if="systemPrice.special_diagnose_task_price !== undefined"
            >
              底价 {{ systemPrice.special_diagnose_task_price }} 算力
            </div>
            <el-form-item prop="special_diagnose_task_price">
              <el-input-number
                v-model="formData.special_diagnose_task_price"
                :min="systemPrice.special_diagnose_task_price ?? 0"
                :max="999900"
                :precision="0"
                :step="1"
                step-strictly
                controls-position="right"
                placeholder="0"
                style="width: 100%"
              />
            </el-form-item>
            <div class="sp-quick">
              <span
                v-for="y in [1, 5, 10, 50, 100]"
                :key="y"
                class="sp-quick-chip"
                @click="formData.special_diagnose_task_price = y * 100"
                >{{ y }}元</span
              >
              <el-input-number
                :model-value="(formData.special_diagnose_task_price || 0) / 100"
                @update:model-value="
                  (v: number) =>
                    (formData.special_diagnose_task_price = Math.round(v * 100))
                "
                :min="0"
                :precision="1"
                :step="0.5"
                size="small"
                controls-position="right"
                style="width: 90px"
              />
              <span class="sp-quick-label">元</span>
            </div>
          </div>

          <div class="sp-item sp-item--green">
            <div class="sp-item-top">
              <div class="sp-item-icon"
                ><el-icon><Document /></el-icon
              ></div>
              <div class="sp-item-info">
                <div class="sp-item-name">优化建议报告</div>
                <div class="sp-item-hint">生成优化建议的附加消耗</div>
              </div>
              <span class="sp-item-unit">算力/次</span>
            </div>
            <div
              class="sp-item-floor"
              v-if="systemPrice.ai_diagnose_task_optimize_price !== undefined"
            >
              底价 {{ systemPrice.ai_diagnose_task_optimize_price }} 算力
            </div>
            <el-form-item prop="ai_diagnose_task_optimize_price">
              <el-input-number
                v-model="formData.ai_diagnose_task_optimize_price"
                :min="systemPrice.ai_diagnose_task_optimize_price ?? 0"
                :max="999900"
                :precision="0"
                :step="1"
                step-strictly
                controls-position="right"
                placeholder="0"
                style="width: 100%"
              />
            </el-form-item>
            <div class="sp-quick">
              <span
                v-for="y in [1, 5, 10, 50, 100]"
                :key="y"
                class="sp-quick-chip"
                @click="formData.ai_diagnose_task_optimize_price = y * 100"
                >{{ y }}元</span
              >
              <el-input-number
                :model-value="
                  (formData.ai_diagnose_task_optimize_price || 0) / 100
                "
                @update:model-value="
                  (v: number) =>
                    (formData.ai_diagnose_task_optimize_price = Math.round(
                      v * 100,
                    ))
                "
                :min="0"
                :precision="1"
                :step="0.5"
                size="small"
                controls-position="right"
                style="width: 90px"
              />
              <span class="sp-quick-label">元</span>
            </div>
          </div>

          <div class="sp-item sp-item--orange">
            <div class="sp-item-top">
              <div class="sp-item-icon"
                ><el-icon><MagicStick /></el-icon
              ></div>
              <div class="sp-item-info">
                <div class="sp-item-name">关键词蒸馏拓词</div>
                <div class="sp-item-hint">生成 50 条选题的消耗</div>
              </div>
              <span class="sp-item-unit">算力/次</span>
            </div>
            <div
              class="sp-item-floor"
              v-if="systemPrice.ai_distillation_extension_price !== undefined"
            >
              底价 {{ systemPrice.ai_distillation_extension_price }} 算力
            </div>
            <el-form-item prop="ai_distillation_extension_price">
              <el-input-number
                v-model="formData.ai_distillation_extension_price"
                :min="systemPrice.ai_distillation_extension_price ?? 0"
                :max="999900"
                :precision="0"
                :step="1"
                step-strictly
                controls-position="right"
                placeholder="0"
                style="width: 100%"
              />
            </el-form-item>
            <div class="sp-quick">
              <span
                v-for="y in [1, 5, 10, 50, 100]"
                :key="y"
                class="sp-quick-chip"
                @click="formData.ai_distillation_extension_price = y * 100"
                >{{ y }}元</span
              >
              <el-input-number
                :model-value="
                  (formData.ai_distillation_extension_price || 0) / 100
                "
                @update:model-value="
                  (v: number) =>
                    (formData.ai_distillation_extension_price = Math.round(
                      v * 100,
                    ))
                "
                :min="0"
                :precision="1"
                :step="0.5"
                size="small"
                controls-position="right"
                style="width: 90px"
              />
              <span class="sp-quick-label">元</span>
            </div>
          </div>
        </div>

        <div class="sp-section">
          <div class="sp-section-head">
            <span class="sp-section-title">文章生成收费</span>
            <span class="sp-section-desc"
              >任务默认含 1
              篇文章；选择多篇时，超出首篇按「每篇加价」叠加（如：文章单价
              1000、每篇加价 200，选 2 篇 = 1000 + 200）</span
            >
          </div>
          <div class="sp-grid">
            <div class="sp-item sp-item--purple">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><EditPen /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">文章单价</div>
                  <div class="sp-item-hint">任务 + 1 篇文章的基础消耗</div>
                </div>
                <span class="sp-item-unit">算力/次</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.ai_creation_base_price !== undefined"
              >
                底价 {{ systemPrice.ai_creation_base_price }} 算力
              </div>
              <el-form-item prop="ai_creation_base_price">
                <el-input-number
                  v-model="formData.ai_creation_base_price"
                  :min="systemPrice.ai_creation_base_price ?? 0"
                  :max="999900"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="0"
                  style="width: 100%"
                />
              </el-form-item>
              <div class="sp-quick">
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  :key="y"
                  class="sp-quick-chip"
                  @click="formData.ai_creation_base_price = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="(formData.ai_creation_base_price || 0) / 100"
                  @update:model-value="
                    (v: number) =>
                      (formData.ai_creation_base_price = Math.round(v * 100))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="sp-quick-label">元</span>
              </div>
            </div>

            <div class="sp-item sp-item--purple">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><DocumentCopy /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">每篇加价</div>
                  <div class="sp-item-hint">第 2 篇起，每多 1 篇追加的消耗</div>
                </div>
                <span class="sp-item-unit">算力/篇</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.ai_creation_per_article_price !== undefined"
              >
                底价 {{ systemPrice.ai_creation_per_article_price }} 算力
              </div>
              <el-form-item prop="ai_creation_per_article_price">
                <el-input-number
                  v-model="formData.ai_creation_per_article_price"
                  :min="systemPrice.ai_creation_per_article_price ?? 0"
                  :max="999900"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="0"
                  style="width: 100%"
                />
              </el-form-item>
              <div class="sp-quick">
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  :key="y"
                  class="sp-quick-chip"
                  @click="formData.ai_creation_per_article_price = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="
                    (formData.ai_creation_per_article_price || 0) / 100
                  "
                  @update:model-value="
                    (v: number) =>
                      (formData.ai_creation_per_article_price = Math.round(
                        v * 100,
                      ))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="sp-quick-label">元</span>
              </div>
            </div>
          </div>
        </div>

        <div class="sp-section">
          <div class="sp-section-head">
            <span class="sp-section-title">AI 建站构建收费</span>
            <span class="sp-section-desc"
              >每次构建一口价，含默认页数；超出后按「超页单价」叠加（如：基础价
              1000、含 5 页、超页单价 200，构建 7 页 = 1000 + 200×2）</span
            >
          </div>
          <div class="sp-grid">
            <div class="sp-item sp-item--blue">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><Monitor /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">构建基础价</div>
                  <div class="sp-item-hint"
                    >一次构建的基础消耗（含默认页数）</div
                  >
                </div>
                <span class="sp-item-unit">算力/次</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.site_build_base_price !== undefined"
              >
                底价 {{ systemPrice.site_build_base_price }} 算力
              </div>
              <el-form-item prop="site_build_base_price">
                <el-input-number
                  v-model="formData.site_build_base_price"
                  :min="systemPrice.site_build_base_price ?? 0"
                  :max="999900"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="0"
                  style="width: 100%"
                />
              </el-form-item>
              <div class="sp-quick">
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  :key="y"
                  class="sp-quick-chip"
                  @click="formData.site_build_base_price = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="(formData.site_build_base_price || 0) / 100"
                  @update:model-value="
                    (v: number) =>
                      (formData.site_build_base_price = Math.round(v * 100))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="sp-quick-label">元</span>
              </div>
            </div>

            <div class="sp-item sp-item--blue">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><DocumentCopy /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">超页单价</div>
                  <div class="sp-item-hint"
                    >超出包含页数后，每多 1 页追加的消耗</div
                  >
                </div>
                <span class="sp-item-unit">算力/页</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.site_build_extra_page_price !== undefined"
              >
                底价 {{ systemPrice.site_build_extra_page_price }} 算力
              </div>
              <el-form-item prop="site_build_extra_page_price">
                <el-input-number
                  v-model="formData.site_build_extra_page_price"
                  :min="systemPrice.site_build_extra_page_price ?? 0"
                  :max="999900"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="0"
                  style="width: 100%"
                />
              </el-form-item>
              <div class="sp-quick">
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  :key="y"
                  class="sp-quick-chip"
                  @click="formData.site_build_extra_page_price = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="
                    (formData.site_build_extra_page_price || 0) / 100
                  "
                  @update:model-value="
                    (v: number) =>
                      (formData.site_build_extra_page_price = Math.round(
                        v * 100,
                      ))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="sp-quick-label">元</span>
              </div>
            </div>

            <div class="sp-item sp-item--blue">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><Files /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">包含页数</div>
                  <div class="sp-item-hint"
                    >基础价包含的页面数量，不能低于系统底价</div
                  >
                </div>
                <span class="sp-item-unit">页</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.site_build_free_pages !== undefined"
              >
                系统默认 {{ systemPrice.site_build_free_pages }} 页
              </div>
              <el-form-item prop="site_build_free_pages">
                <el-input-number
                  v-model="formData.site_build_free_pages"
                  :min="systemPrice.site_build_free_pages ?? 1"
                  :max="99"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="5"
                  style="width: 100%"
                />
              </el-form-item>
            </div>
          </div>
        </div>

        <div class="sp-section">
          <div class="sp-section-head">
            <span class="sp-section-title">AI 站点优化算力费率</span>
            <span class="sp-section-desc"
              >每 100 万 Token 的算力价格，Agent 优化上线后按实际用量计费</span
            >
          </div>
          <div class="sp-grid">
            <div class="sp-item sp-item--blue">
              <div class="sp-item-top">
                <div class="sp-item-icon"
                  ><el-icon><EditPen /></el-icon
                ></div>
                <div class="sp-item-info">
                  <div class="sp-item-name">百万 Token 费率</div>
                  <div class="sp-item-hint"
                    >输入与输出 Token 合计，每 100 万 Token 的价格</div
                  >
                </div>
                <span class="sp-item-unit">算力/百万 Token</span>
              </div>
              <div
                class="sp-item-floor"
                v-if="systemPrice.site_refinement_page_price !== undefined"
              >
                底价 {{ systemPrice.site_refinement_page_price }} 算力/百万
                Token
              </div>
              <el-form-item prop="site_refinement_page_price">
                <el-input-number
                  v-model="formData.site_refinement_page_price"
                  :min="systemPrice.site_refinement_page_price ?? 0"
                  :max="999900"
                  :precision="0"
                  :step="1"
                  step-strictly
                  controls-position="right"
                  placeholder="0"
                  style="width: 100%"
                />
              </el-form-item>
              <div class="sp-quick">
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  :key="y"
                  class="sp-quick-chip"
                  @click="formData.site_refinement_page_price = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="
                    (formData.site_refinement_page_price || 0) / 100
                  "
                  @update:model-value="
                    (v: number) =>
                      (formData.site_refinement_page_price = Math.round(
                        v * 100,
                      ))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="sp-quick-label">元</span>
              </div>
            </div>
          </div>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts" name="tenantPricing">
import {
  getTenantPricing,
  updateTenantPricing,
  getSystemFloorPrice,
} from "@/api/settings/pricing";

const loading = ref(false);
const formRef = ref<any>(null);
const formData = ref<any>({});
const systemPrice = ref<any>({});

const validateFloor = (
  _rule: any,
  value: number,
  callback: any,
  field: string,
) => {
  const floor = systemPrice.value[field] ?? 0;
  if (value < floor) {
    callback(new Error(`不能低于系统底价 ${floor} 算力`));
  } else {
    callback();
  }
};

const rules = reactive({
  ai_diagnose_task_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "ai_diagnose_task_price"),
      trigger: "blur",
    },
  ],
  seo_diagnose_task_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "seo_diagnose_task_price"),
      trigger: "blur",
    },
  ],
  special_diagnose_task_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "special_diagnose_task_price"),
      trigger: "blur",
    },
  ],
  ai_diagnose_task_optimize_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "ai_diagnose_task_optimize_price"),
      trigger: "blur",
    },
  ],
  ai_creation_base_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "ai_creation_base_price"),
      trigger: "blur",
    },
  ],
  ai_creation_per_article_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "ai_creation_per_article_price"),
      trigger: "blur",
    },
  ],
  site_build_base_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "site_build_base_price"),
      trigger: "blur",
    },
  ],
  site_build_extra_page_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "site_build_extra_page_price"),
      trigger: "blur",
    },
  ],
  site_refinement_page_price: [
    { required: true, message: "请输入算力数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "site_refinement_page_price"),
      trigger: "blur",
    },
  ],
  site_build_free_pages: [
    { required: true, message: "请输入页数", trigger: "blur" },
    {
      validator: (_r: any, v: number, cb: any) =>
        validateFloor(_r, v, cb, "site_build_free_pages"),
      trigger: "blur",
    },
  ],
});

const submitForm = async () => {
  if (!formRef.value) return;
  await formRef.value.validate();
  showLoading();
  try {
    await updateTenantPricing({ ...formData.value });
    showToastOk("保存成功");
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getTenantPricing();
    if (!response.result || Object.keys(response.result).length === 0) {
      formData.value = {
        special_diagnose_task_price: 0,
        seo_diagnose_task_price: 0,
        ai_diagnose_task_price: 0,
        ai_diagnose_task_optimize_price: 0,
        ai_creation_base_price: 0,
        ai_creation_per_article_price: 0,
        site_build_base_price: 0,
        site_build_extra_page_price: 0,
        site_build_free_pages: 5,
        site_refinement_page_price: 0,
      };
      return;
    }
    formData.value = {
      special_diagnose_task_price: 0,
      seo_diagnose_task_price: 0,
      site_refinement_page_price: 0,
      ...response.result,
    };
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

getConfigRequest();
getSystemFloorPrice().then(({ data: res }) => {
  if (res.result) systemPrice.value = res.result;
});
</script>

<style lang="scss" scoped>
.sp {
  border-radius: 12px;
  padding: 20px;
  background-color: var(--el-bg-color);
}

.sp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;

  .sp-title {
    font-size: 18px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin: 0;
  }
}

.sp-sub {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  margin: 4px 0 16px;
}

.sp-rate {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 14px;
  margin-bottom: 16px;
  border-radius: 8px;
  background-color: var(--el-color-primary-light-9);

  .sp-rate-label {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .sp-rate-val {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-color-primary);
  }

  .sp-rate-eg {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
    margin-left: auto;
  }
}

.sp-section {
  margin-top: 16px;

  .sp-section-head {
    display: flex;
    align-items: baseline;
    gap: 10px;
    flex-wrap: wrap;
    margin-bottom: 10px;
    padding-bottom: 8px;
    border-bottom: 1px dashed var(--el-border-color-lighter);
  }

  .sp-section-title {
    font-size: 14px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .sp-section-desc {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.sp-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, 400px);
  justify-content: start;
  gap: 12px;
}

.sp-item {
  padding: 10px 12px;
  border-radius: 6px;
  background-color: var(--el-fill-color-blank);

  .sp-item-top {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 5px;
  }

  .sp-item-info {
    flex: 1;
    min-width: 0;
  }

  .sp-item-icon {
    width: 24px;
    height: 24px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    flex-shrink: 0;
  }

  .sp-item-name {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .sp-item-hint {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
    line-height: 1.3;
  }

  .sp-item-floor {
    display: inline-block;
    padding: 4px 6px;
    border-radius: 4px;
    margin-bottom: 8px;
    line-height: 1;
    font-size: 10px;
    color: var(--el-color-warning);
    background-color: var(--el-color-warning-light-9);
  }

  .sp-item-unit {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    flex-shrink: 0;
  }

  .sp-quick {
    display: flex;
    align-items: center;
    gap: 4px;
    margin-top: 6px;
    flex-wrap: wrap;

    .sp-quick-chip {
      padding: 1px 6px;
      border-radius: 4px;
      font-size: 11px;
      color: var(--el-text-color-secondary);
      background-color: var(--el-fill-color);
      cursor: pointer;
      transition: all 0.15s;

      &:hover {
        color: var(--el-color-primary);
        background-color: var(--el-color-primary-light-9);
      }
    }

    .sp-quick-label {
      font-size: 11px;
      color: var(--el-text-color-placeholder);
    }
  }

  :deep(.el-form-item) {
    margin-bottom: 0;
  }

  :deep(.el-input-number) {
    max-width: 240px;
  }

  &--blue .sp-item-icon {
    background-color: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }

  &--green .sp-item-icon {
    background-color: var(--el-color-success-light-9);
    color: var(--el-color-success);
  }

  &--orange .sp-item-icon {
    background-color: var(--el-color-warning-light-9);
    color: var(--el-color-warning);
  }

  &--purple .sp-item-icon {
    background-color: rgba(139, 92, 246, 0.1);
    color: #7c3aed;
  }
}
</style>
