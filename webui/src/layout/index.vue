<template>
  <div class="layout" @click="layoutClick">
    <div
      class="app-notice"
      :class="{ 'is-visible': noticeShow }"
      :style="bannerNoticeStyle"
      :inert="!noticeShow"
      :aria-hidden="!noticeShow"
    >
      <div class="app-notice-inner">
        <f-svg-icon
          class="app-notice-icon"
          :name="bannerNoticeIconName"
          size="17px"
          color="#fff"
          aria-hidden="true"
        />
        <span class="app-notice-title" :title="bannerNotice?.title">{{
          bannerNotice?.title
        }}</span>
        <span v-if="bannerPublishedLabel" class="app-notice-time">{{
          bannerPublishedLabel
        }}</span>
        <button
          type="button"
          class="app-notice-link"
          :disabled="bannerDetailLoading"
          @click="openBannerNoticeDetail"
          >{{ bannerDetailLoading ? "加载中" : "查看" }}</button
        >
        <button
          type="button"
          class="app-notice-close"
          aria-label="暂不处理"
          @click="dismissBannerNotice"
          >暂不处理</button
        >
      </div>
    </div>
    <div class="layout-container" :style="`top:${noticeShow ? 40 : 0}px`">
      <aside-menu />
      <div class="layout-main">
        <div class="navbar-container animation-show">
          <div
            class="system-title animation-show"
            v-if="breadcrumbList.length == 0"
          >
            {{ enterprise }}
          </div>
          <div class="flex-1" v-else>
            <el-breadcrumb separator-icon="ArrowRight">
              <el-breadcrumb-item
                class="animation-show"
                v-for="(item, index) in breadcrumbList"
                ><span
                  :style="{
                    color:
                      index == breadcrumbList.length - 1
                        ? '#1d2432'
                        : '#606266',
                  }"
                  >{{ item.name }}</span
                ></el-breadcrumb-item
              >
            </el-breadcrumb>
          </div>
          <div class="right-info">
            <AuraAIEntry />
            <div class="active">
              <el-dropdown
                v-if="canViewStationNotifications"
                trigger="click"
                placement="bottom-end"
                popper-class="notification-center-menu"
                @command="openNotificationCategory"
              >
                <el-badge
                  :value="unreadCount"
                  :max="99"
                  :hidden="!unreadCount"
                  class="notification-badge"
                >
                  <button
                    type="button"
                    class="notification-trigger"
                    aria-label="通知中心"
                    title="通知中心"
                  >
                    <f-svg-icon name="notice" size="25" color="#606266" />
                  </button>
                </el-badge>
                <template #dropdown>
                  <el-dropdown-menu>
                    <li class="notification-menu-header" role="presentation">
                      <span class="notification-menu-heading">通知中心</span>
                      <span class="notification-menu-summary">{{
                        unreadCount ? `${unreadCount} 条未读` : "暂无未读"
                      }}</span>
                    </li>
                    <el-dropdown-item command="main-station">
                      <span class="notification-menu-item">
                        <span class="notification-menu-icon station"
                          ><el-icon><Bell /></el-icon
                        ></span>
                        <span class="notification-menu-copy"
                          ><strong>全站通知</strong
                          ><small>版本更新、通知公告与待办提醒</small></span
                        >
                        <span class="notification-menu-meta"
                          ><span
                            v-if="unreadCount"
                            class="notification-menu-count"
                            title="未读通知"
                            >{{ unreadCount }}</span
                          ><el-icon><ArrowRight /></el-icon
                        ></span>
                      </span>
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <el-tooltip effect="dark" content="设置">
                <f-svg-icon
                  name="setting"
                  class="cursor-pointer"
                  size="18"
                  color="#606266"
                  @click="settingDrawerVisible = true"
                />
              </el-tooltip>
            </div>
            <div class="user-info">
              <f-image class="avatar" adminAvatar />
              <el-dropdown>
                <div class="user-meta">
                  <div class="user-meta-top">
                    <span class="nickname">{{ userInfo.nick_name }}</span>
                    <el-icon><CaretBottom /></el-icon>
                  </div>
                  <div class="tenant-name" v-if="tenantName">{{
                    tenantName
                  }}</div>
                </div>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item @click="logout"
                      >退出登录</el-dropdown-item
                    >
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </div>
        <div class="tabs-container animation-show">
          <div class="left-box">
            <el-tag
              class="tag"
              :class="{ 'tag-active': dashboardSelect }"
              @click="selectDashboardHandler"
            >
              <div class="tag-box">
                <span class="label">仪表盘</span>
              </div>
            </el-tag>
          </div>
          <div class="line"></div>
          <div class="content-box">
            <div class="tabs">
              <el-tag
                v-for="(item, index) in tags"
                class="tag"
                :class="{ 'tag-active': item.select }"
                :id="`tab-${index}`"
                @click="handlerSelect(item)"
                @contextmenu.prevent="handlerContextmenu(index)"
              >
                <div class="tag-box">
                  <template v-if="item.meta">
                    <template v-if="item.meta.icon_type == 1">
                      <f-svg-icon
                        :name="item.meta.icon"
                        :color="
                          item.select ? 'var(--el-color-primary)' : '#717377'
                        "
                        class="meta-icon"
                      />
                    </template>
                    <div v-else style="width: 5px"></div>
                  </template>
                  <span class="label">{{ tagDisplayNames[item.path] }}</span>
                  <el-icon
                    class="icon"
                    @click.stop="handlerRemoveTag(item)"
                    style="opacity: 0"
                    ><Close
                  /></el-icon>
                </div>
              </el-tag>
            </div>
          </div>
        </div>
        <div class="_page_container animation-show">
          <router-view v-slot="{ Component }">
            <transition name="fade-transform" mode="out-in">
              <keep-alive :include="perStore.cacheComponentNameList">
                <component :is="Component" />
              </keep-alive>
            </transition>
          </router-view>
        </div>
      </div>
    </div>

    <div
      class="contextmenu-container"
      v-if="contextmenu.show"
      :style="contextmenuStyle"
    >
      <div class="content">
        <div class="item" @click="handlerContextmenuCloseOther">
          <span class="label">关闭其他</span>
        </div>
        <div class="item" @click="handlerContextmenuCloseAll">
          <span class="label">关闭所有</span>
        </div>
        <div
          class="item"
          @click="handlerContextmenuCloseLeft"
          v-if="contextmenu.isLeft"
        >
          <span class="label">关闭左侧</span>
        </div>
        <div
          class="item"
          @click="handlerContextmenuCloseRight"
          v-if="contextmenu.isRight"
        >
          <span class="label">关闭右侧</span>
        </div>
      </div>
    </div>
    <settingDrawer v-model:visible="settingDrawerVisible" />
    <UpdateNotificationDrawer
      v-if="canViewStationNotifications"
      ref="notificationDrawerRef"
      v-model="notificationDrawerVisible"
      @open="loadUnreadCount"
      @read="handleNotificationRead"
    />
  </div>
</template>
<script setup lang="ts" name="layout">
import { ArrowRight, Bell } from "@element-plus/icons-vue";
import asideMenu from "./aside.vue";
import { delTokenUser, getLocalStoreUserInfo, hasUserInfo } from "@/utils/auth";
import bus from "@/utils/bus";
import { TagItem, useMenuStore } from "@/store/menu";
import { usePermissionStore } from "@/store/permission";
import settingDrawer from "./components/settingDrawer.vue";
import AuraAIEntry from "./components/AuraAIEntry.vue";
import UpdateNotificationDrawer from "./components/UpdateNotificationDrawer.vue";
import dayjs from "dayjs";
import { closeSSE } from "@/sse/sse";
import { getUserTenantDept } from "@/api/user/userBrief";
import {
  getCustomerNotificationBanner,
  getCustomerNotificationUnread,
  type CustomerNotification,
  type CustomerNotificationBanner,
} from "@/api/system/updateNotification";

const router = useRouter();
const route = useRoute();
const tags = ref<Array<TagItem>>([]);
const dashboardSelect = ref(false);
const settingDrawerVisible = ref(false);
const canViewStationNotifications = computed(() => {
  const roles = String(userInfo.value?.roles || "")
    .split(",")
    .map((role) => role.trim());
  return (
    Number(userInfo.value?.id) === 1 ||
    roles.includes("tenant") ||
    roles.includes("superTenant")
  );
});
const notificationDrawerVisible = ref(false);
const notificationDrawerRef =
  ref<InstanceType<typeof UpdateNotificationDrawer>>();
const bannerNotice = ref<CustomerNotificationBanner | null>(null);
const bannerDetailLoading = ref(false);
const BANNER_PRESET_COLORS: Record<string, string> = {
  primary: "var(--el-color-primary)",
  success: "var(--el-color-success)",
  warning: "var(--el-color-warning)",
  danger: "var(--el-color-danger)",
  info: "var(--el-color-info)",
};
const bannerNoticeStyle = computed(() => {
  if (!bannerNotice.value) return {};
  const color = bannerNotice.value.banner_color || "primary";
  return { backgroundColor: BANNER_PRESET_COLORS[color] || color };
});
const bannerNoticeIconName = computed(() => {
  switch (bannerNotice.value?.notification_type) {
    case "announcement":
      return "announcement";
    case "todo":
      return "todo";
    case "version":
      return "upgrade";
    default:
      return "notice-line";
  }
});
const bannerPublishedLabel = computed(() => {
  const value = bannerNotice.value?.published_at;
  return value ? dayjs(value).fromNow() : "";
});
const BANNER_DISMISS_KEY = "notification-banner-dismissed-inbox";
const dismissedBannerIds = new Set<string>();
try {
  const saved = JSON.parse(sessionStorage.getItem(BANNER_DISMISS_KEY) || "[]");
  if (Array.isArray(saved)) {
    saved.forEach((id) => {
      if (typeof id === "string") dismissedBannerIds.add(id);
    });
  }
} catch {}
function dismissBannerNotice() {
  if (!bannerNotice.value) return;
  dismissedBannerIds.add(String(bannerNotice.value.id));
  try {
    sessionStorage.setItem(
      BANNER_DISMISS_KEY,
      JSON.stringify([...dismissedBannerIds]),
    );
  } catch {}
  bannerNotice.value = null;
}
const unreadBySource = reactive({ mainStation: 0 });
const unreadCount = computed(() =>
  Object.values(unreadBySource).reduce(
    (total, count) => total + Math.max(0, count),
    0,
  ),
);
function openNotificationCategory(command: string) {
  if (command !== "main-station" || !canViewStationNotifications.value) return;
  notificationDrawerVisible.value = true;
}
let unreadPollingTimer: ReturnType<typeof setInterval> | undefined;
let unreadLoading = false;
let unreadRefreshPending = false;
let unreadPollingActive = true;
const perStore = usePermissionStore();
const menuStore = useMenuStore();
tags.value = menuStore.tags;
const noticeReady = ref(false);
let noticeTimer: ReturnType<typeof setTimeout> | undefined;
const noticeShow = computed(
  () =>
    noticeReady.value &&
    canViewStationNotifications.value &&
    !!bannerNotice.value,
);
let cachMenuTags: any = localStorage.getItem("menu-tags");
if (cachMenuTags) {
  menuStore.tags = JSON.parse(cachMenuTags);
  tags.value = menuStore.tags;
}
const enterprise = import.meta.env.VITE_APP_ENTERPRISE;
const userInfo: Ref = ref("");
const tenantName = ref("");
const loadTenantName = async () => {
  try {
    const { data: res } = await getUserTenantDept();
    const name = res?.result?.tenant_name;
    if (name) tenantName.value = name;
  } catch {}
};
async function loadBannerNotice() {
  try {
    const { data: response } = await getCustomerNotificationBanner();
    if (!unreadPollingActive || response.code !== 0) return;
    const banner = response.result || null;
    bannerNotice.value =
      banner && !dismissedBannerIds.has(String(banner.id)) ? banner : null;
  } catch {}
}
async function openBannerNoticeDetail() {
  const notice = bannerNotice.value;
  if (
    !canViewStationNotifications.value ||
    bannerDetailLoading.value ||
    !notice
  )
    return;
  bannerDetailLoading.value = true;
  try {
    await notificationDrawerRef.value?.openNoticeDetail({
      ...notice,
      version_code: null,
      version: null,
      read_at: null,
    } as CustomerNotification);
  } finally {
    bannerDetailLoading.value = false;
  }
}
function stopUnreadPollingIfUnconfigured(message?: string) {
  if (message !== "客户通知未配置") return;
  stopUnreadPolling();
  bannerNotice.value = null;
}
async function loadUnreadCount() {
  if (!unreadPollingActive || document.hidden) return;
  if (unreadLoading) {
    unreadRefreshPending = true;
    return;
  }
  unreadLoading = true;
  try {
    if (!canViewStationNotifications.value) return;
    const { data: response } = await getCustomerNotificationUnread();
    if (!unreadPollingActive) return;
    if (response.code !== 0) {
      stopUnreadPollingIfUnconfigured(response.err_msg);
      return;
    }
    unreadBySource.mainStation = Math.max(
      0,
      Number(response.result?.count) || 0,
    );
    if (unreadBySource.mainStation > 0) {
      await loadBannerNotice();
      if (!unreadPollingActive) return;
    } else {
      bannerNotice.value = null;
    }
  } catch (error: any) {
    stopUnreadPollingIfUnconfigured(
      error?.err_msg || error?.response?.data?.err_msg,
    );
  } finally {
    unreadLoading = false;
    if (unreadRefreshPending) {
      unreadRefreshPending = false;
      void loadUnreadCount();
    }
  }
}
function handleNotificationRead() {
  loadUnreadCount();
}
function handleUnreadVisibilityChange() {
  if (!document.hidden) loadUnreadCount();
}
function stopUnreadPolling() {
  unreadPollingActive = false;
  if (unreadPollingTimer) clearInterval(unreadPollingTimer);
  unreadPollingTimer = undefined;
  document.removeEventListener(
    "visibilitychange",
    handleUnreadVisibilityChange,
  );
}
let isLogout = false;
const contextmenu = reactive({
  show: false,
  x: 0,
  y: 0,
  isLeft: false,
  isRight: false,
  index: -1,
});
const breadcrumbList = ref<any[]>([]);
let previousTagsLength = ref(0);

const contextmenuStyle = computed(() => {
  return {
    left: contextmenu.x + "px",
    top: contextmenu.y + "px",
  };
});
const tagDisplayNames = computed(() => {
  const list = tags.value;
  const nameCount: Record<string, number> = {};
  for (const t of list) {
    const n = (t as any).name;
    nameCount[n] = (nameCount[n] || 0) + 1;
  }
  const result: Record<string, string> = {};
  for (const t of list) {
    const name = (t as any).name;
    if ((nameCount[name] || 0) <= 1) {
      result[(t as any).path] = name;
      continue;
    }
    const parentTitle = findParentTitle(menuStore.menus, (t as any).path);
    result[(t as any).path] = parentTitle ? parentTitle + "/" + name : name;
  }
  return result;
});

watch(menuStore.tags, (tags: any) => {
  if (isLogout) return;

  const newTagAdded = tags.length > previousTagsLength.value;
  previousTagsLength.value = tags.length;
  tags.value = tags;
  const itemIndex = tags.findIndex((e: any) => e.select);
  if (itemIndex != -1) {
    if (newTagAdded && tags.length > 0) {
      setTimeout(() => {
        scrollTags(itemIndex);
      }, 300);
    } else {
      scrollTags(itemIndex);
    }
  }

  if (tags.value.length == 0) {
    dashboardSelect.value = true;
    bus.emit("nav-path", "");
    router.push({
      path: "/",
      replace: true,
    });
    localStorage.removeItem("menu-tags");
    return;
  }
  localStorage.setItem("menu-tags", JSON.stringify(tags.value));
});
watch(
  () => route.path,
  (newPath) => {
    generateBreadcrumb(newPath);
  },
  { immediate: true },
);

const start = () => {
  if (hasUserInfo()) {
    userInfo.value = getLocalStoreUserInfo();
  }
  loadTenantName();
  loadUnreadCount();
};
const logout = () => {
  isLogout = true;
  stopUnreadPolling();
  menuStore.logoutTagHandler();
  delTokenUser();
  closeSSE();
  setTimeout(() => {
    isLogout = false;
  }, 1000);
  router.replace("/login");
};
const selectDashboardHandler = () => {
  router.push("/admin/dashboard");
  dashboardSelect.value = true;
  bus.emit("nav-path", "");
};
const handlerContextmenu = (index: number) => {
  if (tags.value.length == 1) return;

  const element: Element | null = document.getElementById(`tab-${index}`);
  if (!element) return;

  contextmenu.isLeft = false;
  contextmenu.isRight = false;
  for (let i = 0; i < tags.value.length; i++) {
    if (i < index) {
      contextmenu.isLeft = true;
    } else if (i > index) {
      contextmenu.isRight = true;
    }
  }

  const rect = element.getBoundingClientRect();
  const menuWidth = 140;
  const windowWidth = window.innerWidth;

  let x = rect.left;
  let y = rect.top + rect.height + 5;

  if (x + menuWidth > windowWidth) {
    x = windowWidth - menuWidth - 10;
  }

  contextmenu.x = x;
  contextmenu.y = y;
  contextmenu.index = index;
  contextmenu.show = true;
};
const handlerContextmenuCloseOther = () => {
  const item = tags.value[contextmenu.index];
  handlerSelect(item);
  const arr = tags.value.filter((e) => e != item);
  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    handlerRemoveTag(item);
  }
};
const handlerContextmenuCloseAll = () => {
  selectDashboardHandler();
  const arr = tags.value.filter(() => true);
  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    handlerRemoveTag(item);
  }
};
const handlerContextmenuCloseLeft = () => {
  let arr: any[] = [];
  for (let i = 0; i < tags.value.length; i++) {
    const element = tags.value[i];
    if (contextmenu.index == i) {
      break;
    }
    arr.push(element);
  }

  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    handlerRemoveTag(item);
  }
};
const handlerContextmenuCloseRight = () => {
  let arr: any[] = [];
  for (let i = 0; i < tags.value.length; i++) {
    const element = tags.value[i];
    if (i <= contextmenu.index) {
      continue;
    }
    arr.push(element);
  }

  for (let i = 0; i < arr.length; i++) {
    const item = arr[i];
    handlerRemoveTag(item);
  }
};
const scrollTags = (index: number) => {
  const tagElement: Element | null = document.querySelector(".tabs");
  if (!tagElement) return;

  const element: any = document.getElementById(`tab-${index}`);
  if (!element) return;

  const tagRect = tagElement.getBoundingClientRect();
  const elementRect = element.getBoundingClientRect();
  const elementLeftRelative = elementRect.left - tagRect.left;
  const elementRightRelative = elementLeftRelative + elementRect.width;
  if (elementLeftRelative < 0) {
    tagElement.scrollTo({
      left: element.offsetLeft - 20,
      behavior: "smooth",
    });
    return;
  }

  if (elementRightRelative > tagRect.width) {
    const overflowRight = elementRightRelative - tagRect.width;
    tagElement.scrollTo({
      left: tagElement.scrollLeft + overflowRight + 20,
      behavior: "smooth",
    });
  }
};

const findParentTitle = (menuList: any[], targetPath: string): string => {
  for (const menu of menuList) {
    if (menu.children && menu.children.length > 0) {
      for (const child of menu.children) {
        if (child.addr === targetPath) {
          return menu.short_name || menu.name;
        }
      }
      const result = findParentTitle(menu.children, targetPath);
      if (result) return result;
    }
  }
  return "";
};
const handlerSelect = (item: any) => {
  dashboardSelect.value = false;
  router.push(item.fullPath);
  bus.emit("nav-path", item.path);
  menuStore.selectTagHandler(
    item.path,
    item.fullPath,
    item.name,
    item.meta || null,
  );
};
const handlerRemoveTag = (item: any) => {
  const res = menuStore.removeTagHandler(item.path);
  if (!res) return;

  if (item.select) {
    bus.emit("nav-path", res.path);
  }

  router.push({
    path: res.fullPath,
    replace: true,
  });
};
const layoutClick = () => {
  if (contextmenu.show) {
    contextmenu.show = false;
  }
};

function generateBreadcrumb(path: string) {
  const menus = menuStore.menus;
  const findMenu = (
    menuList: any[],
    path: string,
    breadcrumb: any[] = [],
  ): any[] => {
    for (let i = 0; i < menuList.length; i++) {
      const menu = menuList[i];
      const newBreadcrumb = [
        ...breadcrumb,
        { name: menu.name, addr: menu.addr },
      ];

      if (menu.addr === path) {
        return newBreadcrumb;
      }

      if (menu.children && menu.children.length > 0) {
        const result = findMenu(menu.children, path, newBreadcrumb);
        if (result.length > 0) {
          return result;
        }
      }
    }
    return [];
  };
  const result = findMenu(menus, path);
  if (result.length > 0) {
    breadcrumbList.value = result;
    return;
  }
  breadcrumbList.value = [];
}

onMounted(() => {
  noticeTimer = setTimeout(() => {
    noticeReady.value = true;
  }, 1500);
  unreadPollingTimer = setInterval(loadUnreadCount, 60_000);
  document.addEventListener("visibilitychange", handleUnreadVisibilityChange);

  if (route.name == "dashboard") {
    menuStore.uncheckTagHandler();
    dashboardSelect.value = true;
  }

  const itemIndex = tags.value.findIndex((e: any) => e.select);
  if (itemIndex != -1) {
    setTimeout(() => {
      scrollTags(itemIndex);
    }, 500);
  }

  bus.on("uncheck-dashboard", (v: any) => {
    dashboardSelect.value = v;
  });
});

onUnmounted(() => {
  if (noticeTimer) clearTimeout(noticeTimer);
  stopUnreadPolling();
});

start();
</script>
<style lang="scss" scoped>
.layout {
  position: relative;
  width: 100vw;
  height: 100vh;
  background-color: white;
  overflow: hidden;

  .app-notice {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 0;
    overflow: hidden;
    pointer-events: none;
    background-color: var(--el-color-primary);
    color: #fff;
    transition: height 0.4s ease;

    &.is-visible {
      height: 40px;
      pointer-events: auto;
    }

    .app-notice-inner {
      height: 100%;
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 10px;
      padding: 0 20px;
      box-sizing: border-box;
    }

    .app-notice-icon {
      flex: none;
      color: #fff;
      font-size: 17px;
    }

    .app-notice-title {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      font-size: 13px;
      font-weight: 500;
    }

    .app-notice-time {
      flex: none;
      padding: 1px 8px;
      border-radius: 999px;
      background: rgba(255, 255, 255, 0.18);
      color: rgba(255, 255, 255, 0.92);
      font-size: 11px;
      line-height: 1.5;
    }

    .app-notice-link {
      flex: none;
      padding: 2px 0;
      border: 0;
      background: transparent;
      color: inherit;
      font-size: 13px;
      font-weight: 600;
      text-decoration: underline;
      text-underline-offset: 3px;
      cursor: pointer;
      &:hover {
        opacity: 0.8;
      }
      &:focus-visible {
        outline: 2px solid currentColor;
        outline-offset: 2px;
      }
      &:disabled {
        opacity: 0.7;
        cursor: wait;
      }
    }

    .app-notice-close {
      flex: none;
      margin-left: 6px;
      padding: 2px 10px;
      border: 1px solid rgba(255, 255, 255, 0.55);
      border-radius: 999px;
      background: transparent;
      color: inherit;
      font-size: 12px;
      line-height: 1.5;
      cursor: pointer;
      transition: background-color 0.2s ease;
      &:hover {
        background: rgba(255, 255, 255, 0.16);
      }
      &:focus-visible {
        outline: 2px solid currentColor;
        outline-offset: 2px;
      }
    }
  }

  .notice-remote-login {
    height: 40px;
    background-color: rgb(233, 41, 16);
    display: flex;
    justify-content: center;
    align-items: center;
    color: white;
    position: relative;

    & h5 {
      font-size: 18px;
    }

    & .login-addr {
      margin-right: 20px;
    }

    & .login-ip {
      margin-left: 20px;
    }

    & .out {
      position: absolute;
      right: 15px;
    }
  }

  .layout-container {
    position: absolute;
    top: 0;
    transition: top 0.4s ease;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;

    & .layout-main {
      flex: 1;
      min-width: 600px;
      display: flex;
      flex-direction: column;
      background-color: var(--layout-main-bg-color);

      .navbar-container {
        height: 60px;
        display: flex;
        align-items: center;
        padding: 0 20px;
        padding-left: 10px;
        background-color: #fff;

        .system-title {
          flex: 1;
          font-weight: 500;
          font-size: 25px;
        }
        .right-info {
          display: flex;
          align-items: center;
          column-gap: 20px;

          .active {
            display: flex;
            align-items: center;
            column-gap: 15px;

            .notification-trigger {
              width: 36px;
              height: 36px;
              display: flex;
              align-items: center;
              justify-content: center;
              padding: 0;
              border: 0;
              border-radius: 9px;
              background: transparent;
              cursor: pointer;

              .f-svg-icon {
                transition: transform 0.2s ease;
              }
              &:hover .f-svg-icon {
                transform: rotate(-8deg);
              }
              &:focus-visible {
                outline: 2px solid var(--el-color-primary);
                outline-offset: 2px;
              }
            }
          }

          .user-info {
            display: flex;
            align-items: center;
            cursor: pointer;
            user-select: none;

            .avatar {
              width: 30px;
              height: 30px;
              border-radius: 50%;
              margin-right: 10px;
            }
            .nickname {
              font-size: 14px;
              font-weight: 500;
              margin-right: 5px;
            }

            .user-meta {
              display: flex;
              flex-direction: column;
              line-height: 1.2;

              .user-meta-top {
                display: flex;
                align-items: center;
              }

              .tenant-name {
                margin-top: 2px;
                font-size: 12px;
                color: #909399;
              }
            }
          }
        }
      }

      & .tabs-container {
        position: relative;
        padding: 0 10px;
        display: flex;
        align-items: center;
        height: 45px;
        box-sizing: border-box;
        background-color: #fff;
        overflow: hidden;

        &::after {
          content: "";
          position: absolute;
          left: 0;
          right: 0;
          top: 0;
          height: 1px;
          background-color: #eaeef5c7;
          transform: scaleY(0.7);
        }

        &::before {
          content: "";
          position: absolute;
          left: 0;
          right: 0;
          bottom: 0;
          height: 1px;
          background-color: #eaeef5de;
          transform: scaleY(0.7);
        }

        & .left-box {
          margin-right: 10px;
          position: relative;
          max-width: 200px;
          height: 33px;
          box-sizing: border-box;
          display: flex;
          white-space: nowrap;
          overflow-x: scroll;
          column-gap: 15px;
          display: flex;
          align-items: center;

          & .tag {
            margin-right: 0 !important;
          }
        }

        & .line {
          width: 0px;
          background-color: #eaeef5;
          margin: 5px 0;
          margin-right: 2px;
          position: relative;

          &::after {
            content: "";
            position: absolute;
            right: 0;
            top: -3px;
            bottom: -3px;
            width: 10px;
            box-shadow: 6px 0 10px 5px #fff;
            z-index: 11;
          }
        }

        & .content-box {
          flex: 1;
          position: relative;
          height: 100%;

          & .tabs {
            position: absolute;
            inset: 0;
            box-sizing: border-box;
            display: flex;
            align-items: center;
            white-space: nowrap;
            overflow-x: scroll;
            padding-right: 10px;
            padding-left: 8px;
          }
        }

        & .tag {
          position: relative;
          padding-left: 10px;
          padding-right: 20px;
          user-select: none;
          cursor: pointer;
          position: relative;
          background-color: #f5f7fa;
          border-color: #e5e5eb;
          color: #717377;
          height: 30px;
          font-size: 13px;
          display: flex;
          align-items: center;
          transition: all 0.2s;
          margin-right: 7px;
          border-radius: 6px;
          background-color: #fff;

          &:hover {
            color: var(--el-color-primary);
            border-color: var(--el-color-primary);
            transition: all 0.3s;

            .icon {
              opacity: 1 !important;
              transition: all 0.2s;
              color: var(--el-color-primary) !important;
              z-index: 10;
            }
          }

          .tag-box {
            display: flex;
            align-items: center;
            z-index: 10;

            .icon {
              position: absolute;
              top: 50%;
              right: 4px;
              transform: translateY(-50%);
              opacity: 0;
            }

            .label {
              margin-left: 5px;
            }

            .meta-icon {
              width: 14px;
            }
          }
        }

        .tag-active {
          border-color: var(--el-color-primary);
          color: var(--el-color-primary);
          position: relative;
          z-index: 1;
          background-color: transparent;

          &::after {
            content: "";
            position: absolute;
            inset: 0;
            background-color: var(--el-color-primary);
            opacity: 0.09;
          }
        }
      }

      & .left-box::-webkit-scrollbar {
        width: 3px !important;
        height: 3px;
        display: none;
      }

      & .tabs::-webkit-scrollbar {
        width: 3px !important;
        height: 3px;
        display: none;
      }

      & ._page_container {
        flex: 1;
        min-height: 0;
        background-color: var(--layout-main-bg-color);
        position: relative;
        z-index: 10;
        overflow: hidden;
      }
    }
  }

  .contextmenu-container {
    position: fixed;
    left: 300px;
    top: 200px;
    padding: 10px 0;
    background-color: white;
    z-index: 10;
    display: flex;
    flex-direction: column;
    border-radius: 14px;
    box-shadow:
      0px 16px 32px 0px rgba(27, 36, 44, 0.06),
      0px 0px 0px 1px rgba(27, 36, 44, 0.04);
    animation: show-contextmenu-container 0.3s ease-in-out forwards;
    opacity: 0;
    transform: translateY(10px);

    .content {
      padding: 0 10px;
      display: flex;
      flex-direction: column;
      row-gap: 2px;

      .item {
        display: flex;
        justify-content: center;
        padding: 8px 15px;
        border-radius: 6px;
        font-weight: 500;
        cursor: pointer;
        user-select: none;

        .label {
          font-size: 14px;
          color: #272e35;
        }

        &:hover {
          background-color: var(--el-color-primary-light-9);
          .label {
            color: var(--el-color-primary);
          }
        }
        &:active {
          background-color: var(--el-color-primary-light-9);
        }
      }
    }
    .footer {
      margin-top: 10px;

      .item {
        display: flex;
        justify-content: center;
        padding: 8px 30px;
        font-weight: 500;
        cursor: pointer;
        user-select: none;
        border-top: 1px solid #e9ecef;

        .label {
          font-size: 14px;
          color: #272e35;
        }
      }
    }
  }

  @keyframes show-contextmenu-container {
    0% {
      opacity: 0;
      transform: translateY(10px);
    }
    100% {
      opacity: 1;
      transform: translateY(0);
    }
  }
}
:global(.notification-center-menu.el-popper) {
  min-width: 300px;
  border: 0;
  border-radius: 14px;
  box-shadow: 0 12px 32px rgba(22, 47, 79, 0.14);
}
:global(.notification-center-menu .el-popper__arrow) {
  display: none;
}
:global(.notification-center-menu .el-dropdown-menu) {
  padding: 8px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
:global(.notification-center-menu .el-dropdown-menu__item) {
  min-height: 62px;
  margin: 2px 0;
  padding: 8px 10px;
  border-radius: 9px;
  transition: background-color 0.2s;
}
:global(
  .notification-center-menu .el-dropdown-menu__item:not(.is-disabled):hover
),
:global(
  .notification-center-menu .el-dropdown-menu__item:not(.is-disabled):focus
) {
  background: var(--el-color-primary-light-9);
  color: var(--el-text-color-primary);
}
:global(
  .notification-center-menu
    .el-dropdown-menu__item:hover
    .notification-menu-meta
    .el-icon
),
:global(
  .notification-center-menu
    .el-dropdown-menu__item:focus
    .notification-menu-meta
    .el-icon
) {
  transform: translateX(3px);
  color: var(--el-color-primary);
}
.notification-menu-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px 12px;
  margin-bottom: 4px;

  .notification-menu-heading {
    color: var(--el-text-color-primary);
    font-size: 15px;
    font-weight: 650;
  }
  .notification-menu-summary {
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 600;
  }
}
.notification-menu-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 11px;

  .notification-menu-icon {
    width: 34px;
    height: 34px;
    flex: none;
    display: grid;
    place-items: center;
    color: var(--el-color-primary);
    font-size: 21px;
  }
  .notification-menu-copy {
    min-width: 0;
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 4px;
    line-height: 1.3;
    strong {
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 600;
    }
    small {
      overflow: hidden;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
  .notification-menu-meta {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 9px;
    color: var(--el-text-color-placeholder);
    font-size: 13px;

    .notification-menu-count {
      min-width: 20px;
      padding: 2px 7px;
      border-radius: 999px;
      background: var(--el-color-danger);
      color: #fff;
      font-size: 11px;
      font-weight: 650;
      line-height: 1.4;
      text-align: center;
    }
    .el-icon {
      transition:
        transform 0.2s,
        color 0.2s;
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  .app-notice,
  .layout-container {
    transition: none;
  }
  .notification-trigger .f-svg-icon,
  .notification-menu-meta .el-icon {
    transition: none;
  }
  .notification-trigger:hover .f-svg-icon,
  :global(
    .notification-center-menu
      .el-dropdown-menu__item:hover
      .notification-menu-meta
      .el-icon
  ) {
    transform: none;
  }
}
</style>
