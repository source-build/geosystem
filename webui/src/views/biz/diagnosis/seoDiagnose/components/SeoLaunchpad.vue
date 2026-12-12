<template>
  <section class="seo-launchpad" aria-labelledby="seo-launch-title">
    <div class="seo-hero">
      <header class="seo-hero-nav">
        <div class="seo-wordmark"
          ><ScanLine :size="24" :stroke-width="1.5" /><span
            >SEO 检测<span class="seo-wordmark-divider">/</span
            ><small>搜索可见性探索</small></span
          ></div
        >
        <button class="seo-history-link" type="button" @click="emit('history')"
          >检测报告 <ArrowUpRight :size="16" :stroke-width="1.5"
        /></button>
      </header>
      <div class="seo-hero-body">
        <div class="seo-hero-copy">
          <div class="seo-hero-eyebrow"
            ><span></span>从一次真实搜索，重新认识你的网站</div
          >
          <h1 id="seo-launch-title"
            >你的网站，<br />被搜索<span class="seo-title-mark">看见</span
            >了吗？</h1
          >
          <p class="seo-hero-description"
            >用户在找答案，也在寻找你。<br />看清官网位置、品牌提及与竞争域名，让每一次优化有迹可循。</p
          >
          <form class="seo-domain-entry" @submit.prevent="emit('configure')">
            <label class="seo-domain-input"
              ><Globe2 :size="20" :stroke-width="1.5" /><input
                v-model="website"
                aria-label="官网地址"
                type="text"
                inputmode="url"
                autocomplete="url"
                maxlength="2048"
                placeholder="输入你的官网域名"
            /></label>
            <button class="seo-launch-button" type="submit"
              >创建检测 <ArrowUpRight :size="20" :stroke-width="1.5"
            /></button>
          </form>
          <div class="seo-entry-footnote"
            ><span>百度与 Bing</span><span>按平台计费</span
            ><span>后台异步执行</span></div
          >
          <p v-if="configError" class="seo-hero-error" role="alert">{{
            configError
          }}</p>
        </div>
        <div
          class="seo-search-scene"
          role="img"
          aria-label="搜索结果解析示意：从关键词查询中识别官网、品牌提及与竞争域名，不代表实际检测数据"
        >
          <div class="seo-scene-coordinate seo-scene-coordinate--top"
            ><span>搜索结果解析示意</span></div
          >
          <div class="seo-scene-stage" aria-hidden="true">
            <div class="seo-result-plane seo-result-plane--back"
              ><div class="seo-plane-heading"
                ><Search :size="16" :stroke-width="1.5" /><span
                  >用户正在搜索的关键词</span
                ></div
              ><div v-for="item in 4" :key="item" class="seo-skeleton-result"
                ><i></i><b></b><span></span><span></span></div
            ></div>
            <div class="seo-result-plane seo-result-plane--middle"
              ><div class="seo-plane-heading"
                ><span>搜索结果</span><span>识别 · 匹配 · 聚合</span></div
              ><div v-for="item in 3" :key="item" class="seo-skeleton-result"
                ><i></i><b></b><span></span><span></span></div
            ></div>
            <div class="seo-result-plane seo-result-plane--front">
              <div class="seo-plane-heading"
                ><span class="seo-lens-label"
                  ><ScanLine :size="16" :stroke-width="1.5" />官网识别</span
                ><ArrowUpRight :size="16" :stroke-width="1.5"
              /></div>
              <div class="seo-featured-domain"
                ><span class="seo-domain-symbol"
                  ><Globe2 :size="24" :stroke-width="1.5" /></span
                ><span
                  >{{ displayDomain }}<small>品牌的搜索坐标</small></span
                ></div
              >
              <div class="seo-featured-title"
                >让搜索结果，<br />成为看得见的品牌线索。</div
              >
              <div class="seo-featured-lines"><span></span><span></span></div>
              <div class="seo-featured-footer"
                ><span>官网位置</span><span>品牌提及</span
                ><span>页面发现</span></div
              >
              <div class="seo-scan-beam"></div>
            </div>
            <div class="seo-scene-tag"><span></span>从关键词，到品牌可见性</div>
          </div>
          <div class="seo-scene-coordinate seo-scene-coordinate--bottom"
            ><span>关键词 / 网站 / 内容</span
            ><span
              >以搜索结果为依据
              <ArrowDownRight :size="14" :stroke-width="1.5" /></span
          ></div>
        </div>
      </div>
      <footer class="seo-hero-footer"
        ><span>不只看见一个位置，更看清它背后的结果。</span
        ><button type="button" @click="emit('history')"
          >查看检测报告 <ArrowUpRight :size="16" :stroke-width="1.5" /></button
      ></footer>
    </div>
    <div class="seo-capabilities">
      <div class="seo-capability-intro"
        ><span>一次检测，三种视角</span><h2>从搜索，到洞察。</h2
        ><small>每一条结论，都能回到搜索结果</small></div
      >
      <div class="seo-capability"
        ><span class="seo-capability-number">01 / 被发现</span
        ><h3>官网出现在哪里</h3
        ><p>查看关键词覆盖与官网来源位置，展开每一条搜索结果。</p></div
      >
      <div class="seo-capability"
        ><span class="seo-capability-number">02 / 被比较</span
        ><h3>谁与你同时出现</h3
        ><p>识别搜索结果中的竞争域名，了解品牌被提及的上下文。</p></div
      >
      <div class="seo-capability"
        ><span class="seo-capability-number">03 / 被追踪</span
        ><h3>内容是否留下足迹</h3
        ><p>跟踪指定文章的发现情况，对比同口径历史任务的位置变化。</p></div
      >
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import {
  ArrowDownRight,
  ArrowUpRight,
  Globe2,
  ScanLine,
  Search,
} from "lucide-vue-next";

const website = defineModel<string>("website", { required: true });
defineProps<{ configError: string }>();
const emit = defineEmits<{ configure: []; history: [] }>();

const displayDomain = computed(() => {
  const value = website.value.trim();
  if (!value) return "你的官网";
  try {
    return (
      new URL(/^https?:\/\//i.test(value) ? value : `https://${value}`)
        .hostname || "你的官网"
    );
  } catch {
    return "你的官网";
  }
});
</script>

<style scoped lang="scss">
.seo-launchpad {
  margin-bottom: 24px;
  min-width: 0;
  width: 100%;
  container: seo-launch / inline-size;
  .seo-hero {
    overflow: hidden;
    position: relative;
    border-radius: 24px;
    background: #111412;
    color: #f4f6f2;
    padding: 0 clamp(24px, 3cqw, 48px);
    .seo-hero-nav {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 24px;
      padding: 20px 0;
      border-bottom: 1px solid #ffffff14;
      .seo-wordmark {
        display: flex;
        align-items: center;
        gap: 12px;
        font-size: 18px;
        font-weight: 500;
        > span {
          display: flex;
          align-items: center;
          gap: 16px;
        }
        small {
          font-size: 12px;
          font-weight: 400;
          color: #a8b0a8;
        }
        .seo-wordmark-divider {
          color: #657065;
          font-weight: 400;
        }
      }
      .seo-history-link {
        display: flex;
        align-items: center;
        gap: 8px;
        font-size: 12px;
        color: #c1c7c0;
        &:hover {
          color: #e0f5ad;
        }
      }
    }
    button {
      font-family: inherit;
      border: 0;
      cursor: pointer;
      background: none;
      color: inherit;
      transition:
        background-color 180ms ease,
        color 180ms ease;
      &:focus-visible {
        outline: 2px solid #d6eea5;
        outline-offset: 5px;
      }
    }
    .seo-hero-body {
      display: grid;
      grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
      gap: 32px;
      align-items: center;
      padding: 28px 0 32px;
    }
    .seo-hero-copy {
      position: relative;
      z-index: 2;
      animation: seo-copy-enter 700ms cubic-bezier(0.22, 1, 0.36, 1) both;
      .seo-hero-eyebrow {
        display: flex;
        align-items: center;
        gap: 8px;
        font-size: 12px;
        color: #c1c7c0;
        margin-bottom: 24px;
        > span {
          width: 6px;
          height: 6px;
          background: #d6eea5;
          border-radius: 50%;
          flex-shrink: 0;
        }
      }
      h1 {
        font-size: clamp(32px, 4.4cqw, 64px);
        font-weight: 500;
        line-height: 1.28;
        letter-spacing: -2px;
        margin: 0;
        .seo-title-mark {
          color: #d6eea5;
        }
      }
      .seo-hero-description {
        color: #a8b0a8;
        font-size: 14px;
        line-height: 1.9;
        margin: 24px 0 32px;
        max-width: 440px;
      }
      .seo-domain-entry {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 8px;
        border-radius: 12px;
        background: #f4f6f2;
        color: #182016;
        box-sizing: border-box;
        width: 100%;
        &:focus-within {
          outline: 2px solid #d6eea5;
          outline-offset: 4px;
        }
      }
      .seo-domain-input {
        display: flex;
        align-items: center;
        gap: 12px;
        padding-left: 8px;
        min-width: 0;
        flex: 1;
        > svg {
          flex-shrink: 0;
          color: #677060;
        }
        input {
          outline: 0;
          border: 0;
          min-width: 0;
          width: 100%;
          background: transparent;
          color: #182016;
          font-family: inherit;
          font-size: 14px;
          padding: 8px 0;
          &::placeholder {
            color: #70766b;
          }
        }
      }
      .seo-launch-button {
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        gap: 16px;
        border-radius: 8px;
        background: #d6eea5;
        color: #182016;
        font-size: 14px;
        font-weight: 500;
        height: 48px;
        padding: 0 20px;
        &:hover {
          background: #c3df89;
        }
        &:focus-visible {
          outline-color: #374a26;
        }
      }
      .seo-entry-footnote {
        display: flex;
        flex-wrap: wrap;
        gap: 8px 20px;
        margin-top: 16px;
        font-size: 11px;
        color: #a8b0a8;
        > span + span::before {
          content: "/";
          color: #657065;
          margin-right: 20px;
        }
      }
      .seo-hero-error {
        color: #f5c7a6;
        font-size: 12px;
        line-height: 1.7;
        margin: 16px 0 0;
      }
    }
    .seo-search-scene {
      min-width: 0;
      .seo-scene-coordinate {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 12px;
        font-size: 11px;
        color: #a8b0a8;
        > span {
          display: flex;
          align-items: center;
          gap: 8px;
        }
      }
      .seo-scene-coordinate--top {
        padding-bottom: 16px;
        border-bottom: 1px solid #ffffff14;
      }
      .seo-scene-coordinate--bottom {
        padding-top: 16px;
        border-top: 1px solid #ffffff14;
      }
      .seo-scene-stage {
        position: relative;
        height: 364px;
        margin-top: 24px;
        perspective: 1100px;
        isolation: isolate;
      }
      .seo-result-plane {
        position: absolute;
        box-sizing: border-box;
        width: 72%;
        height: 280px;
        padding: 20px;
        border: 1px solid #ffffff1c;
        border-radius: 12px;
        transform: rotateY(-20deg) rotateX(10deg) rotateZ(-7deg);
        background: #202620;
        box-shadow: 0 24px 40px #00000030;
        transition: transform 600ms cubic-bezier(0.22, 1, 0.36, 1);
        animation: seo-plane-enter 900ms cubic-bezier(0.22, 1, 0.36, 1) both;
      }
      .seo-result-plane--back {
        top: 12px;
        left: 24%;
        color: #9fa99d;
        background: #181d19;
        animation-delay: 80ms;
      }
      .seo-result-plane--middle {
        top: 40px;
        left: 14%;
        color: #b4bcb2;
        background: #252c25;
        animation-delay: 160ms;
      }
      .seo-result-plane--front {
        top: 76px;
        left: 4%;
        background: #e2edcc;
        color: #28321f;
        border-color: #e2edcc;
        overflow: hidden;
        animation-delay: 240ms;
      }
      .seo-plane-heading {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 12px;
        font-size: 11px;
        padding-bottom: 16px;
        border-bottom: 1px solid currentColor;
        border-bottom-color: #ffffff14;
        .seo-lens-label {
          display: flex;
          align-items: center;
          gap: 8px;
        }
      }
      .seo-result-plane--front .seo-plane-heading {
        border-bottom-color: #28321f1a;
      }
      .seo-skeleton-result {
        display: flex;
        flex-direction: column;
        gap: 6px;
        margin-top: 16px;
        i {
          width: 28%;
          height: 4px;
          border-radius: 2px;
          background: #ffffff1a;
        }
        b {
          width: 70%;
          height: 6px;
          border-radius: 2px;
          background: #ffffff26;
        }
        > span {
          width: 94%;
          height: 3px;
          background: #ffffff12;
          &:last-child {
            width: 62%;
          }
        }
      }
      .seo-featured-domain {
        display: flex;
        align-items: center;
        gap: 12px;
        margin-top: 20px;
        font-size: 14px;
        > span:last-child {
          min-width: 0;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
        small {
          display: block;
          margin-top: 4px;
          font-size: 11px;
          color: #59634d;
        }
        .seo-domain-symbol {
          display: grid;
          place-items: center;
          width: 40px;
          height: 40px;
          border: 1px solid #28321f24;
          border-radius: 50%;
          flex-shrink: 0;
        }
      }
      .seo-featured-title {
        font-size: 22px;
        line-height: 1.5;
        font-weight: 500;
        margin-top: 16px;
      }
      .seo-featured-lines {
        display: flex;
        flex-direction: column;
        gap: 6px;
        margin-top: 12px;
        > span {
          height: 3px;
          width: 88%;
          background: #28321f24;
          &:last-child {
            width: 64%;
          }
        }
      }
      .seo-featured-footer {
        display: flex;
        gap: 16px;
        margin-top: 20px;
        font-size: 11px;
        color: #59634d;
      }
      .seo-scan-beam {
        pointer-events: none;
        position: absolute;
        top: -30%;
        left: 0;
        right: 0;
        height: 28%;
        border-bottom: 1px solid #ffffffc0;
        background: linear-gradient(transparent, #ffffff60);
        animation: seo-scan-pass 2400ms 700ms ease-in-out 2 both;
      }
      .seo-scene-tag {
        display: flex;
        align-items: center;
        gap: 8px;
        position: absolute;
        bottom: 4px;
        right: 0;
        font-size: 11px;
        background: #111412;
        padding: 10px 12px;
        border: 1px solid #ffffff1c;
        border-radius: 6px;
        color: #c1c7c0;
        > span {
          width: 4px;
          height: 4px;
          border-radius: 50%;
          background: #d6eea5;
        }
      }
      &:hover {
        .seo-result-plane--front {
          transform: rotateY(-12deg) rotateX(5deg) rotateZ(-4deg)
            translate(-4px, 4px);
        }
        .seo-result-plane--back {
          transform: rotateY(-20deg) rotateX(10deg) rotateZ(-7deg)
            translate(8px, -4px);
        }
      }
    }
    .seo-hero-footer {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 20px;
      padding: 20px 0;
      border-top: 1px solid #ffffff14;
      color: #a8b0a8;
      font-size: 12px;
      button {
        display: flex;
        align-items: center;
        gap: 12px;
        font-size: 12px;
        &:hover {
          color: #e0f5ad;
        }
      }
    }
  }
  .seo-capabilities {
    display: grid;
    grid-template-columns: 1fr repeat(3, 1.2fr);
    gap: 24px;
    align-items: center;
    background: var(--el-bg-color-overlay);
    padding: 24px;
    margin-top: 12px;
    border-radius: 16px;
    .seo-capability-intro {
      > span,
      > small {
        font-size: 11px;
        color: var(--el-text-color-secondary);
      }
      h2 {
        font-size: 20px;
        line-height: 1.5;
        font-weight: 500;
        margin: 8px 0;
      }
      > small {
        line-height: 1.8;
      }
    }
    .seo-capability {
      border-left: 1px solid var(--el-border-color-extra-light);
      padding-left: 24px;
      min-width: 0;
      .seo-capability-number {
        font-size: 11px;
        color: var(--el-text-color-secondary);
      }
      h3 {
        font-size: 14px;
        font-weight: 500;
        margin: 8px 0;
      }
      p {
        font-size: 12px;
        line-height: 1.8;
        color: var(--el-text-color-secondary);
        margin: 0;
        max-width: 360px;
      }
    }
  }
}
@keyframes seo-copy-enter {
  from {
    opacity: 0;
    transform: translateY(16px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@keyframes seo-plane-enter {
  from {
    opacity: 0;
    translate: 20px 16px;
  }
  to {
    opacity: 1;
    translate: 0 0;
  }
}
@keyframes seo-scan-pass {
  0% {
    top: -30%;
    opacity: 0;
  }
  15% {
    opacity: 1;
  }
  85% {
    opacity: 1;
  }
  100% {
    top: 110%;
    opacity: 0;
  }
}
@container seo-launch (max-width: 1200px) {
  .seo-launchpad {
    .seo-hero {
      padding: 0 32px;
      .seo-hero-body {
        gap: 20px;
      }
      .seo-search-scene {
        .seo-result-plane {
          width: 80%;
          padding: 16px;
        }
        .seo-result-plane--back {
          left: 18%;
        }
        .seo-result-plane--middle {
          left: 10%;
        }
        .seo-result-plane--front {
          left: 0;
        }
        .seo-featured-title {
          font-size: 20px;
        }
      }
      .seo-hero-copy .seo-launch-button {
        padding: 0 16px;
        gap: 8px;
      }
    }
    .seo-capabilities {
      padding: 20px;
      gap: 20px;
      .seo-capability {
        padding-left: 20px;
      }
    }
  }
}
@container seo-launch (max-width: 960px) {
  .seo-launchpad {
    .seo-hero {
      .seo-hero-body {
        grid-template-columns: minmax(0, 1fr);
        gap: 28px;
        padding: 28px 0;
      }
      .seo-hero-copy {
        h1 {
          font-size: 48px;
        }
        .seo-domain-entry {
          max-width: 100%;
        }
      }
      .seo-search-scene {
        max-width: 520px;
        width: 100%;
        margin: 0 auto;
        .seo-scene-stage {
          height: 344px;
        }
        .seo-result-plane--front {
          top: 56px;
        }
        .seo-result-plane--middle {
          top: 32px;
        }
        .seo-result-plane--back {
          top: 8px;
        }
      }
    }
    .seo-capabilities {
      grid-template-columns: repeat(3, minmax(0, 1fr));
      .seo-capability-intro {
        grid-column: 1 / -1;
        h2 br {
          display: none;
        }
      }
      .seo-capability {
        padding-left: 0;
        border-left: 0;
        h3 {
          margin-top: 16px;
        }
      }
    }
  }
}
@container seo-launch (max-width: 560px) {
  .seo-launchpad {
    .seo-hero {
      border-radius: 16px;
      padding: 0 20px;
      .seo-hero-nav {
        padding: 20px 0;
        gap: 12px;
        .seo-wordmark {
          font-size: 16px;
          small,
          .seo-wordmark-divider {
            display: none;
          }
        }
        .seo-history-link {
          font-size: 11px;
          gap: 4px;
        }
      }
      .seo-hero-copy {
        h1 {
          font-size: 36px;
          letter-spacing: -1px;
        }
        .seo-hero-eyebrow {
          font-size: 11px;
        }
        .seo-hero-description {
          font-size: 13px;
        }
        .seo-domain-entry {
          flex-wrap: wrap;
          padding: 8px;
          gap: 8px;
        }
        .seo-domain-input {
          flex-basis: 100%;
          box-sizing: border-box;
          padding: 4px 8px;
        }
        .seo-launch-button {
          width: 100%;
          height: 44px;
          justify-content: space-between;
        }
        .seo-entry-footnote {
          gap: 8px 12px;
          > span + span::before {
            margin-right: 12px;
          }
        }
      }
      .seo-search-scene {
        .seo-result-plane {
          height: 260px;
        }
        .seo-featured-title {
          font-size: 18px;
        }
        .seo-featured-footer {
          gap: 8px;
        }
        .seo-scene-stage {
          height: 324px;
        }
        .seo-scene-coordinate {
          font-size: 11px;
          gap: 8px;
        }
      }
      .seo-hero-footer {
        align-items: flex-start;
        line-height: 1.7;
        > span {
          max-width: 180px;
        }
        button {
          white-space: nowrap;
        }
      }
    }
    .seo-capabilities {
      grid-template-columns: minmax(0, 1fr);
      padding: 28px 24px;
      gap: 24px;
      .seo-capability {
        border-top: 1px solid var(--el-border-color-extra-light);
        padding-top: 20px;
        h3 {
          margin-top: 12px;
        }
      }
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  .seo-launchpad .seo-hero {
    .seo-hero-copy,
    .seo-search-scene .seo-result-plane,
    .seo-search-scene .seo-scan-beam {
      animation: none;
      transition: none;
    }
    .seo-search-scene .seo-scan-beam {
      display: none;
    }
  }
}
</style>
