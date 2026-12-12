<template>
  <div class="media-favorite-page vertical-layout">
    <div class="favorite-layout">
      <aside class="favorite-aside">
        <div class="aside-head">
          <h5 class="aside-title">收藏分组</h5>
          <el-button
            type="primary"
            size="small"
            icon="Plus"
            @click="openGroupDialog()"
            >新增分组</el-button
          >
        </div>
        <div v-loading="groupLoading" class="aside-list">
          <div
            class="group-item"
            :class="{ 'is-active': selectedGroupId === 'all' }"
            @click="selectGroup('all')"
          >
            <el-icon class="group-item-icon">
              <Collection />
            </el-icon>
            <span class="group-item-name">全部收藏</span>
            <span class="group-item-count">{{ totalAllCount }}</span>
          </div>
          <div
            v-for="g in groupList"
            :key="g.id"
            class="group-item"
            :class="{ 'is-active': selectedGroupId === g.id }"
            @click="selectGroup(g.id)"
          >
            <el-icon class="group-item-icon">
              <FolderOpened />
            </el-icon>
            <span class="group-item-name" :title="g.name">{{ g.name }}</span>
            <span class="group-item-count">{{ g.favorite_count ?? 0 }}</span>
            <span class="group-item-actions" @click.stop>
              <el-icon
                class="group-action"
                title="编辑"
                @click="openGroupDialog(g)"
              >
                <Edit />
              </el-icon>
              <el-icon
                class="group-action danger"
                title="删除分组"
                @click="handleDeleteGroup(g)"
              >
                <Delete />
              </el-icon>
            </span>
          </div>
          <el-empty
            v-if="!groupLoading && !groupList.length"
            description="暂无分组，点击右上角新增"
            :image-size="56"
          />
        </div>
      </aside>

      <section class="favorite-main">
        <div class="main-head">
          <div class="main-head-left">
            <h5 class="main-title">{{ currentGroupName }}</h5>
            <span class="main-subtitle"
              >共 <strong>{{ favoriteTotal }}</strong> 个收藏</span
            >
          </div>
          <div class="main-head-right">
            <el-input
              v-model="favoriteQuery.name"
              size="small"
              placeholder="搜索媒体名称"
              clearable
              style="width: 200px"
              @clear="handleFavoriteSearch"
              @keyup.enter.native="handleFavoriteSearch"
            >
              <template #prefix>
                <el-icon>
                  <Search />
                </el-icon>
              </template>
            </el-input>
            <el-button
              icon="RefreshRight"
              circle
              size="small"
              @click="loadFavorites"
            />
          </div>
        </div>

        <div v-loading="favoriteLoading" class="favorite-grid">
          <div v-for="f in favoriteList" :key="f.id" class="fav-card">
            <div class="fav-card-head">
              <div class="fav-card-logo">
                <img
                  v-if="f.media_logo_url"
                  :src="f.media_logo_url"
                  :alt="f.media_name"
                />
                <span v-else>{{
                  (f.media_name || "媒").trim().slice(0, 1).toUpperCase()
                }}</span>
              </div>
              <div class="fav-card-info">
                <el-link
                  v-if="f.media_site_url"
                  :href="f.media_site_url"
                  target="_blank"
                  type="primary"
                  underline="never"
                  class="link-sm"
                >
                  <span class="fav-card-name">{{
                    f.media_name || `媒体#${f.media_id}`
                  }}</span>
                </el-link>
                <span v-else class="fav-card-name">{{
                  f.media_name || `媒体#${f.media_id}`
                }}</span>
                <div class="fav-card-meta">
                  <span
                    >算力 <em>{{ f.media_power ?? 0 }}</em></span
                  >
                  <span
                    >出稿率
                    <em>{{
                      f.media_publish_rate != null
                        ? `${f.media_publish_rate}%`
                        : "-"
                    }}</em></span
                  >
                  <span
                    >预计发稿
                    <em>{{
                      formatDuration(f.media_publish_duration)
                    }}</em></span
                  >
                </div>
              </div>
              <el-tag
                v-if="f.media_status !== 1"
                size="small"
                type="info"
                effect="light"
                class="fav-card-status"
                >已下架
              </el-tag>
            </div>
            <div class="fav-card-footer">
              <span class="fav-card-time"
                >收藏于 {{ formatDateTime(f.created_at) }}</span
              >
              <el-button
                link
                type="danger"
                class="link-sm"
                @click="handleUnfavorite(f)"
                >取消收藏</el-button
              >
            </div>
          </div>
          <el-empty
            v-if="!favoriteLoading && !favoriteList.length"
            description="暂无收藏媒体"
            :image-size="72"
          />
        </div>

        <div class="footer-pagination-container">
          <el-pagination
            size="small"
            v-model:current-page="favoriteQuery.page"
            v-model:page-size="favoriteQuery.page_size"
            :page-sizes="[12, 24, 48]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="favoriteTotal"
            @size-change="() => loadFavorites()"
            @current-change="() => loadFavorites()"
          />
        </div>
      </section>
    </div>

    <el-dialog
      v-model="groupDialogShow"
      :title="groupForm.id ? '编辑分组' : '新增分组'"
      destroy-on-close
      append-to-body
      align-center
      width="420px"
    >
      <el-form :model="groupForm" label-position="top">
        <el-form-item label="分组名称" required>
          <el-input
            v-model="groupForm.name"
            placeholder="请输入分组名称"
            maxlength="20"
            show-word-limit
            @keyup.enter="submitGroup"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="groupDialogShow = false">取消</el-button>
        <el-button
          type="primary"
          :loading="groupSubmitting"
          @click="submitGroup"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="mediaFavorite">
import { dayjs, ElMessageBox } from "element-plus";
import {
  queryFavoriteGroupList,
  createFavoriteGroup,
  updateFavoriteGroup,
  deleteFavoriteGroup,
  queryMediaFavoriteList,
  deleteMediaFavorite,
} from "@/api/biz/mediaFavorite";

const groupList = ref<any[]>([]);
const groupLoading = ref(false);
const selectedGroupId = ref<number | "all">("all");
const favoriteList = ref<any[]>([]);
const favoriteTotal = ref(0);
const favoriteLoading = ref(false);
const favoriteQuery = reactive({ name: "", page: 1, page_size: 12 });

const groupDialogShow = ref(false);
const groupSubmitting = ref(false);
const groupForm = reactive<{ id: number | null; name: string }>({
  id: null,
  name: "",
});

const totalAllCount = computed(() =>
  groupList.value.reduce((sum, g) => sum + (g.favorite_count ?? 0), 0),
);
const currentGroupName = computed(() => {
  if (selectedGroupId.value === "all") return "全部收藏";
  return (
    groupList.value.find((g) => g.id === selectedGroupId.value)?.name ||
    "收藏列表"
  );
});

const formatDuration = (seconds?: number) => {
  if (seconds == null) return "-";
  if (seconds < 3600) return `${Math.ceil(seconds / 60)}分钟`;
  if (seconds < 86400) return `${Math.ceil((seconds / 3600) * 10) / 10}小时`;
  return `${Math.ceil((seconds / 86400) * 10) / 10}天`;
};
const formatDateTime = (iso?: string) =>
  iso ? dayjs(iso).format("YYYY-MM-DD HH:mm") : "-";

async function loadGroups() {
  groupLoading.value = true;
  try {
    const { data: res } = await queryFavoriteGroupList();
    groupList.value = res?.result || [];
  } catch (error: any) {
    groupList.value = [];
    showToastFail(error.err_msg || "获取分组列表失败");
  } finally {
    groupLoading.value = false;
  }
}
const selectGroup = (groupId: number | "all") => {
  selectedGroupId.value = groupId;
  favoriteQuery.page = 1;
  loadFavorites();
};
async function loadFavorites() {
  favoriteLoading.value = true;
  try {
    const params: any = {
      page: favoriteQuery.page,
      page_size: favoriteQuery.page_size,
    };
    if (selectedGroupId.value !== "all")
      params.group_id = selectedGroupId.value;
    if (favoriteQuery.name) params.name = favoriteQuery.name;
    const { data: res } = await queryMediaFavoriteList(params);
    const result = res?.result || {};
    favoriteList.value = result.rows || [];
    favoriteTotal.value = result.total ?? 0;
  } catch (error: any) {
    favoriteList.value = [];
    favoriteTotal.value = 0;
    showToastFail(error.err_msg || "获取收藏列表失败");
  } finally {
    favoriteLoading.value = false;
  }
}
const handleFavoriteSearch = () => {
  favoriteQuery.page = 1;
  loadFavorites();
};

const openGroupDialog = (group?: any) => {
  groupForm.id = group?.id ?? null;
  groupForm.name = group?.name ?? "";
  groupDialogShow.value = true;
};
const submitGroup = async () => {
  const name = groupForm.name.trim();
  if (!name) {
    showToastFail("请输入分组名称");
    return;
  }
  groupSubmitting.value = true;
  showLoading(groupForm.id ? "保存中..." : "创建中...");
  try {
    if (groupForm.id) {
      await updateFavoriteGroup(groupForm.id, { name });
      showToastOk("编辑成功");
    } else {
      await createFavoriteGroup({ name });
      showToastOk("新增成功");
    }
    groupDialogShow.value = false;
    await loadGroups();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    groupSubmitting.value = false;
  }
};
const handleDeleteGroup = async (group: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除分组「${group.name}」？组内 ${group.favorite_count ?? 0} 个收藏将一并删除，且不可恢复。`,
      "删除分组",
      {
        type: "warning",
        confirmButtonText: "删除",
        cancelButtonText: "取消",
        confirmButtonType: "danger",
      },
    );
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteFavoriteGroup(group.id);
    showToastOk("删除成功");
    if (selectedGroupId.value === group.id) selectedGroupId.value = "all";
    await loadGroups();
    favoriteQuery.page = 1;
    loadFavorites();
  } catch (error: any) {
    showToastFail(error.err_msg || "删除失败");
  }
};
const handleUnfavorite = async (fav: any) => {
  showLoading("取消收藏中...");
  try {
    await deleteMediaFavorite(fav.id);
    showToastOk("已取消收藏");
    await loadGroups();
    await loadFavorites();
    if (favoriteList.value.length === 0 && favoriteQuery.page > 1) {
      favoriteQuery.page -= 1;
      await loadFavorites();
    }
  } catch (error: any) {
    showToastFail(error.err_msg || "取消收藏失败");
  }
};

onMounted(() => {
  loadGroups();
  loadFavorites();
});
</script>

<style lang="scss" scoped>
.media-favorite-page {
  .favorite-layout {
    display: flex;
    flex: 1;
    gap: 10px;
    min-height: 0;
  }

  .favorite-aside {
    display: flex;
    flex-direction: column;
    width: 240px;
    flex-shrink: 0;
    padding: 12px;
    border-radius: 8px;
    background-color: var(--el-bg-color);

    .aside-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 10px;

      .aside-title {
        position: relative;
        margin: 0 0 0 10px;
        font-size: 15px;
        font-weight: 600;
        color: #303030;

        &::before {
          content: "";
          position: absolute;
          top: 50%;
          left: -10px;
          width: 4px;
          height: 14px;
          background-color: var(--el-color-primary);
          border-radius: 10px;
          transform: translateY(-50%);
        }
      }
    }

    .aside-list {
      flex: 1;
      overflow-y: auto;
      display: flex;
      flex-direction: column;
      gap: 4px;

      .group-item {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 9px 10px;
        border-radius: 8px;
        cursor: pointer;
        transition: background-color 0.18s ease;

        &:hover {
          background-color: var(--el-fill-color-light);
        }

        &.is-active {
          background-color: var(--el-color-primary-light-9);

          .group-item-icon,
          .group-item-name {
            color: var(--el-color-primary);
          }

          .group-item-count {
            background-color: var(--el-color-primary);
            color: #fff;
          }
        }

        .group-item-icon {
          font-size: 15px;
          color: var(--el-text-color-secondary);
        }

        .group-item-name {
          flex: 1;
          overflow: hidden;
          font-size: 13px;
          color: var(--el-text-color-regular);
          text-overflow: ellipsis;
          white-space: nowrap;
        }

        .group-item-count {
          min-width: 20px;
          padding: 0 6px;
          height: 18px;
          line-height: 18px;
          border-radius: 9px;
          background-color: var(--el-fill-color-dark);
          font-size: 11px;
          font-variant-numeric: tabular-nums;
          color: var(--el-text-color-secondary);
          text-align: center;
        }

        .group-item-actions {
          display: flex;
          align-items: center;
          gap: 6px;
          opacity: 0;
          transition: opacity 0.18s ease;
        }

        &:hover .group-item-actions {
          opacity: 1;
        }

        .group-action {
          font-size: 14px;
          color: var(--el-text-color-secondary);
          cursor: pointer;

          &:hover {
            color: var(--el-color-primary);
          }

          &.danger:hover {
            color: var(--el-color-danger);
          }
        }
      }
    }
  }

  .favorite-main {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
    padding: 12px 14px;
    border-radius: 8px;
    background-color: var(--el-bg-color);

    .main-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      margin-bottom: 12px;

      .main-head-left {
        display: flex;
        align-items: baseline;
        gap: 10px;

        .main-title {
          margin: 0;
          font-size: 15px;
          font-weight: 600;
          color: #303030;
        }

        .main-subtitle {
          font-size: 12px;
          color: var(--el-text-color-secondary);

          strong {
            color: var(--el-color-primary);
            font-weight: 600;
          }
        }
      }

      .main-head-right {
        display: flex;
        align-items: center;
        gap: 8px;
      }
    }

    .favorite-grid {
      flex: 1;
      overflow-y: auto;
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
      align-content: start;
      gap: 10px;

      .fav-card {
        display: flex;
        flex-direction: column;
        gap: 10px;
        padding: 12px;
        border-radius: 10px;
        background-color: var(--el-fill-color-light);
        transition:
          background-color 0.18s ease,
          box-shadow 0.18s ease;

        &:hover {
          background-color: var(--el-fill-color);
          box-shadow: 0 2px 10px rgb(0 0 0 / 5%);
        }

        .fav-card-head {
          display: flex;
          align-items: flex-start;
          gap: 10px;

          .fav-card-logo {
            display: flex;
            align-items: center;
            justify-content: center;
            overflow: hidden;
            width: 40px;
            height: 40px;
            flex-shrink: 0;
            border-radius: 10px;
            background: linear-gradient(135deg, #ffc774, #fe962e);
            font-size: 16px;
            font-weight: 700;
            color: #000000e3;

            img {
              width: 100%;
              height: 100%;
              object-fit: cover;
            }
          }

          .fav-card-info {
            display: flex;
            flex-direction: column;
            gap: 6px;
            min-width: 0;
            flex: 1;
            align-items: flex-start;

            .fav-card-name {
              overflow: hidden;
              font-size: 13px;
              font-weight: 600;
              line-height: 18px;
              text-overflow: ellipsis;
              white-space: nowrap;
              color: var(--el-text-color-primary);
            }

            .fav-card-meta {
              display: flex;
              flex-wrap: wrap;
              gap: 6px 12px;
              font-size: 12px;
              color: var(--el-text-color-secondary);

              em {
                font-style: normal;
                font-weight: 600;
                color: var(--el-text-color-primary);
              }
            }
          }

          .fav-card-status {
            flex-shrink: 0;
          }
        }

        .fav-card-footer {
          display: flex;
          align-items: center;
          justify-content: space-between;
          padding-top: 8px;
          border-top: 1px solid var(--el-border-color-lighter);

          .fav-card-time {
            font-size: 12px;
            color: var(--el-text-color-placeholder);
          }
        }
      }
    }
  }
}

@media (max-width: 820px) {
  .media-favorite-page {
    .favorite-layout {
      flex-direction: column;
    }

    .favorite-aside {
      width: 100%;

      .aside-list {
        flex-direction: row;
        flex-wrap: wrap;
        max-height: 160px;
      }
    }
  }
}
</style>
