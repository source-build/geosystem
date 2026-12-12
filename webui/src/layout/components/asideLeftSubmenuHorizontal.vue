<template>
  <div class="aside-left-submenu-horizontal">
    <div class="main-container">
      <div class="submenu-nav">
        <div class="header animation-show">
          <div class="box" :class="{ 'box-collapse': isCollapse }">
            <img class="logo" src="/logo.png" />
          </div>
        </div>
        <div class="menus animation-show hide-scrollbar">
          <div
            class="nav-container"
            :style="{ '--total-items': firstLevelMenus.length }"
          >
            <div class="nav-items">
              <div
                v-for="(item, index) in firstLevelMenus"
                class="nav-item"
                :class="{ active: selectedIndex === index }"
                @click="selectItem(index)"
              >
                <div class="box">
                  <div class="icon-box">
                    <f-svg-icon
                      :name="item.icon"
                      size="18px"
                      :color="
                        selectedIndex === index
                          ? 'var(--main-color)'
                          : '#c7c7c7'
                      "
                      class="icon"
                    />
                  </div>
                  <span class="label">{{ item.short_name || item.name }} </span>
                </div>
              </div>
            </div>
            <div class="glider-container">
              <div
                class="glider"
                :style="{ transform: `translateY(${selectedIndex * 100}%)` }"
              ></div>
            </div>
          </div>
        </div>
        <div class="h-[1px]"></div>
      </div>
      <el-aside
        :width="selectedIndex < 0 ? '0px' : isCollapse ? '60px' : '180px'"
        class="aside"
      >
        <div class="aside-header">
          <div class="box" :class="{ 'box-collapse': isCollapse }">
            <div v-show="!isElementCollapse" class="animation-show">
              <img class="logo" src="/logo-text.svg" />
            </div>
          </div>
        </div>
        <div class="aside-menu-box">
          <el-menu
            class="aside-menu"
            router
            :default-active="defaultSelectPath"
            :collapse-transition="false"
            :collapse="isElementCollapse"
            @select="menuSelectHandler"
            :style="isElementCollapse ? '' : 'width:100%'"
          >
            <fit-menu-item
              :data="currentSubMenus"
              :currentSelectPath="currentSelectPath"
              :isCollapse="isElementCollapse"
              activeStyleMode="linear-gradient"
            />
          </el-menu>
        </div>
        <div class="aside-footer animation-show">
          <div
            class="footer-box"
            :class="{ 'footer-box-collapse': isElementCollapse }"
            @click="jumpToAccount"
          >
            <div class="avatar">
              <svg
                viewBox="0 0 24 24"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  d="M6.5 3L3 8.5l9 12.5 9-12.5L17.5 3H6.5z"
                  stroke="currentColor"
                  stroke-width="1.2"
                  stroke-linejoin="round"
                  fill="none"
                />
                <path d="M3 8.5h18" stroke="currentColor" stroke-width="1.2" />
                <path
                  d="M8.5 3l-2 5.5L12 21M15.5 3l2 5.5L12 21"
                  stroke="currentColor"
                  stroke-width="1.2"
                  stroke-linejoin="round"
                />
              </svg>
            </div>
            <div class="user-info" v-show="!isElementCollapse">
              <div class="info-row">
                <span class="username">蓝鲸会员</span>
                <span class="flex-1"></span>
                <span class="icon-refresh" @click.stop="refreshAccountBalance">
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  >
                    <polyline points="23 4 23 10 17 10" />
                    <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
                  </svg>
                </span>
                <span class="icon-arrow"></span>
              </div>
              <div class="balance-row">
                <span class="balance-label">算力</span>
                <span class="balance-value"
                  ><count-to
                    :startVal="prevBalanceValue"
                    :endVal="balanceDisplay.value"
                    :duration="800"
                    :decimals="balanceDisplay.decimals"
                  />{{ balanceDisplay.suffix }}</span
                >
              </div>
            </div>
          </div>
        </div>
        <div
          class="switch-open animation-show"
          :style="`left:${isCollapse ? 90 : 235}px`"
          :class="{ show: isCollapse }"
          @click="onIsCollapseChang"
          v-if="selectedIndex >= 0"
        >
          <svg
            :style="`transform:rotate(${isCollapse ? 180 : 0}deg);`"
            viewBox="0 0 16 16"
            fill="currentColor"
            xmlns="http://www.w3.org/2000/svg"
            focusable="false"
            aria-hidden="true"
            class=""
          >
            <path
              fill-rule="evenodd"
              clip-rule="evenodd"
              d="M7.31 8l2.97-2.97a.75.75 0 10-1.06-1.06l-3.5 3.5a.75.75 0 000 1.06l3.5 3.5a.75.75 0 101.06-1.06L7.31 8z"
              fill="currentColor"
            ></path>
          </svg>
        </div>
      </el-aside>
    </div>
  </div>
</template>
<script setup lang="ts">
import { useMenuStore } from "@/store/menu";
import { CountTo } from "vue3-count-to";
import {
  getTenantAccountInfo,
  getTenantUserAccountInfo,
} from "@/api/tenantAccount";
import bus from "@/utils/bus";
import { getAccountBalanceType } from "@/utils/auth";

const route = useRoute();
const router = useRouter();
const menuStore = useMenuStore();
const defaultSelectPath = ref<string>("");
const currentSelectPath = ref<string>("");
const menus = ref(menuStore.menus);
const isCollapse = ref<boolean>(false);
const isElementCollapse = ref<boolean>(false);
const cacheCollapseStatus = window.localStorage.getItem("NAV_STATUS");
isCollapse.value = cacheCollapseStatus == "true";
isElementCollapse.value = isCollapse.value;
const selectedIndex = ref(0);
const accountBalance = ref(0);
const prevBalanceValue = ref(0);

const balanceDisplay = computed(() => {
  const val = accountBalance.value;
  if (val >= 10000) {
    return {
      value: Math.floor((val / 10000) * 10) / 10,
      decimals: 1,
      suffix: "万",
    };
  }
  return { value: val, decimals: 0, suffix: "" };
});

watch(accountBalance, (newVal, oldVal) => {
  prevBalanceValue.value =
    oldVal >= 10000 ? Math.floor((oldVal / 10000) * 10) / 10 : oldVal;
});
let lastFetchTime = 0;

const firstLevelMenus = computed(() => {
  const menuItems = menus.value.filter(
    (item: any) => item.parent_id === 0 && item.show == 1,
  );
  return menuItems.map((item: any) => ({
    ...item,
    name: item.name.length === 4 ? item.name.substring(0, 2) : item.name,
  }));
});
const currentSubMenus = computed(() => {
  if (firstLevelMenus.value.length === 0 || selectedIndex.value < 0) return [];
  const selectedMenu = firstLevelMenus.value[selectedIndex.value];
  return selectedMenu.children || [];
});

const selectItem = (index: number) => {
  bus.emit("uncheck-dashboard", false);
  selectedIndex.value = index;
  if (currentSubMenus.value.length > 0) {
    const resp = currentSubMenus.value.filter((e: any) => e.show != 2);
    if (resp.length) {
      const firstAccessibleMenu = findFirstAccessibleMenu(resp[0]);
      if (firstAccessibleMenu && firstAccessibleMenu.addr) {
        currentSelectPath.value = firstAccessibleMenu.addr;
        defaultSelectPath.value = firstAccessibleMenu.addr;
        window.localStorage.setItem("NAV_PATH", firstAccessibleMenu.addr);
        scrollToSelectedItem();
        router.push(firstAccessibleMenu.addr);
      }
    }
  }
};
const findFirstAccessibleMenu = (menu: any): any => {
  if (menu.addr) {
    return menu;
  }
  if (menu.children && menu.children.length > 0) {
    return findFirstAccessibleMenu(menu.children[0]);
  }
  return null;
};
const scrollToSelectedItem = () => {
  nextTick(() => {
    const menusContainer = document.querySelector(".menus");
    const activeItem = document.querySelector(".nav-item.active");

    if (menusContainer && activeItem) {
      const containerRect = menusContainer.getBoundingClientRect();
      const itemRect = activeItem.getBoundingClientRect();
      if (
        itemRect.top < containerRect.top ||
        itemRect.bottom > containerRect.bottom
      ) {
        activeItem.scrollIntoView({
          behavior: "smooth",
          block: "center",
        });
      }
    }
  });
};

watch(
  () => menuStore.menus,
  (newMenus) => {
    menus.value = newMenus;
    if (selectedIndex.value >= firstLevelMenus.value.length) {
      selectedIndex.value = 0;
    }
    pathIndexMap.clear();
  },
  { deep: true },
);
watch(route, (v: any) => {
  currentSelectPath.value = v.path;
  const matchedMenuAddr = findMatchingMenuAddr(v.path);
  defaultSelectPath.value = matchedMenuAddr;
  window.localStorage.setItem("NAV_PATH", matchedMenuAddr);
  updateSelectedIndexByPath(v.path);
  scrollToSelectedItem();
});
watch(selectedIndex, () => {
  scrollToSelectedItem();
});

const onIsCollapseChang = () => {
  const val = !isCollapse.value;
  if (val) {
    isElementCollapse.value = val;
    nextTick(() => {
      isCollapse.value = val;
    });
  } else {
    isCollapse.value = val;
    nextTick(() => {
      setTimeout(() => {
        isElementCollapse.value = val;
      }, 200);
    });
  }

  window.localStorage.setItem("NAV_STATUS", val.toString());
};
const menuSelectHandler = (v: any, indexPath: any, item: any) => {
  bus.emit("uncheck-dashboard", false);
  window.localStorage.setItem("NAV_PATH", v);
  currentSelectPath.value = v;
};
const jumpToAccount = () => {
  router.push(
    getAccountBalanceType() === "tenant"
      ? "/admin/enterprise/account"
      : "/biz/user/accountInfo",
  );
};

function run() {
  if (route.name == "dashboard") {
    defaultSelectPath.value = "";
    currentSelectPath.value = "";
    selectedIndex.value = -2;
    return;
  }

  let pathToMatch = "";
  if (route.fullPath != "/") {
    pathToMatch = route.fullPath;
  } else {
    pathToMatch = window.localStorage.getItem("NAV_PATH") || "";
  }

  if (pathToMatch) {
    currentSelectPath.value = pathToMatch;
    const matchedMenuAddr = findMatchingMenuAddr(pathToMatch);
    defaultSelectPath.value = matchedMenuAddr;
    updateSelectedIndexByPath(pathToMatch);
    scrollToSelectedItem();
  }
}
const pathIndexMap = new Map<string, number>();

function isPathMatch(menuAddr: string, currentPath: string): boolean {
  if (!menuAddr) return false;

  const cleanPath = currentPath.split("?")[0].split("#")[0];
  const cleanMenuAddr = menuAddr.split("?")[0].split("#")[0];

  if (cleanMenuAddr === cleanPath) {
    return true;
  }

  if (cleanPath.startsWith(cleanMenuAddr + "/")) {
    return true;
  }

  return false;
}

function findMatchingMenuAddr(path: string): string {
  let bestMatchAddr = "";
  let bestMatchLength = 0;

  for (let i = 0; i < firstLevelMenus.value.length; i++) {
    const menu = firstLevelMenus.value[i];

    const queue: any[] = [menu];
    while (queue.length > 0) {
      const currentMenu = queue.shift()!;

      if (isPathMatch(currentMenu.addr, path)) {
        const menuAddrLength = currentMenu.addr.length;

        if (menuAddrLength > bestMatchLength) {
          bestMatchAddr = currentMenu.addr;
          bestMatchLength = menuAddrLength;
        }
      }

      if (currentMenu.children && currentMenu.children.length > 0) {
        queue.push(...currentMenu.children);
      }
    }
  }

  return bestMatchAddr || path;
}

function updateSelectedIndexByPath(path: string) {
  if (pathIndexMap.has(path)) {
    selectedIndex.value = pathIndexMap.get(path)!;
    return;
  }

  let bestMatchIndex = -2;
  let bestMatchLength = 0;

  for (let i = 0; i < firstLevelMenus.value.length; i++) {
    const menu = firstLevelMenus.value[i];
    const queue: any[] = [menu];
    while (queue.length > 0) {
      const currentMenu = queue.shift()!;
      if (isPathMatch(currentMenu.addr, path)) {
        const menuAddrLength = currentMenu.addr.length;
        if (menuAddrLength > bestMatchLength) {
          bestMatchIndex = i;
          bestMatchLength = menuAddrLength;
        }
      }
      if (currentMenu.children && currentMenu.children.length > 0) {
        queue.push(...currentMenu.children);
      }
    }
  }

  selectedIndex.value = bestMatchIndex;
  pathIndexMap.set(path, bestMatchIndex);
}
function onListen() {
  bus.on("nav-path", (v: any) => {
    if (v == "") {
      defaultSelectPath.value = "";
      currentSelectPath.value = "";
      selectedIndex.value = -2;
      return;
    }
    const matchedMenuAddr = findMatchingMenuAddr(v);
    defaultSelectPath.value = matchedMenuAddr;
    currentSelectPath.value = v;
    window.localStorage.setItem("NAV_PATH", matchedMenuAddr);
    updateSelectedIndexByPath(v);
    scrollToSelectedItem();
  });
  bus.on("refresh-account-balance", forceRefreshAccountBalance);
}
function onUnListen() {
  bus.off("nav-path");
  bus.off("refresh-account-balance", forceRefreshAccountBalance);
}

async function refreshAccountBalance() {
  if (getAccountBalanceType() === "tenant") {
    await fetchTenantAccountBalance();
  } else {
    await fetchTenantUserAccountBalance();
  }
}

async function forceRefreshAccountBalance() {
  lastFetchTime = 0;
  await refreshAccountBalance();
}

async function fetchTenantAccountBalance() {
  const now = Date.now();
  const diff = now - lastFetchTime;
  if (diff < 10000) {
    const remain = Math.ceil((10000 - diff) / 1000);
    showToastFail(`${remain}秒后可刷新`);
    return;
  }
  lastFetchTime = now;
  try {
    const { data: response } = await getTenantAccountInfo();
    if (response?.result?.balance !== undefined) {
      accountBalance.value = parseFloat(response.result.balance) || 0;
    }
  } catch {}
}

async function fetchTenantUserAccountBalance() {
  const now = Date.now();
  const diff = now - lastFetchTime;
  if (diff < 10000) {
    const remain = Math.ceil((10000 - diff) / 1000);
    showToastFail(`${remain}秒后可刷新`);
    return;
  }
  lastFetchTime = now;
  try {
    const { data: response } = await getTenantUserAccountInfo();
    if (response?.result?.balance !== undefined) {
      accountBalance.value = parseFloat(response.result.balance) || 0;
    }
  } catch {}
}

onMounted(() => {
  onListen();
  refreshAccountBalance();
});
onUnmounted(() => {
  onUnListen();
});

run();
</script>
<style lang="scss" scoped>
:deep(.el-sub-menu__title) {
  transition: all 0.2s !important;
}

.aside-left-submenu-horizontal {
  display: flex;
  padding: 6px 4px 6px 6px;

  .main-container {
    display: flex;
    flex: 1;
    border-radius: 18px;
    overflow: hidden;
  }

  .submenu-nav {
    background-color: var(--layout-container-bg-color);
    border-right: 1px solid #1d2432;
    display: flex;
    flex-direction: column;

    .header {
      position: relative;
      display: flex;
      justify-content: center;
      align-items: center;
      transition: all 0.2s;
      height: 70px;
      overflow: hidden;

      .box {
        display: flex;
        align-items: center;
        transition: all 0.2s;

        .logo {
          width: 40px;
          transition: all 0.5s;
        }
      }

      .box-collapse {
        .logo {
          width: 30px;
          transition: all 0.2s;
        }
      }
    }

    .menus {
      flex: 1;
      min-height: 0;
      overflow-y: auto;
      overflow-x: hidden;
      border-left: 1px solid #1d2432;

      .nav-container {
        --main-color: #f7e479;
        --main-color-opacity: #f7e4791c;
        display: flex;
        flex-direction: column;
        position: relative;

        .nav-items {
          position: relative;
          z-index: 1;
        }

        .nav-item {
          cursor: pointer;
          padding: 1rem;
          position: relative;
          color: #c7c7c7;
          transition: all 0.3s ease-in-out;

          .box {
            display: flex;
            flex-direction: column;
            align-items: center;
            padding: 0 5px;

            .icon-box {
              .icon {
                margin-bottom: 6px;
                transition: all 0.2s ease-in-out;
              }
            }

            .label {
              font-size: 12px;
              white-space: nowrap;
              transition: all 0.2s ease-in-out;
            }
          }

          &:hover {
            .icon {
              transform: scale(1.13);
            }
          }

          &.active {
            color: var(--main-color);

            &:hover {
              .icon {
                transform: scale(1);
              }
            }
          }
        }

        .glider-container {
          position: absolute;
          left: 0;
          top: 0;
          bottom: 0;
          background: linear-gradient(
            0deg,
            rgba(0, 0, 0, 0) 0%,
            rgba(27, 27, 27, 1) 50%,
            rgba(0, 0, 0, 0) 100%
          );
          width: 1px;
          z-index: 0;
        }

        .glider {
          position: relative;
          height: calc(100% / var(--total-items, 3));
          width: 100%;
          background: linear-gradient(
            0deg,
            rgba(0, 0, 0, 0) 0%,
            var(--main-color) 50%,
            rgba(0, 0, 0, 0) 100%
          );
          transition: transform 0.5s ease;

          &::before {
            content: "";
            position: absolute;
            height: 60%;
            width: 300%;
            top: 50%;
            transform: translateY(-50%);
            background: var(--main-color);
            filter: blur(10px);
          }

          &::after {
            content: "";
            position: absolute;
            left: 0;
            height: 100%;
            width: 150px;
            background: linear-gradient(
              90deg,
              var(--main-color-opacity) 0%,
              rgba(0, 0, 0, 0) 40%
            );
          }
        }
      }
    }
  }
}

.aside {
  height: 100%;
  position: relative;
  display: flex;
  flex-direction: column;
  transition: width 0.5s;
  overflow-x: hidden;
  background-color: var(--layout-container-bg-color);
  z-index: 2;
  box-shadow: 0 3px 10px 0 rgba(0, 0, 0, 0.06);
  box-sizing: border-box;

  &:hover .switch-open {
    display: block;
  }

  .aside-header {
    position: relative;
    display: flex;
    justify-content: center;
    align-items: center;
    transition: all 0.2s;
    height: 70px;
    overflow: hidden;

    .box {
      display: flex;
      align-items: center;
      position: absolute;
      top: 50%;
      left: 20px;
      transform: translateY(-50%);
      transition: all 0.2s;

      .logo {
        width: 80%;
        transition: all 0.5s;
      }

      span {
        font-size: 26px;
        white-space: nowrap;
        font-weight: 700;
        transition: all 0.2s;
        color: #dedede;
      }
    }

    .box-collapse {
      .logo {
        width: 20px;
        transition: all 0.2s;
      }
    }
  }
}

.aside-menu-box {
  flex: 1;
  min-height: 0;
  display: flex;
  justify-content: center;
  box-sizing: border-box;

  .aside-menu {
    width: 100%;
    height: 100%;
    transition: all 0.2s;
    overflow-x: hidden;
    overflow-y: auto;
    box-sizing: border-box;
  }
}

.aside-footer {
  box-sizing: border-box;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  height: 80px;
  position: relative;
  padding: 0 12px;

  &::before {
    content: "";
    position: absolute;
    top: 0;
    left: 12px;
    right: 12px;
    height: 1px;
    background: linear-gradient(
      90deg,
      transparent 0%,
      rgba(255, 255, 255, 0.08) 50%,
      transparent 100%
    );
  }

  .footer-box {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 8px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.03);
    transition: all 0.2s ease;
    overflow: hidden;

    &:hover {
      background: rgba(255, 255, 255, 0.06);
    }

    .avatar {
      flex-shrink: 0;
      width: 34px;
      height: 34px;
      border-radius: 50%;
      background: rgba(255, 255, 255, 0.06);
      display: flex;
      align-items: center;
      justify-content: center;
      color: rgba(255, 255, 255, 0.55);
      transition:
        color 0.3s,
        background 0.3s;

      svg {
        width: 22px;
        height: 22px;
      }
    }

    &:hover .avatar {
      color: rgba(255, 255, 255, 0.85);
      background: rgba(255, 255, 255, 0.1);
    }

    .user-info {
      display: flex;
      flex-direction: column;
      margin-left: 10px;
      min-width: 0;
      flex: 1;

      .info-row {
        display: flex;
        align-items: center;
        gap: 4px;

        .username {
          font-size: 13px;
          color: #e0e0e0;
          font-weight: 500;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
          line-height: 1.3;
        }

        .icon-refresh {
          flex-shrink: 0;
          width: 14px;
          height: 14px;
          display: flex;
          align-items: center;
          justify-content: center;
          color: rgba(255, 255, 255, 0.25);
          cursor: pointer;
          transition:
            color 0.2s,
            transform 0.3s;

          svg {
            width: 12px;
            height: 12px;
          }

          &:hover {
            color: rgba(255, 255, 255, 0.6);
            transform: rotate(90deg);
          }
        }

        .icon-arrow {
          flex-shrink: 0;
          width: 14px;
          height: 14px;
          position: relative;

          &::after {
            content: "";
            position: absolute;
            top: 50%;
            left: 4px;
            width: 5px;
            height: 5px;
            border-right: 1.5px solid rgba(255, 255, 255, 0.25);
            border-bottom: 1.5px solid rgba(255, 255, 255, 0.25);
            transform: translateY(-60%) rotate(-45deg);
          }
        }
      }

      .balance-row {
        display: flex;
        align-items: baseline;
        gap: 6px;
        margin-top: 3px;

        .balance-label {
          font-size: 11px;
          color: rgba(255, 255, 255, 0.35);
          white-space: nowrap;
        }

        .balance-value {
          font-size: 12px;
          color: #f7e479;
          font-weight: 600;
          white-space: nowrap;
          font-variant-numeric: tabular-nums;
          display: flex;
          align-items: center;
        }
      }
    }
  }

  .footer-box-collapse {
    justify-content: center;
    padding: 8px;
  }
}

.switch-open {
  display: none;
  position: fixed;
  top: 23px;
  width: 25px;
  height: 25px;
  padding: 2px;
  background-color: #fff;
  color: var(--el-color-primary);
  border-radius: 50%;
  box-shadow:
    0 4px 8px rgba(32, 45, 64, 0.05),
    0 1px 4px rgba(32, 45, 64, 0.08);
  cursor: pointer;
  box-sizing: border-box;
  transition: all 0.5s;
  z-index: 100;

  &.show {
    display: flex !important;
  }
}

.aside-menu::-webkit-scrollbar {
  width: 0;
}
</style>
