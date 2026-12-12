<template>
  <section class="short-video-order-detail">
    <article class="sv-video-card">
      <header class="sv-video-head">
        <div class="sv-head-main">
          <component :is="caseUrl ? 'a' : 'div'" v-bind="caseUrl ? { href: caseUrl, target: '_blank', rel: 'noopener noreferrer', title: `查看 ${displayName} 案例` } : {}" class="sv-media">
            <span class="sv-media-logo" :class="{ 'is-platform': !mediaLogo && platformIcon }">
              <img v-if="mediaLogo" :src="mediaLogo" :alt="displayName" />
              <img v-else-if="platformIcon" :src="platformIcon" :alt="platformLabel" />
              <em v-else>{{ mediaInitial }}</em>
            </span>
            <strong class="sv-media-name">
              {{ displayName }}
              <el-icon v-if="caseUrl"><TopRight /></el-icon>
            </strong>
          </component>
          <span v-if="mediaSubLine" class="sv-media-sub">
            <img v-if="platformIcon" :src="platformIcon" :alt="platformLabel" class="sv-platform-icon" />
            {{ mediaSubLine }}
          </span>
          <span class="sv-head-divider"></span>
          <h3 :title="detail.article_title">{{ detail.article_title || "未命名视频" }}</h3>
          <span v-if="formatLabel" class="sv-format">{{ formatLabel }}</span>
          <span class="sv-mode" :class="`is-mode-${Number(detail.submission_mode) || 1}`">{{ submissionModeLabel(detail.submission_mode) }}</span>
        </div>
        <time v-if="publishTime">出稿时间 {{ formatDateTime(publishTime) }}</time>
      </header>

      <div class="sv-scroll" :class="{ 'has-video': Boolean(videoUrl) }">
        <section v-if="videoUrl" class="sv-material-section sv-video-section">
          <div class="sv-section-head">
            <div><el-icon><VideoCamera /></el-icon><strong>投稿视频</strong></div>
            <a :href="videoUrl" target="_blank" rel="noopener noreferrer">下载视频<el-icon><TopRight /></el-icon></a>
          </div>
          <div class="sv-video-body">
            <div class="sv-video-player">
              <video
                :src="videoUrl"
                :poster="videoPoster"
                controls
                controlslist="nodownload"
                disablepictureinpicture
                preload="metadata"
              />
            </div>
            <div class="sv-video-info">
              <div v-if="videoName" class="sv-video-info-head">
                <span class="sv-material-name" :title="videoName">{{ videoName }}</span>
              </div>
              <div v-if="isOriginal" class="sv-video-copy" :class="{ 'is-direct': !videoName }">
                <span>视频文案</span>
                <div v-if="detail.article_content" class="sv-video-copy-preview">
                  <MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true"
                    :model-value="detail.article_content"
                    language="zh-CN"
                    preview-theme="default"
                    code-theme="github"
                  />
                </div>
                <span v-else class="sv-video-copy-empty">暂无文案快照</span>
              </div>
              <div v-else class="sv-reprint-row">
                <span>转载原文</span>
                <a v-if="reprintUrl" :href="reprintUrl" target="_blank" rel="noopener noreferrer">
                  <span>{{ reprintUrl }}</span><el-icon><TopRight /></el-icon>
                </a>
                <em v-else>-</em>
              </div>
              <div v-if="detail.remark" class="sv-video-remark" :title="detail.remark">投稿备注：{{ detail.remark }}</div>
            </div>
          </div>
        </section>

        <section v-else-if="detail.article_content && isOriginal" class="sv-material-section sv-content-section">
          <div class="sv-section-head">
            <div><el-icon><Document /></el-icon><strong>投稿文案</strong></div>
            <span>投稿时的内容快照</span>
          </div>
          <div class="sv-manuscript-preview">
            <MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true"
              :model-value="detail.article_content"
              language="zh-CN"
              preview-theme="default"
              code-theme="github"
            />
          </div>
        </section>

        <section v-else-if="reprintUrl" class="sv-legacy-link">
          <div class="sv-section-head"><div><el-icon><Link /></el-icon><strong>转载原文</strong></div></div>
          <a :href="reprintUrl" target="_blank" rel="noopener noreferrer">
            <span>{{ reprintUrl }}</span><el-icon><TopRight /></el-icon>
          </a>
        </section>

        <el-empty
          v-if="!videoUrl && !detail.article_content && !reprintUrl"
          class="sv-content-empty"
          description="暂无投稿内容快照"
          :image-size="58"
        />
      </div>
    </article>

    <footer v-if="profileItems.length || (detail.remark && !videoUrl)" class="sv-detail-footer" :class="{ 'only-profile': videoUrl }">
      <section v-if="profileItems.length" class="sv-profile-section">
        <dl>
          <div v-for="item in profileItems" :key="item.label">
            <dt>{{ item.label }}</dt>
            <dd :title="item.value">{{ item.value }}</dd>
          </div>
        </dl>
      </section>

      <section v-if="detail.remark && !videoUrl" class="sv-remark-section">
        <el-icon><ChatLineSquare /></el-icon>
        <span>投稿备注</span>
        <p :title="detail.remark">{{ detail.remark }}</p>
      </section>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ChatLineSquare, Document, Link, TopRight, VideoCamera } from "@element-plus/icons-vue";
import { MdPreview } from "md-editor-v3";
import { sanitizeMarkdown } from "@/utils/sanitizeMarkdown";
import { queryCemaMarketingCategoryList } from "@/api/biz/providerMediaResources";
import {
  formatCompactCount,
  formatDateTime,
  getDetailValue,
  isDisplayableUrl,
  parseDetailObject,
  submissionModeLabel,
  type SubmissionOrderDetail,
} from "./detailShared";

const props = defineProps<{ detail: SubmissionOrderDetail }>();

const channelNames = ref<Record<string, string>>({});

onMounted(async () => {
  try {
    const { data: response } = await queryCemaMarketingCategoryList({ level: 294 });
    let result = response?.result;
    if (typeof result === "string") {
      try { result = JSON.parse(result); } catch { result = {}; }
    }
    const rows = Array.isArray(result) ? result : Array.isArray(result?.data) ? result.data : Array.isArray(result?.rows) ? result.rows : [];
    channelNames.value = rows.reduce((names: Record<string, string>, row: any) => {
      const id = row?.id ?? row?.ID ?? row?.Id;
      const name = row?.name ?? row?.Name ?? row?.title ?? row?.Title;
      if (id !== undefined && id !== null && name) names[String(id)] = String(name);
      return names;
    }, {});
  } catch {

  }
});

const snapshot = computed(() => parseDetailObject(props.detail.provider_media_snapshot));
const detailRecord = computed(() => props.detail as Record<string, any>);

const getValue = (keys: string[]) => {
  const detailValue = getDetailValue(detailRecord.value, keys);
  return detailValue !== undefined ? detailValue : getDetailValue(snapshot.value, keys);
};

const textValue = (keys: string[]) => {
  const value = getValue(keys);
  return value === undefined || value === null ? "" : String(value).trim();
};

const isOriginal = computed(() => Number(props.detail.submission_mode) !== 2);
const account = computed(() => textValue(["account_name", "account", "short_video_name", "shortVideoName", "name", "media_name", "nickname"]));
const mediaName = computed(() => String(props.detail.provider_media_name || "").trim());
const displayName = computed(() => account.value || mediaName.value || "短视频账号");
const formatLabel = computed(() => textValue(["provider_media_subtype", "publish_type", "media_types", "submission_media_types", "format"]));
const fansCount = computed(() => formatCompactCount(getValue(["followers_count", "followersCount", "fans", "followers"])));
const publishTime = computed(() => props.detail.published_at || props.detail.provider_published_at);
const reprintUrl = computed(() => isDisplayableUrl(props.detail.reprint_url) ? String(props.detail.reprint_url) : "");

const publicAssetBaseUrl = import.meta.env.BASE_URL;
const PLATFORM_ICONS: Array<{ names: string[]; icon: string }> = [
  { names: ["抖音"], icon: "images/douyin.svg" },
  { names: ["视频号", "微信视频号"], icon: "images/shipinghao.svg" },
  { names: ["快手"], icon: "images/kuaishou.svg" },
  { names: ["好看视频"], icon: "images/haokanship.svg" },
  { names: ["搜狐视频"], icon: "images/souhuship.svg" },
  { names: ["腾讯视频"], icon: "images/tenxunship.svg" },
  { names: ["西瓜视频"], icon: "images/xiguaship.svg" },
  { names: ["爱奇艺"], icon: "images/aqiyi.webp" },
  { names: ["优酷"], icon: "images/youku.svg" },
];

const platformLabel = computed(() => {
  const direct = textValue(["provider_media_channel"]);
  if (!direct) return textValue(["channel_name", "channelName", "platform_name", "platformName", "platform"]);
  if (/^\d+$/.test(direct)) return channelNames.value[direct] || textValue(["channel_name", "channelName", "platform_name", "platformName", "platform"]);
  return direct;
});
const platformIcon = computed(() => {
  const hit = PLATFORM_ICONS.find((item) => item.names.includes(platformLabel.value));
  return hit ? `${publicAssetBaseUrl}${hit.icon}` : "";
});

const mediaLogo = computed(() => {
  const value = getDetailValue(snapshot.value, ["logo_url", "logoUrl", "avatar_url", "avatarUrl"]);
  return isDisplayableUrl(value) ? String(value) : "";
});
const mediaInitial = computed(() => displayName.value.charAt(0) || "视");
const caseUrl = computed(() => {
  const value = getDetailValue(snapshot.value, ["case_url", "caseUrl", "link", "home_url", "media_url"]);
  return isDisplayableUrl(value) ? String(value) : "";
});
const mediaSubLine = computed(() => {
  return [platformLabel.value || "短视频", fansCount.value ? `粉丝 ${fansCount.value}` : ""].filter(Boolean).join(" · ");
});

const videoPayload = computed(() => {
  const materialPayload = parseDetailObject(getValue(["submission_materials", "materials", "material_snapshot"]));
  const directVideo = getValue(["video", "video_url", "videoUrl", "submission_video"]);
  return parseDetailObject(directVideo) || directVideo || materialPayload?.video || materialPayload;
});
const videoUrl = computed(() => {
  const direct = typeof videoPayload.value === "object"
    ? getDetailValue(videoPayload.value, ["url", "video_url", "src", "file_url", "presigned_url"])
    : videoPayload.value;
  const value = direct || getValue(["video_url", "videoUrl"]) || props.detail.publish_url || props.detail.reprint_url;
  return isDisplayableUrl(value) ? String(value) : "";
});
const videoPoster = computed(() => {
  const value = typeof videoPayload.value === "object"
    ? getDetailValue(videoPayload.value, ["cover_url", "coverUrl", "poster"])
    : undefined;
  return isDisplayableUrl(value) ? String(value) : "";
});
const videoName = computed(() => {
  if (typeof videoPayload.value !== "object") return "";
  const value = getDetailValue(videoPayload.value, ["name", "file_name", "fileName", "title"]);
  return value === undefined ? "" : String(value).trim();
});

const profileItems = computed(() => {

  const items = [
    { label: "投放形式", value: formatLabel.value },
    { label: "粉丝数", value: fansCount.value },
    { label: "地区", value: textValue(["city", "province", "area"]) },
    { label: "行业", value: textValue(["industry", "industry_type", "Industry"]) },
  ];
  return items.filter((item) => Boolean(item.value));
});
</script>

<style lang="scss" scoped>
.short-video-order-detail {
  --sv-accent: #fe2c55;
  --sv-accent-hover: #e9234a;
  --sv-soft: #fff0f3;
  --sv-border: #ffc6d1;

  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  padding-top: 14px;

  .sv-video-card {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--sv-border);
    border-radius: 10px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 3px rgb(254 44 85 / 6%);
  }

  .sv-video-head {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 12px;
    padding: 9px 14px;
    background: linear-gradient(135deg, #fff5f7 0%, #fff 70%);
    border-bottom: 1px solid var(--sv-border);

    time {
      flex-shrink: 0;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
      white-space: nowrap;
    }
  }

  /* 单行头部：媒体账号 + 平台/粉丝 + 标题 + 标签，全部横向排列 */
  .sv-head-main {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .sv-media {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 6px;
    color: inherit;
    text-decoration: none;

    &[href] {
      cursor: pointer;

      &:hover .sv-media-name {
        color: var(--sv-accent);
        text-decoration: underline;
        text-underline-offset: 3px;
      }
    }

    .sv-media-logo {
      display: flex;
      flex: 0 0 28px;
      align-items: center;
      justify-content: center;
      width: 28px;
      height: 28px;
      overflow: hidden;
      border-radius: 50%;
      background: linear-gradient(135deg, #ff879d, var(--sv-accent));
      color: #fff;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      /* 平台图标为彩色品牌 svg，白底更清晰 */
      &.is-platform {
        background: #fff;

        img {
          padding: 3px;
          object-fit: contain;
        }
      }

      em {
        color: #fff;
        font-size: 12px;
        font-style: normal;
        font-weight: 600;
      }
    }

    .sv-media-name {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      overflow: hidden;
      max-width: 160px;
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 600;
      line-height: 18px;
      text-overflow: ellipsis;
      white-space: nowrap;
      transition: color 0.2s;

      .el-icon {
        flex-shrink: 0;
        color: var(--sv-accent);
        font-size: 11px;
      }
    }
  }

  .sv-media-sub {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    gap: 4px;
    overflow: hidden;
    max-width: 200px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 15px;
    text-overflow: ellipsis;
    white-space: nowrap;

    .sv-platform-icon {
      flex-shrink: 0;
      width: 13px;
      height: 13px;
      object-fit: contain;
    }
  }

  .sv-head-divider {
    flex-shrink: 0;
    width: 1px;
    height: 14px;
    background: var(--el-border-color-lighter);
  }

  .sv-format,
  .sv-mode {
    flex-shrink: 0;
    max-width: 100%;
    padding: 0 7px;
    border-radius: 4px;
    font-size: 11px;
    line-height: 18px;
  }

  .sv-format {
    background: var(--sv-soft);
    color: var(--sv-accent);
    font-weight: 600;
  }

  .sv-mode {
    &.is-mode-1 { background: var(--el-color-primary-light-9); color: var(--el-color-primary); }
    &.is-mode-2 { background: var(--el-color-warning-light-9); color: var(--el-color-warning); }
  }

  h3 {
    flex: 1;
    overflow: hidden;
    min-width: 0;
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 15px;
    font-weight: 600;
    line-height: 20px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sv-scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 16px;

    &.has-video {
      display: flex;
      overflow: hidden;
    }
  }

  .sv-section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 10px;

    > div {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      color: var(--el-text-color-primary);
    }

    .el-icon { color: var(--sv-accent); font-size: 15px; }
    strong { font-size: 13px; font-weight: 600; line-height: 20px; }
    > span { color: var(--el-text-color-secondary); font-size: 11px; line-height: 16px; }

    a {
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
      gap: 3px;
      color: var(--el-color-primary);
      font-size: 12px;
      text-decoration: none;

      &:hover { text-decoration: underline; text-underline-offset: 3px; }
    }
  }

  .sv-content-section + .sv-material-section,
  .sv-material-section + .sv-content-section,
  .sv-material-section + .sv-material-section {
    padding-top: 18px;
    margin-top: 18px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .sv-video-section {
    display: grid;
    flex: 1;
    grid-template-rows: auto minmax(0, 1fr);
    min-height: 0;
    overflow: hidden;
  }

  .sv-video-body {
    display: flex;
    align-items: stretch;
    gap: 14px;
    min-width: 0;
    min-height: 0;
  }

  .sv-video-player {
    flex: 0 0 clamp(180px, 32%, 240px);
    width: clamp(180px, 32%, 240px);
    height: 100%;
    overflow: hidden;
    border-radius: 8px;
    background: #1d1d1f;

    video {
      display: block;
      width: 100%;
      height: 100%;
      background: #1d1d1f;
      object-fit: contain;
    }
  }

  .sv-video-info {
    display: flex;
    flex: 1;
    align-self: stretch;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
    box-sizing: border-box;
    padding: 13px 14px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-fill-color-lighter);
  }

  .sv-video-info-head {
    flex-shrink: 0;
    min-width: 0;
  }

  .sv-material-name {
    display: block;
    overflow: hidden;
    max-width: 100%;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 17px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sv-video-copy {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding-top: 11px;
    margin-top: 11px;
    border-top: 1px solid var(--el-border-color-lighter);

    &.is-direct {
      padding-top: 0;
      margin-top: 0;
      border-top: 0;
    }

    > span {
      flex-shrink: 0;
      margin-bottom: 6px;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }
  }

  .sv-video-copy-preview {
    flex: 1;
    min-height: 0;
    height: 0;
    overflow: auto;
    box-sizing: border-box;
    padding: 8px 10px;
    border-radius: 6px;
    background: var(--el-bg-color);
    color: var(--el-text-color-regular);

    :deep(.md-editor-preview-wrapper) { padding: 0; background: transparent; }
    :deep(.md-editor-preview) {
      color: var(--el-text-color-regular);
      font-size: 12px;
      line-height: 1.7;

      p { margin: 0 0 10px; }
      h1, h2, h3, h4, h5, h6 { margin: 14px 0 8px; font-size: 14px; }
      img, video { max-width: 100%; height: auto; border-radius: 5px; }
    }
  }

  .sv-video-copy-empty {
    margin: auto 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 20px;
  }

  .sv-reprint-row {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 10px;
    min-width: 0;
    padding-top: 11px;
    margin-top: 11px;
    border-top: 1px solid var(--el-border-color-lighter);

    > span {
      flex-shrink: 0;
      color: var(--el-text-color-secondary);
      font-size: 11px;
    }

    a {
      display: inline-flex;
      min-width: 0;
      align-items: center;
      gap: 5px;
      color: var(--el-color-primary);
      font-size: 12px;
      text-decoration: none;

      > span {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      &:hover { text-decoration: underline; text-underline-offset: 3px; }
    }

    em {
      color: var(--el-text-color-secondary);
      font-style: normal;
    }
  }

  .sv-video-remark {
    flex-shrink: 0;
    overflow: hidden;
    padding-top: 8px;
    margin-top: 8px;
    border-top: 1px solid var(--el-border-color-lighter);
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 18px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sv-manuscript-preview {
    overflow: hidden;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;

    :deep(.md-editor-preview-wrapper),
    :deep(.md-editor-preview) { background: var(--el-bg-color); }

    :deep(.md-editor-preview-wrapper) { padding: 18px 22px; }
    :deep(.md-editor-preview) {
      color: var(--el-text-color-regular);
      font-size: 14px;
      line-height: 1.85;

      p { margin: 0 0 14px; }
      h1, h2, h3, h4, h5, h6 { margin: 24px 0 12px; color: var(--el-text-color-primary); line-height: 1.45; }
      img, video { display: block; max-width: 100%; height: auto; margin: 16px auto; border-radius: 6px; }
      pre { overflow-x: auto; }
    }
  }

  .sv-legacy-link {
    a {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      max-width: 100%;
      color: var(--el-color-primary);
      font-size: 13px;
      text-decoration: none;

      span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
      &:hover { text-decoration: underline; text-underline-offset: 3px; }
    }
  }

  .sv-content-empty { min-height: 180px; }

  .sv-detail-footer {
    display: grid;
    flex-shrink: 0;
    grid-template-columns: minmax(0, 1.7fr) minmax(180px, 1fr);
    gap: 12px;
    padding-top: 12px;
    margin-top: 12px;
    border-top: 1px solid var(--el-border-color-lighter);

    &.only-profile {
      grid-template-columns: minmax(0, 1fr);
    }
  }

  .sv-profile-section dl {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    overflow: hidden;
    margin: 0;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;

    > div {
      min-width: 0;
      padding: 8px 10px;
      background: var(--el-bg-color);
      border-right: 1px solid var(--el-border-color-lighter);
      border-bottom: 1px solid var(--el-border-color-lighter);

      &:nth-child(3n) { border-right: 0; }
      &:nth-last-child(-n + 3) { border-bottom: 0; }
    }

    dt { color: var(--el-text-color-secondary); font-size: 10px; line-height: 16px; }
    dd {
      overflow: hidden;
      margin: 3px 0 0;
      color: var(--el-text-color-primary);
      font-size: 12px;
      font-weight: 500;
      line-height: 19px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .sv-remark-section {
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr);
    align-items: center;
    gap: 6px;
    min-width: 0;
    padding: 6px 8px;
    margin: 0;
    border: 1px solid var(--sv-border);
    border-radius: 6px;
    background: var(--sv-soft);
    color: var(--el-text-color-secondary);

    > .el-icon { color: var(--sv-accent); font-size: 13px; }
    span { font-size: 11px; line-height: 18px; white-space: nowrap; }
    p {
      overflow: hidden;
      margin: 0;
      color: var(--el-text-color-regular);
      font-size: 12px;
      line-height: 18px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
}

@media (max-width: 760px) {
  .short-video-order-detail {
    padding-top: 10px;

    .sv-video-head { padding: 10px 12px 9px; }
    .sv-head-main { flex-wrap: wrap; row-gap: 6px; }
    .sv-media .sv-media-logo { flex-basis: 26px; width: 26px; height: 26px; }
    h3 { font-size: 14px; line-height: 20px; }
    .sv-video-head time { white-space: normal; }
    .sv-scroll { padding: 12px; }
    .sv-manuscript-preview :deep(.md-editor-preview-wrapper) { padding: 16px; }
    .sv-profile-section dl { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .sv-profile-section dl > div {
      &:nth-child(3n) { border-right: 1px solid var(--el-border-color-lighter); }
      &:nth-child(even) { border-right: 0; }
      &:nth-last-child(-n + 3) { border-bottom: 1px solid var(--el-border-color-lighter); }
      &:nth-last-child(-n + 2) { border-bottom: 0; }
    }
  }
}

@media (max-width: 600px) {
  .short-video-order-detail {
    .sv-detail-footer {
      grid-template-columns: minmax(0, 1fr);
    }

    .sv-scroll.has-video {
      display: block;
      overflow: auto;
    }

    .sv-video-section {
      display: block;
      flex: none;
    }

    .sv-video-body {
      flex-direction: column;
      align-items: flex-start;
    }

    .sv-video-player {
      flex-basis: auto;
      width: min(100%, 280px);
      height: auto;
      aspect-ratio: 9 / 16;
    }

    .sv-video-info {
      width: 100%;
      max-height: none;
      box-sizing: border-box;
    }

    .sv-video-copy-preview {
      max-height: 260px;
    }
  }
}
</style>
