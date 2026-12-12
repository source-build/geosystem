<template>
  <main class="dashboard-content welcome-dashboard">
    <section class="welcome-hero">
      <div class="welcome-hero-text">
        <span class="welcome-hero-badge"><i />系统首页</span>
        <h1>{{ greeting }}，{{ userName }}</h1>
        <p class="welcome-hero-date"
          ><time>{{ today }}</time
          ><time>{{ clock }}</time></p
        >
        <p class="welcome-hero-desc"
          >从这里开始你的工作 · 从左侧菜单进入对应的功能模块，品牌诊断、AI
          创作、智能发布与建站都在一处。</p
        >
        <div class="welcome-hero-tags">
          <span
            v-for="item in modules.slice(0, 4)"
            :key="item.title"
            :class="`welcome-tag--${item.tone}`"
            ><DashboardIcon :name="item.icon" />{{ item.title }}</span
          >
        </div>
      </div>
      <div class="welcome-hero-art" aria-hidden="true">
        <svg viewBox="0 0 420 280" fill="none">
          <defs>
            <linearGradient
              id="wl-line"
              x1="40"
              y1="180"
              x2="260"
              y2="70"
              gradientUnits="userSpaceOnUse"
            >
              <stop stop-color="#2f7bff" />
              <stop offset=".5" stop-color="#8b5cf6" />
              <stop offset="1" stop-color="#ff2442" />
            </linearGradient>
            <linearGradient id="wl-bar" x1="0" y1="0" x2="0" y2="1">
              <stop stop-color="#0ecb8f" />
              <stop offset="1" stop-color="#0ecb8f" stop-opacity=".25" />
            </linearGradient>
            <radialGradient id="wl-blob" cx=".5" cy=".5" r=".5">
              <stop stop-color="#2f7bff" stop-opacity=".14" />
              <stop offset="1" stop-color="#2f7bff" stop-opacity="0" />
            </radialGradient>
            <radialGradient id="wl-blob2" cx=".5" cy=".5" r=".5">
              <stop stop-color="#ff2442" stop-opacity=".12" />
              <stop offset="1" stop-color="#ff2442" stop-opacity="0" />
            </radialGradient>
          </defs>
          <circle cx="300" cy="120" r="118" fill="url(#wl-blob)" />
          <circle cx="120" cy="220" r="90" fill="url(#wl-blob2)" />
          <rect
            x="36"
            y="34"
            width="232"
            height="158"
            rx="16"
            fill="var(--db-surface)"
            stroke="#e8edf4"
            stroke-width="2"
          />
          <circle cx="56" cy="54" r="4.5" fill="#ff2442" />
          <circle cx="70" cy="54" r="4.5" fill="#ff9d2e" />
          <circle cx="84" cy="54" r="4.5" fill="#0ecb8f" />
          <rect x="52" y="72" width="86" height="9" rx="4.5" fill="#eef2f8" />
          <rect x="52" y="88" width="56" height="9" rx="4.5" fill="#f3f6fb" />
          <path
            d="M52 158 L92 128 L122 142 L158 100 L192 118 L250 74"
            stroke="url(#wl-line)"
            stroke-width="4.5"
            stroke-linecap="round"
            stroke-linejoin="round"
            fill="none"
          />
          <path
            d="M52 158 L92 128 L122 142 L158 100 L192 118 L250 74 L250 176 L52 176 Z"
            fill="url(#wl-line)"
            opacity=".08"
          />
          <circle
            cx="158"
            cy="100"
            r="6"
            fill="#fff"
            stroke="#8b5cf6"
            stroke-width="3.5"
          />
          <circle
            cx="250"
            cy="74"
            r="6"
            fill="#fff"
            stroke="#ff2442"
            stroke-width="3.5"
          />
          <g>
            <rect
              x="292"
              y="150"
              width="86"
              height="58"
              rx="12"
              fill="var(--db-surface)"
              stroke="#e8edf4"
              stroke-width="2"
            />
            <rect x="306" y="164" width="34" height="8" rx="4" fill="#eef2f8" />
            <path
              d="M306 190 L318 178 L328 186 L344 166 L360 174"
              stroke="#0ecb8f"
              stroke-width="3.5"
              stroke-linecap="round"
              stroke-linejoin="round"
              fill="none"
            />
            <path
              d="M352 162 L360 174 L344 166 Z"
              fill="#0ecb8f"
              opacity=".9"
            />
          </g>
          <g>
            <rect
              x="286"
              y="52"
              width="72"
              height="44"
              rx="12"
              fill="var(--db-surface)"
              stroke="#e8edf4"
              stroke-width="2"
            />
            <circle cx="308" cy="74" r="11" fill="#8b5cf6" opacity=".16" />
            <path
              d="M303 74 L307 78 L314 70"
              stroke="#8b5cf6"
              stroke-width="3"
              stroke-linecap="round"
              stroke-linejoin="round"
              fill="none"
            />
            <rect
              x="326"
              y="66"
              width="20"
              height="7"
              rx="3.5"
              fill="#eef2f8"
            />
            <rect
              x="326"
              y="78"
              width="14"
              height="7"
              rx="3.5"
              fill="#f3f6fb"
            />
          </g>
          <rect
            x="52"
            y="196"
            width="12"
            height="34"
            rx="4"
            fill="url(#wl-bar)"
          />
          <rect
            x="72"
            y="184"
            width="12"
            height="46"
            rx="4"
            fill="url(#wl-bar)"
            opacity=".8"
          />
          <rect
            x="92"
            y="204"
            width="12"
            height="26"
            rx="4"
            fill="url(#wl-bar)"
            opacity=".6"
          />
          <circle cx="380" cy="230" r="5" fill="#ff9d2e" opacity=".7" />
          <circle cx="46" cy="228" r="4" fill="#2f7bff" opacity=".5" />
          <circle cx="340" cy="26" r="3.5" fill="#8b5cf6" opacity=".6" />
        </svg>
      </div>
    </section>

    <div class="welcome-grid">
      <div
        v-for="item in modules"
        :key="item.title"
        class="welcome-card"
        :class="`welcome-card--${item.tone}`"
      >
        <span class="welcome-card-icon"
          ><DashboardIcon :name="item.icon"
        /></span>
        <div>
          <h2>{{ item.title }}</h2>
          <p>{{ item.description }}</p>
        </div>
      </div>
    </div>

    <section class="welcome-steps">
      <div v-for="step in steps" :key="step.title" class="welcome-step">
        <span class="welcome-step-no">{{ step.no }}</span>
        <div
          ><h3>{{ step.title }}</h3
          ><p>{{ step.description }}</p></div
        >
      </div>
    </section>

    <footer class="welcome-footer">
      <span
        ><DashboardIcon
          name="users"
        />如需查看经营或业务数据概览，请联系管理员开通对应角色权限</span
      >
    </footer>
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import dayjs from "dayjs";
import { getLocalStoreUserInfo } from "@/utils/auth";
import DashboardIcon from "./shared/DashboardIcon.vue";

defineProps<{ scopeLabel?: string }>();
const userName = computed(() => {
  const user = getLocalStoreUserInfo();
  return user?.nick_name || user?.account || "欢迎回来";
});
const now = ref(new Date());
let timer: ReturnType<typeof setInterval> | undefined;
onMounted(() => {
  timer = setInterval(() => {
    now.value = new Date();
  }, 1000);
});
onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});
const greeting = computed(() => {
  const hour = dayjs(now.value).hour();
  if (hour < 6) return "凌晨好";
  if (hour < 12) return "早上好";
  if (hour < 14) return "中午好";
  if (hour < 18) return "下午好";
  return "晚上好";
});
const today = computed(() => {
  const weekday = new Intl.DateTimeFormat("zh-CN", { weekday: "long" }).format(
    now.value,
  );
  return `${dayjs(now.value).format("YYYY-MM-DD")} · ${weekday}`;
});
const clock = computed(() => dayjs(now.value).format("HH:mm:ss"));
const modules = [
  {
    title: "品牌诊断",
    description: "检测品牌在各 AI 平台的可见度与提及表现",
    icon: "diagnosis",
    tone: "red",
  },
  {
    title: "AI 创作",
    description: "商品套图、服饰套图等 AI 生成能力",
    icon: "image",
    tone: "violet",
  },
  {
    title: "智能发布",
    description: "内容投稿与发布任务管理",
    icon: "publish",
    tone: "blue",
  },
  {
    title: "智能建站",
    description: "网站项目搭建、编辑与发布",
    icon: "site",
    tone: "orange",
  },
  {
    title: "人员管理",
    description: "租户用户与管理端成员管理",
    icon: "users",
    tone: "teal",
  },
  {
    title: "系统管理",
    description: "菜单、角色与系统配置",
    icon: "platform",
    tone: "gray",
  },
];
const steps = [
  {
    no: "01",
    title: "开通权限",
    description: "联系管理员为账号开通对应业务角色",
  },
  {
    no: "02",
    title: "进入模块",
    description: "从左侧菜单进入品牌诊断、创作等模块",
  },
  {
    no: "03",
    title: "开始工作",
    description: "开通数据角色后，首页将展示对应经营概览",
  },
];
</script>

<style scoped lang="scss">
.welcome-dashboard {
  max-width: none;
  padding: 10px 28px 24px;
  --db-blue: #2f7bff;
  --db-red: #ff2442;
  --db-orange: #ff9d2e;
  --db-teal: #0ecb8f;
  --db-violet: #8b5cf6;
}
.welcome-hero {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
  align-items: center;
  gap: 20px;
  padding: 34px 36px 20px;
  overflow: hidden;
}
.welcome-hero::before {
  content: "";
  position: absolute;
  inset: -40% -20% auto auto;
  width: 480px;
  height: 480px;
  border-radius: 50%;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--db-violet) 7%, transparent) 0%,
    transparent 65%
  );
  pointer-events: none;
}
.welcome-hero-text {
  position: relative;
  min-width: 0;
}
.welcome-hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 4px 11px;
  border-radius: 999px;
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 7%, var(--db-surface));
  font-size: 11px;
}
.welcome-hero-badge i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--db-blue);
}
.welcome-hero h1 {
  margin-top: 14px;
  font-size: 30px;
  font-weight: 700;
  letter-spacing: -0.5px;
}
.welcome-hero-date {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-top: 8px;
  color: var(--db-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.welcome-hero-desc {
  margin-top: 14px;
  max-width: 430px;
  color: var(--db-muted);
  font-size: 12px;
  line-height: 1.8;
}
.welcome-hero-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}
.welcome-hero-tags > span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 999px;
  font-size: 11px;
}
.welcome-hero-tags svg {
  width: 13px;
  height: 13px;
}
.welcome-tag--red {
  color: #ff2442;
  background: color-mix(in srgb, #ff2442 6%, var(--db-surface));
}
.welcome-tag--violet {
  color: #8b5cf6;
  background: color-mix(in srgb, #8b5cf6 6%, var(--db-surface));
}
.welcome-tag--blue {
  color: #2f7bff;
  background: color-mix(in srgb, #2f7bff 6%, var(--db-surface));
}
.welcome-tag--orange {
  color: #ff9d2e;
  background: color-mix(in srgb, #ff9d2e 7%, var(--db-surface));
}
.welcome-hero-art {
  position: relative;
  max-width: 420px;
  justify-self: end;
}
.welcome-hero-art svg {
  display: block;
  width: 100%;
  height: auto;
}
.welcome-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  margin-top: 10px;
}
.welcome-card {
  flex-direction: column;
  gap: 12px;
}
.welcome-card {
  --card-accent: var(--db-blue);
  --card-start: #5493ff;
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 13px;
  overflow: hidden;
  padding: 16px 18px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--card-accent) 4%, var(--db-surface));
  transition:
    transform 0.2s ease,
    box-shadow 0.2s ease;
}
.welcome-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px color-mix(in srgb, var(--card-accent) 12%, transparent);
}
.welcome-card--red {
  --card-accent: #ff2442;
  --card-start: #ff7188;
}
.welcome-card--violet {
  --card-accent: #8b5cf6;
  --card-start: #a077ff;
}
.welcome-card--orange {
  --card-accent: #ff9d2e;
  --card-start: #ffd077;
}
.welcome-card--teal {
  --card-accent: #0ecb8f;
  --card-start: #63e6b0;
}
.welcome-card--gray {
  --card-accent: #7a8699;
  --card-start: #b7c2d4;
}
.welcome-card-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(140deg, var(--card-start), var(--card-accent));
  box-shadow:
    0 5px 12px color-mix(in srgb, var(--card-accent) 22%, transparent),
    inset 0 1px 0 rgb(255 255 255 / 22%);
}
.welcome-card-icon svg {
  width: 21px;
  height: 21px;
}
.welcome-card h2 {
  font-size: 14px;
  font-weight: 600;
}
.welcome-card p {
  margin-top: 5px;
  color: var(--db-muted);
  font-size: 11px;
  line-height: 1.7;
}
.welcome-steps {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-top: 12px;
  padding: 18px 20px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--db-blue) 3%, var(--db-surface));
}
.welcome-step {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}
.welcome-step + .welcome-step {
  padding-left: 12px;
  border-left: 1px dashed color-mix(in srgb, var(--db-blue) 22%, transparent);
}
.welcome-step-no {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border-radius: 11px;
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  background: linear-gradient(140deg, #5493ff, var(--db-blue));
  box-shadow: 0 5px 12px color-mix(in srgb, var(--db-blue) 22%, transparent);
}
.welcome-step h3 {
  font-size: 13px;
  font-weight: 600;
}
.welcome-step p {
  margin-top: 4px;
  color: var(--db-muted);
  font-size: 11px;
  line-height: 1.7;
}
.welcome-footer {
  display: flex;
  justify-content: center;
  margin-top: 14px;
  padding: 0 4px;
  color: var(--db-muted);
  font-size: 10px;
}
.welcome-footer > span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.welcome-footer svg {
  width: 12px;
  height: 12px;
}
@media (max-width: 1199px) {
  .welcome-hero {
    grid-template-columns: minmax(0, 1fr);
    padding: 26px 24px 8px;
  }
  .welcome-hero-art {
    display: none;
  }
  .welcome-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (max-width: 767px) {
  .welcome-dashboard {
    padding: 6px 14px 18px;
  }
  .welcome-hero h1 {
    font-size: 24px;
  }
  .welcome-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .welcome-card {
    flex-direction: row;
    gap: 13px;
  }
  .welcome-steps {
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .welcome-step + .welcome-step {
    padding-left: 0;
    border-left: 0;
    border-top: 1px dashed color-mix(in srgb, var(--db-blue) 22%, transparent);
    padding-top: 14px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .welcome-card {
    transition: none;
  }
}
</style>
