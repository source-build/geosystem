<template>
  <section class="xiaohongshu-order-detail">
    <article class="xhs-note-card">
      <header class="xhs-note-head">
        <div class="xhs-note-title-area">
          <div class="xhs-note-brand"><span>小红书</span></div>
          <div class="xhs-note-title-content">
            <div class="xhs-note-labels">
              <span class="xhs-note-type" :class="{ 'is-video': isVideoNote }">{{ noteType }}</span>
              <span v-if="displayAccount" class="xhs-note-account" :title="account">{{ account }}</span>
            </div>
            <h3 :title="detail.article_title">{{ detail.article_title || "未命名笔记" }}</h3>
          </div>
        </div>
        <time v-if="publishTime">出稿时间<br />{{ formatDateTime(publishTime) }}</time>
      </header>

      <div class="xhs-note-scroll" :class="{ 'is-video-note': isVideoNote && videoUrl }">
        <section v-if="isVideoNote && videoUrl" class="xhs-material-section xhs-video-section">
          <div class="xhs-section-head">
            <div><el-icon><VideoCamera /></el-icon><strong>投稿视频</strong></div>
            <a :href="videoUrl" target="_blank" rel="noopener noreferrer">下载视频<el-icon><TopRight /></el-icon></a>
          </div>
          <div class="xhs-video-card">
            <div class="xhs-video-player">
              <video
                :src="videoUrl"
                :poster="videoPoster"
                controls
                controlslist="nodownload"
                disablepictureinpicture
                preload="metadata"
              />
            </div>
            <div class="xhs-video-info">
              <div v-if="videoName" class="xhs-video-info-head">
                <span class="xhs-material-name" :title="videoName">{{ videoName }}</span>
              </div>
              <div v-if="detail.article_content" class="xhs-video-copy" :class="{ 'is-direct': !videoName }">
                <span>笔记文案</span>
                <div class="xhs-video-copy-preview">
                  <MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true"
                    :model-value="detail.article_content"
                    language="zh-CN"
                    preview-theme="default"
                    code-theme="github"
                  />
                </div>
              </div>
              <span v-else class="xhs-video-copy-empty">暂无笔记文案快照</span>
              <div v-if="detail.remark" class="xhs-video-remark" :title="detail.remark">投稿备注：{{ detail.remark }}</div>
            </div>
          </div>
        </section>

        <section v-if="detail.article_content && !isVideoNote" class="xhs-content-section">
          <div class="xhs-section-head">
            <div><el-icon><Document /></el-icon><strong>{{ isVideoNote ? "笔记文案" : "笔记正文" }}</strong></div>
            <span>{{ isVideoNote ? "随视频投稿的文案快照" : "投稿时的内容快照" }}</span>
          </div>
          <div class="xhs-manuscript-preview">
            <MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true"
              :model-value="detail.article_content"
              language="zh-CN"
              preview-theme="default"
              code-theme="github"
            />
          </div>
        </section>

        <section v-if="!isVideoNote && !detail.article_content && reprintUrl" class="xhs-legacy-link">
          <div class="xhs-section-head"><div><el-icon><Link /></el-icon><strong>关联链接</strong></div></div>
          <a :href="reprintUrl" target="_blank" rel="noopener noreferrer">
            <span>{{ reprintUrl }}</span><el-icon><TopRight /></el-icon>
          </a>
        </section>

        <el-empty
          v-if="!isVideoNote && !detail.article_content && !reprintUrl"
          class="xhs-content-empty"
          description="暂无笔记内容快照"
          :image-size="58"
        />

        <section v-if="imageUrls.length" class="xhs-material-section xhs-images-section">
          <div class="xhs-section-head">
            <div><el-icon><Picture /></el-icon><strong>笔记配图</strong></div>
            <span>共 {{ imageUrls.length }} 张</span>
          </div>
          <div class="xhs-image-grid">
            <div v-for="(url, index) in imageUrls" :key="`${url}-${index}`" class="xhs-image-item">
              <el-image
                :src="url"
                :preview-src-list="imageUrls"
                :initial-index="index"
                fit="cover"
                preview-teleported
              >
                <template #placeholder><div class="xhs-image-placeholder">加载中</div></template>
                <template #error><div class="xhs-image-placeholder">加载失败</div></template>
              </el-image>
              <span class="xhs-image-order">{{ index + 1 }}</span>
            </div>
          </div>
        </section>
      </div>
    </article>

    <footer v-if="profileItems.length || (detail.remark && !isVideoNote)" class="xhs-detail-footer">
      <section v-if="profileItems.length" class="xhs-profile-section">
        <dl>
          <div v-for="item in profileItems" :key="item.label">
            <dt>{{ item.label }}</dt>
            <dd :title="item.value">{{ item.value }}</dd>
          </div>
        </dl>
      </section>

      <section v-if="detail.remark" class="xhs-remark-section">
        <el-icon><ChatLineSquare /></el-icon>
        <span>投稿备注</span>
        <p :title="detail.remark">{{ detail.remark }}</p>
      </section>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { ChatLineSquare, Document, Link, Picture, TopRight, VideoCamera } from "@element-plus/icons-vue";
import { MdPreview } from "md-editor-v3";
import { sanitizeMarkdown } from "@/utils/sanitizeMarkdown";
import {
  formatCompactCount,
  formatDateTime,
  getDetailValue,
  isDisplayableUrl,
  normalizeDetailMaterialUrls,
  parseDetailObject,
  type SubmissionOrderDetail,
} from "./detailShared";

const props = defineProps<{ detail: SubmissionOrderDetail }>();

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

const account = computed(() => textValue(["account_name", "account", "xhs_name", "name", "media_name", "nickname"]));
const mediaName = computed(() => String(props.detail.provider_media_name || "").trim());
const displayAccount = computed(() => Boolean(account.value) && account.value !== mediaName.value);
const noteType = computed(() => {
  const value = textValue(["provider_media_subtype", "media_types", "submission_media_types", "note_type", "content_type"]);
  return value || "图文笔记";
});
const isVideoNote = computed(() => /视频/.test(noteType.value));
const publishTime = computed(() => props.detail.published_at || props.detail.provider_published_at);

const imageUrls = computed(() => {
  if (isVideoNote.value) return [];
  const explicitImages = getValue(["images", "image_urls", "imageUrls", "submission_images"]);
  const materialPayload = parseDetailObject(getValue(["submission_materials", "materials", "material_snapshot"]));
  const source = explicitImages ?? materialPayload?.images ?? materialPayload?.image_urls ?? getValue(["materials"]);
  return normalizeDetailMaterialUrls(source);
});

const videoPayload = computed(() => {
  const materialPayload = parseDetailObject(getValue(["submission_materials", "materials", "material_snapshot"]));
  const directVideo = getValue(["video", "video_url", "videoUrl", "submission_video"]);
  return parseDetailObject(directVideo) || directVideo || materialPayload?.video || materialPayload;
});
const videoUrl = computed(() => {
  if (!isVideoNote.value) return "";
  const direct = typeof videoPayload.value === "object"
    ? getDetailValue(videoPayload.value, ["url", "video_url", "src", "file_url", "presigned_url"])
    : videoPayload.value;
  const value = direct || getValue(["video_url", "videoUrl"]) || props.detail.reprint_url;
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
const reprintUrl = computed(() => isDisplayableUrl(props.detail.reprint_url) ? String(props.detail.reprint_url) : "");

const profileItems = computed(() => {
  const items = [
    { label: "小红书账号", value: account.value },
    { label: "地区", value: textValue(["city", "province", "area"]) },
    { label: "行业", value: textValue(["industry", "industry_type", "Industry"]) },
    { label: "粉丝数", value: formatCompactCount(getValue(["followers_count", "followersCount", "fans", "followers"])) },
    { label: "图文平均阅读", value: formatCompactCount(getValue(["note_art_avg_read", "noteArtAvgRead", "average_reads", "avg_reads"])) },
    { label: "视频平均阅读", value: formatCompactCount(getValue(["note_video_avg_read", "noteVideoAvgRead"])) },
  ];
  return items.filter((item) => Boolean(item.value));
});
</script>

<style lang="scss" scoped>
.xiaohongshu-order-detail {
  --xhs-accent: #ff2442;
  --xhs-accent-hover: #e61e3a;
  --xhs-soft: #fff0f2;
  --xhs-border: #ffd9df;

  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  padding-top: 14px;

  .xhs-note-card {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--xhs-border);
    border-radius: 10px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 3px rgb(255 36 66 / 6%);
  }

  .xhs-note-head {
    display: flex;
    flex-shrink: 0;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    padding: 11px 14px 10px;
    background: linear-gradient(135deg, #fff6f7 0%, #fff 70%);
    border-bottom: 1px solid var(--xhs-border);

    time {
      flex-shrink: 0;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
      text-align: right;
      white-space: nowrap;
    }
  }

  .xhs-note-title-area {
    display: flex;
    gap: 9px;
    min-width: 0;
  }

  .xhs-note-brand {
    display: flex;
    flex: 0 0 32px;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 8px;
    background: linear-gradient(135deg, #ff7187, var(--xhs-accent));
    color: #fff;
    font-size: 8px;
    font-weight: 600;
  }

  .xhs-note-title-content {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
  }

  .xhs-note-labels {
    display: flex;
    flex: 0 1 auto;
    align-items: center;
    gap: 5px;
    min-width: 0;
  }

  .xhs-note-type,
  .xhs-note-account {
    max-width: 100%;
    border-radius: 4px;
    font-size: 11px;
    line-height: 18px;
  }

  .xhs-note-type {
    padding: 0 7px;
    background: var(--xhs-soft);
    color: var(--xhs-accent);
    font-weight: 600;

    &.is-video { background: #fff5e8; color: var(--el-color-warning-dark-2); }
  }

  .xhs-note-account {
    overflow: hidden;
    color: var(--el-text-color-secondary);
    text-overflow: ellipsis;
    white-space: nowrap;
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

  .xhs-note-scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 16px;

    &.is-video-note {
      display: flex;
      overflow: hidden;
    }
  }

  .xhs-section-head {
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

    .el-icon { color: var(--xhs-accent); font-size: 15px; }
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

  .xhs-content-section + .xhs-material-section,
  .xhs-material-section + .xhs-content-section,
  .xhs-material-section + .xhs-material-section {
    padding-top: 18px;
    margin-top: 18px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .xhs-video-section {
    display: grid;
    flex: 1;
    grid-template-rows: auto minmax(0, 1fr);
    min-height: 0;
    overflow: hidden;

    .xhs-video-card {
      min-height: 0;
    }
  }

  .xhs-video-card {
    display: flex;
    align-items: stretch;
    gap: 14px;
    min-width: 0;
  }

  .xhs-video-player {
    flex: 0 0 clamp(180px, 34%, 240px);
    width: clamp(180px, 34%, 240px);
    height: 100%;
    aspect-ratio: auto;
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

  .xhs-video-info {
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

  .xhs-video-info-head {
    flex-shrink: 0;
    min-width: 0;
  }

  .xhs-material-name {
    display: block;
    overflow: hidden;
    max-width: 100%;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 17px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .xhs-video-copy {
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

  .xhs-video-copy-preview {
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

  .xhs-video-copy-empty {
    margin: auto 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 20px;
  }

  .xhs-video-remark {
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

  .xhs-manuscript-preview {
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    overflow: hidden;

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

  .xhs-image-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(108px, 1fr));
    gap: 10px;

    .xhs-image-item {
      position: relative;
      aspect-ratio: 1;
      overflow: hidden;
      border-radius: 7px;
      background: var(--el-fill-color-light);

      .el-image {
        display: block;
        width: 100%;
        height: 100%;
        cursor: zoom-in;
      }
    }
  }

  .xhs-image-placeholder {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }

  .xhs-image-order {
    position: absolute;
    top: 5px;
    left: 5px;
    padding: 0 6px;
    border-radius: 9px;
    background: rgb(31 41 55 / 70%);
    color: #fff;
    font-size: 10px;
    line-height: 18px;
    pointer-events: none;
  }

  .xhs-legacy-link {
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

  .xhs-content-empty { min-height: 180px; }

  .xhs-detail-footer {
    display: grid;
    flex-shrink: 0;
    grid-template-columns: minmax(0, 1.7fr) minmax(180px, 1fr);
    gap: 12px;
    padding-top: 12px;
    margin-top: 12px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .xhs-profile-section dl {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    margin: 0;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    overflow: hidden;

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

  .xhs-remark-section {
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr);
    align-items: center;
    gap: 6px;
    min-width: 0;
    padding: 6px 8px;
    margin: 0;
    border: 1px solid var(--xhs-border);
    border-radius: 6px;
    background: var(--xhs-soft);
    color: var(--el-text-color-secondary);

    > .el-icon { color: var(--xhs-accent); font-size: 13px; }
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
  .xiaohongshu-order-detail {
    padding-top: 10px;

    .xhs-note-head { padding: 10px 12px 9px; }
    .xhs-note-brand { flex-basis: 30px; width: 30px; height: 30px; font-size: 8px; }
    h3 { font-size: 14px; line-height: 20px; }
    .xhs-note-head time { white-space: normal; }
    .xhs-note-scroll { padding: 12px; }
    .xhs-manuscript-preview :deep(.md-editor-preview-wrapper) { padding: 16px; }
    .xhs-profile-section dl { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .xhs-profile-section dl > div {
      &:nth-child(3n) { border-right: 1px solid var(--el-border-color-lighter); }
      &:nth-child(even) { border-right: 0; }
      &:nth-last-child(-n + 3) { border-bottom: 1px solid var(--el-border-color-lighter); }
      &:nth-last-child(-n + 2) { border-bottom: 0; }
    }
  }
}

@media (max-width: 600px) {
  .xiaohongshu-order-detail {
    .xhs-detail-footer {
      grid-template-columns: minmax(0, 1fr);
    }

    .xhs-note-scroll.is-video-note {
      display: block;
      overflow: auto;
    }

    .xhs-video-section {
      display: block;
      flex: none;
    }

    .xhs-video-card {
      flex-direction: column;
      align-items: flex-start;
    }

    .xhs-video-player {
      flex-basis: auto;
      width: min(100%, 280px);
      height: auto;
      aspect-ratio: 9 / 16;
    }

    .xhs-video-info {
      width: 100%;
      max-height: none;
      box-sizing: border-box;
    }

    .xhs-video-copy-preview {
      max-height: 260px;
    }
  }
}
</style>
