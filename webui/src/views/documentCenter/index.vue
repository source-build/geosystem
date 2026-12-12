<template>
  <div class="page">
    <div class="document-center-container">
      <el-alert
        v-if="!props.selectMode"
        title="文件管理存储了应用程序中产生的所有静态资源文件，包括文档、图片、视频、用户资料等。请不要随意删除或修改文件，以免影响应用程序的正常运行。"
        effect="dark"
        style="margin-bottom: 10px"
        color="#fff"
        show-icon
        closable
      >
        <template #icon>
          <Bell />
        </template>
      </el-alert>

      <div class="main-content">
        <div
          v-if="isEmptyTab"
          class="empty-tab flex items-center justify-center"
        >
          <el-empty description="暂无相关资源" />
        </div>
        <template v-if="tabs.length > 0">
          <div class="tabs">
            <el-tabs
              class="el-tab-box"
              v-model="tabActive"
              @tab-click="handleTabClick"
            >
              <el-tab-pane :name="index" v-for="(item, index) in tabs">
                <template #label>
                  <div class="tab-item">
                    <span>{{ item.label }}</span>
                  </div>
                </template>
              </el-tab-pane>
            </el-tabs>
            <div class="active">
              <el-icon
                class="click-active"
                size="16"
                color="#666"
                @click="openAddTabDialog"
              >
                <CirclePlus />
              </el-icon>
            </div>
          </div>
          <div class="content">
            <div class="aside">
              <div class="listview-container">
                <div class="listview">
                  <documentCenterAside
                    :children="asideList"
                    @change="tabChange"
                    @add="handlerAddFolder"
                    @edit="handlerEditFolder"
                    @del="handlerDelFolder"
                    :active="asideActive"
                    :select-mode="selectMode"
                  />
                </div>
              </div>
              <div class="footer">
                <div
                  class="storage-overview"
                  aria-live="polite"
                  :aria-busy="storageOverviewLoading"
                >
                  <div class="storage-overview-head">
                    <span class="storage-title">存储概览</span>
                    <el-tooltip
                      :content="storageOverviewError || '刷新存储概览'"
                      placement="top"
                    >
                      <el-button
                        type="primary"
                        text
                        circle
                        size="small"
                        :icon="RefreshRight"
                        :loading="storageOverviewLoading"
                        :disabled="storageOverviewLoading"
                        :aria-label="
                          storageOverviewError
                            ? '重试加载存储概览'
                            : '刷新存储概览'
                        "
                        @click="handleRefreshStorageOverview"
                      />
                    </el-tooltip>
                  </div>
                  <div class="storage-overview-metrics">
                    <div class="storage-overview-metric">
                      <strong>{{
                        storageOverviewLoading && !storageOverview
                          ? "加载中…"
                          : storageSizeText
                      }}</strong>
                      <span>已用空间</span>
                    </div>
                    <div class="storage-overview-metric">
                      <strong>{{
                        storageOverview
                          ? storageOverview.file_count.toLocaleString()
                          : storageOverviewLoading
                            ? "加载中…"
                            : "—"
                      }}</strong>
                      <span>文件数量</span>
                    </div>
                  </div>
                  <div
                    class="storage-overview-error"
                    v-if="storageOverviewError"
                    >{{ storageOverview ? "刷新失败" : "暂不可用" }}</div
                  >
                </div>
                <el-button
                  type="primary"
                  text
                  :icon="Plus"
                  @click="openAddFolder()"
                  >添加分组</el-button
                >
              </div>
            </div>
            <div class="main">
              <div class="head">
                <div class="flex items-center">
                  <el-button type="primary" @click="handlerUpFile(queryDirs())"
                    >本地上传</el-button
                  >
                  <template v-if="contents.length > 0 && !selectMode">
                    <el-dropdown trigger="click" class="file-more-action">
                      <el-button text :icon="Operation">更多操作</el-button>
                      <template #dropdown>
                        <el-dropdown-menu>
                          <el-dropdown-item
                            :icon="Delete"
                            :style="{ color: 'var(--el-color-danger)' }"
                            @click="handlerBatchDelContent"
                            >删除所选文件</el-dropdown-item
                          >
                        </el-dropdown-menu>
                      </template>
                    </el-dropdown>
                    <el-checkbox
                      v-model="isContentChecked"
                      :disabled="selectMode"
                      class="ml-15"
                      size="large"
                      label="选择"
                    />
                  </template>
                  <div v-else class="w-[10px]"></div>
                </div>
                <div class="flex-1"></div>
                <div class="flex items-center">
                  <el-popover
                    placement="bottom-end"
                    :width="340"
                    trigger="click"
                    v-if="uploadTasks.length > 0"
                  >
                    <template #reference>
                      <el-badge
                        :value="uploadingCount"
                        :hidden="uploadingCount === 0"
                        class="upload-task-badge mr-[15px]"
                      >
                        <el-icon
                          class="icon click-active"
                          size="18"
                          color="#666666"
                        >
                          <UploadFilled />
                        </el-icon>
                      </el-badge>
                    </template>
                    <div class="upload-task-list">
                      <div
                        class="upload-task-item"
                        v-for="task in uploadTasks"
                        :key="task.id"
                      >
                        <div class="upload-task-header">
                          <div class="upload-task-title">
                            <div
                              class="upload-task-status-dot"
                              :class="task.status"
                            ></div>
                            <span
                              class="upload-task-name"
                              :title="task.params.file_name"
                              >{{ task.params.file_name }}</span
                            >
                          </div>
                          <div class="upload-task-extra">
                            <span class="upload-task-size">{{
                              formatBytes(task.file.size)
                            }}</span>
                            <template v-if="task.status === 'uploading'">
                              <span class="upload-task-speed">{{
                                task.speed || "计算中..."
                              }}</span>
                            </template>
                            <el-icon
                              v-if="task.status !== 'success'"
                              class="upload-task-cancel"
                              size="16"
                              @click="
                                task.status === 'uploading'
                                  ? onCancelUploadTask(task)
                                  : removeUploadTask(task.id)
                              "
                            >
                              <Close />
                            </el-icon>
                          </div>
                        </div>
                        <div class="upload-task-body">
                          <el-progress
                            style="font-size: 12px"
                            v-if="task.status === 'uploading'"
                            :percentage="task.progress"
                            :stroke-width="4"
                            :format="(p: number) => p + '%'"
                            color="#409eff"
                          />
                          <div
                            v-else-if="task.status === 'success'"
                            class="upload-task-done"
                            >上传完成</div
                          >
                          <div v-else class="upload-task-error">{{
                            task.errorMsg || "上传失败"
                          }}</div>
                        </div>
                      </div>
                    </div>
                  </el-popover>
                  <el-icon
                    v-if="tabs.length"
                    class="icon mr-[15px] click-active"
                    size="18"
                    color="#666666"
                    @click="refreshTabChange"
                  >
                    <Refresh />
                  </el-icon>
                  <el-popover
                    v-if="!selectMode"
                    placement="bottom"
                    :width="200"
                    trigger="click"
                  >
                    <template #reference>
                      <el-icon
                        size="17"
                        class="click-active"
                        color="#666"
                        style="cursor: pointer"
                      >
                        <Tools />
                      </el-icon>
                    </template>
                    <div class="setting-container">
                      <el-form label-width="auto">
                        <el-form-item
                          label="复制完整文件路径"
                          style="margin-bottom: 0"
                        >
                          <el-switch v-model="isCcopyFullPath" />
                        </el-form-item>
                      </el-form>
                    </div>
                  </el-popover>
                </div>
              </div>
              <div class="flex-1 flex flex-col" v-loading="mainLoading">
                <div class="listview-container" v-if="contents.length > 0">
                  <el-scrollbar class="listview" @end-reached="onEndReached">
                    <div class="listview-inner">
                      <div
                        class="item animation-show"
                        :class="{
                          'image-picker-card':
                            selectMode && props.imageCardMode,
                        }"
                        v-for="(item, index) in contents"
                        :key="index"
                      >
                        <div
                          class="item-content"
                          :class="{
                            'item-content-active': index == -1,
                            'image-picker-item':
                              selectMode && props.imageCardMode,
                            'image-picker-item-checked': item.checked,
                          }"
                          :role="
                            selectMode && props.imageCardMode
                              ? 'button'
                              : undefined
                          "
                          :tabindex="
                            selectMode && props.imageCardMode ? 0 : undefined
                          "
                          :aria-pressed="
                            selectMode && props.imageCardMode
                              ? !!item.checked
                              : undefined
                          "
                          @click="
                            selectMode &&
                            props.imageCardMode &&
                            selectItem(item)
                          "
                          @keydown.enter="
                            selectMode &&
                            props.imageCardMode &&
                            selectItem(item)
                          "
                          @keydown.space.prevent="
                            selectMode &&
                            props.imageCardMode &&
                            selectItem(item)
                          "
                        >
                          <template v-if="selectMode && props.imageCardMode">
                            <el-image
                              v-if="item.data.mime_type?.startsWith('image/')"
                              :src="item.previewUrl"
                              fit="cover"
                              class="img"
                              lazy
                            />
                            <div
                              v-else-if="
                                item.data.mime_type?.startsWith('video/')
                              "
                              class="video-type image-picker-video-preview"
                            >
                              <el-image
                                v-if="item.data.cover_url"
                                :src="item.coverPreviewUrl"
                                fit="cover"
                                class="img"
                                lazy
                              />
                              <div v-else class="video-no-cover"></div>
                              <div class="video-play-mask"></div>
                              <div
                                class="video-play-icon"
                                role="button"
                                tabindex="0"
                                aria-label="播放视频"
                                @click.stop="onVideoClick(item)"
                                @keydown.enter.stop="onVideoClick(item)"
                                @keydown.space.prevent.stop="onVideoClick(item)"
                              >
                                <svg viewBox="0 0 24 24" width="28" height="28">
                                  <path d="M8 5v14l11-7z" fill="#fff" />
                                </svg>
                              </div>
                            </div>
                            <div v-else class="image-picker-placeholder">{{
                              item.data.file_ext || "文件"
                            }}</div>
                            <div class="file-meta">
                              <span class="file-size">{{ item.sizeText }}</span>
                              <el-tooltip
                                v-if="item.data.acl === 'private'"
                                content="私有文件"
                                placement="top"
                              >
                                <span
                                  class="private-badge"
                                  aria-label="私有文件"
                                  ><el-icon><Lock /></el-icon
                                ></span>
                              </el-tooltip>
                            </div>
                            <button
                              type="button"
                              class="checked-mark"
                              :class="{ checked: item.checked }"
                              :aria-label="
                                item.checked ? '取消选择文件' : '选择文件'
                              "
                              :aria-pressed="!!item.checked"
                              @click.stop="selectItem(item)"
                              @keydown.stop
                            >
                              <el-icon v-if="item.checked"><Select /></el-icon
                              ><el-icon v-else><Plus /></el-icon>
                            </button>
                            <div
                              class="image-picker-actions"
                              @click.stop
                              @keydown.stop
                            >
                              <el-tooltip
                                v-if="
                                  !item.data.mime_type?.startsWith('video/')
                                "
                                content="放大查看"
                                placement="top"
                              >
                                <button
                                  type="button"
                                  class="image-picker-action"
                                  aria-label="放大查看"
                                  @click="previewPickerItem(item)"
                                  ><el-icon><ZoomIn /></el-icon
                                ></button>
                              </el-tooltip>
                              <el-tooltip
                                v-if="
                                  item.data.mime_type?.startsWith('video/') &&
                                  item.data.cover_url
                                "
                                content="查看封面"
                                placement="top"
                              >
                                <button
                                  type="button"
                                  class="image-picker-action"
                                  aria-label="查看封面"
                                  @click.stop="previewVideoCover(item)"
                                  ><el-icon><Picture /></el-icon
                                ></button>
                              </el-tooltip>
                              <el-popover
                                title="文件详情"
                                placement="top-end"
                                width="min(380px, calc(100vw - 32px))"
                                trigger="click"
                              >
                                <template #reference>
                                  <button
                                    type="button"
                                    class="image-picker-action"
                                    aria-label="查看对象详情"
                                    ><f-svg-icon
                                      name="detail"
                                      size="14"
                                      color="var(--el-color-white)"
                                  /></button>
                                </template>
                                <div
                                  class="file-info-content"
                                  @click.stop
                                  @keydown.stop
                                >
                                  <div
                                    class="file-info-row"
                                    v-for="field in getFileDetails(item)"
                                    :key="field.label"
                                  >
                                    <span>{{ field.label }}</span>
                                    <div
                                      v-if="field.label === '访问权限'"
                                      class="file-permission-value"
                                    >
                                      <div class="file-permission-current">
                                        <strong :title="field.value">{{
                                          field.value
                                        }}</strong>
                                        <el-button
                                          v-if="
                                            permissionEditId !== item.data.id
                                          "
                                          type="primary"
                                          text
                                          size="small"
                                          :disabled="permissionSaving"
                                          @click="editFilePermission(item)"
                                          >更改</el-button
                                        >
                                      </div>
                                      <div
                                        v-if="permissionEditId === item.data.id"
                                        class="file-permission-editor"
                                      >
                                        <el-select
                                          v-model="permissionDraft"
                                          size="small"
                                          :teleported="false"
                                          :disabled="permissionSaving"
                                          aria-label="文件访问权限"
                                        >
                                          <el-option
                                            label="公共读"
                                            value="public-read"
                                          />
                                          <el-option
                                            label="私有读写"
                                            value="private"
                                          />
                                        </el-select>
                                        <div class="file-permission-actions">
                                          <el-button
                                            type="primary"
                                            text
                                            size="small"
                                            :loading="permissionSaving"
                                            :disabled="
                                              permissionSaving ||
                                              permissionDraft === item.data.acl
                                            "
                                            @click="saveFilePermission(item)"
                                            >保存</el-button
                                          >
                                          <el-button
                                            text
                                            size="small"
                                            :disabled="permissionSaving"
                                            @click="permissionEditId = ''"
                                            >取消</el-button
                                          >
                                        </div>
                                      </div>
                                    </div>
                                    <strong v-else :title="field.value">{{
                                      field.value
                                    }}</strong>
                                  </div>
                                </div>
                              </el-popover>
                            </div>
                          </template>
                          <template v-else>
                            <el-image
                              :src="item.previewUrl"
                              style="user-select: none"
                              fit="cover"
                              class="img"
                              lazy
                              @dblclick="onItemDblClick(item)"
                              v-if="item.data.mime_type?.startsWith('image/')"
                            />

                            <div
                              class="video-type"
                              @click="onVideoClick(item)"
                              v-else-if="
                                item.data.mime_type?.startsWith('video/')
                              "
                            >
                              <el-image
                                v-if="item.data.cover_url"
                                :src="item.coverPreviewUrl"
                                fit="cover"
                                class="img"
                                lazy
                              />
                              <div class="video-no-cover" v-else></div>
                              <div class="video-play-mask"></div>
                              <div class="video-play-icon">
                                <svg viewBox="0 0 24 24" width="28" height="28">
                                  <path d="M8 5v14l11-7z" fill="#fff" />
                                </svg>
                              </div>
                            </div>

                            <div
                              class="file-icon-type"
                              @dblclick="onFileDblClick(item)"
                              v-else-if="item.iconName"
                            >
                              <img
                                :src="`${baseAssetUrl}svg/${item.iconName}.svg`"
                                class="file-icon-img"
                              />
                            </div>

                            <div class="other-type" v-else>
                              <span class="label">不支持预览</span>
                              <span class="label mt-5">{{ item.suffix }}</span>
                            </div>
                            <div
                              v-if="isContentChecked || selectMode"
                              class="select-mask"
                              :class="{ 'select-mask-active': item.checked }"
                              @click.stop="selectItem(item)"
                            ></div>
                            <button
                              v-if="isContentChecked || selectMode"
                              type="button"
                              class="checked-mark"
                              :class="{ checked: item.checked }"
                              :aria-label="
                                item.checked ? '取消选择文件' : '选择文件'
                              "
                              :aria-pressed="!!item.checked"
                              @click.stop="selectItem(item)"
                              @keydown.stop
                            >
                              <el-icon v-if="item.checked"><Select /></el-icon
                              ><el-icon v-else><Plus /></el-icon>
                            </button>
                            <el-tooltip
                              v-if="selectMode"
                              content="删除文件"
                              placement="top"
                            >
                              <button
                                type="button"
                                class="file-delete"
                                aria-label="删除文件"
                                @click.stop="deleteItem(item)"
                                @keydown.stop
                                ><el-icon><DeleteFilled /></el-icon
                              ></button>
                            </el-tooltip>

                            <div class="file-meta">
                              <span class="file-size">{{ item.sizeText }}</span>
                              <el-tooltip
                                v-if="item.data.acl === 'private'"
                                content="私有文件"
                                placement="top"
                              >
                                <span
                                  class="private-badge"
                                  aria-label="私有文件"
                                  ><el-icon><Lock /></el-icon
                                ></span>
                              </el-tooltip>
                            </div>

                            <div
                              class="fn"
                              v-if="!selectMode"
                              @click.stop
                              @keydown.stop
                            >
                              <el-tooltip
                                v-if="
                                  item.data.mime_type?.startsWith('video/') &&
                                  item.data.cover_url
                                "
                                content="查看封面"
                                placement="top"
                              >
                                <button
                                  type="button"
                                  class="cover-preview-action"
                                  aria-label="查看封面"
                                  @click.stop="previewVideoCover(item)"
                                  ><el-icon><Picture /></el-icon
                                ></button>
                              </el-tooltip>
                              <el-tooltip content="下载文件" placement="top">
                                <div @click="fileDownload(item)">
                                  <f-svg-icon
                                    color="#fff"
                                    size="12"
                                    class="icon"
                                    name="download"
                                  />
                                </div>
                              </el-tooltip>
                              <el-tooltip
                                content="复制文件"
                                placement="top"
                                v-if="item.isCopyable"
                              >
                                <div @click="copyFile(item)">
                                  <f-svg-icon
                                    color="#fff"
                                    size="12"
                                    class="icon"
                                    name="copy"
                                  />
                                </div>
                              </el-tooltip>
                              <el-tooltip content="复制地址" placement="top">
                                <div @click="copyDir(item)">
                                  <f-svg-icon
                                    color="#fff"
                                    size="12"
                                    class="icon"
                                    name="copy-text"
                                  />
                                </div>
                              </el-tooltip>
                              <el-tooltip content="删除文件" placement="top">
                                <div @click="handlerDelContent(item)">
                                  <f-svg-icon
                                    color="#fff"
                                    size="12"
                                    class="icon"
                                    name="delete"
                                  />
                                </div>
                              </el-tooltip>
                              <el-popover
                                title="文件详情"
                                trigger="click"
                                placement="top-start"
                                width="min(380px, calc(100vw - 32px))"
                              >
                                <template #reference>
                                  <div>
                                    <el-tooltip
                                      content="文件详情"
                                      placement="top"
                                    >
                                      <div>
                                        <f-svg-icon
                                          color="#fff"
                                          size="12"
                                          class="icon"
                                          name="detail"
                                        />
                                      </div>
                                    </el-tooltip>
                                  </div>
                                </template>
                                <template #default>
                                  <div
                                    class="file-info-content"
                                    @click.stop
                                    @keydown.stop
                                  >
                                    <div
                                      class="file-info-row"
                                      v-for="field in getFileDetails(item)"
                                      :key="field.label"
                                    >
                                      <span>{{ field.label }}</span>
                                      <div
                                        v-if="field.label === '访问权限'"
                                        class="file-permission-value"
                                      >
                                        <div class="file-permission-current">
                                          <strong :title="field.value">{{
                                            field.value
                                          }}</strong>
                                          <el-button
                                            v-if="
                                              permissionEditId !== item.data.id
                                            "
                                            type="primary"
                                            text
                                            size="small"
                                            :disabled="permissionSaving"
                                            @click="editFilePermission(item)"
                                            >更改</el-button
                                          >
                                        </div>
                                        <div
                                          v-if="
                                            permissionEditId === item.data.id
                                          "
                                          class="file-permission-editor"
                                        >
                                          <el-select
                                            v-model="permissionDraft"
                                            size="small"
                                            :teleported="false"
                                            :disabled="permissionSaving"
                                            aria-label="文件访问权限"
                                          >
                                            <el-option
                                              label="公共读"
                                              value="public-read"
                                            />
                                            <el-option
                                              label="私有读写"
                                              value="private"
                                            />
                                          </el-select>
                                          <div class="file-permission-actions">
                                            <el-button
                                              type="primary"
                                              text
                                              size="small"
                                              :loading="permissionSaving"
                                              :disabled="
                                                permissionSaving ||
                                                permissionDraft ===
                                                  item.data.acl
                                              "
                                              @click="saveFilePermission(item)"
                                              >保存</el-button
                                            >
                                            <el-button
                                              text
                                              size="small"
                                              :disabled="permissionSaving"
                                              @click="permissionEditId = ''"
                                              >取消</el-button
                                            >
                                          </div>
                                        </div>
                                      </div>
                                      <strong v-else :title="field.value">{{
                                        field.value
                                      }}</strong>
                                    </div>
                                  </div>
                                </template>
                              </el-popover>
                            </div>
                          </template>
                        </div>
                      </div>
                    </div>
                  </el-scrollbar>
                </div>
                <div
                  class="empty-tab flex items-center justify-center"
                  v-if="isContentEmpty"
                >
                  <el-empty description="暂无文件" />
                </div>
                <div
                  class="empty-tab flex items-center justify-center"
                  v-if="loadErrorInfo"
                >
                  <el-empty :description="`请求失败：${loadErrorInfo}`" />
                </div>
              </div>
            </div>
          </div>
        </template>
        <div class="loading-box" v-if="!isLoad">
          <div class="box" :class="loadAnimationClass">
            <div class="container">
              <div class="tree">
                <div class="branch" style="--x: 0">
                  <span style="--i: 0"></span>
                  <span style="--i: 1"></span>
                  <span style="--i: 2"></span>
                  <span style="--i: 3"></span>
                </div>
                <div class="branch" style="--x: 1">
                  <span style="--i: 0"></span>
                  <span style="--i: 1"></span>
                  <span style="--i: 2"></span>
                  <span style="--i: 3"></span>
                </div>
                <div class="branch" style="--x: 2">
                  <span style="--i: 0"></span>
                  <span style="--i: 1"></span>
                  <span style="--i: 2"></span>
                  <span style="--i: 3"></span>
                </div>
                <div class="branch" style="--x: 3">
                  <span style="--i: 0"></span>
                  <span style="--i: 1"></span>
                  <span style="--i: 2"></span>
                  <span style="--i: 3"></span>
                </div>
                <div class="stem">
                  <span style="--i: 0"></span>
                  <span style="--i: 1"></span>
                  <span style="--i: 2"></span>
                  <span style="--i: 3"></span>
                </div>
                <span class="shadow"></span>
              </div>
            </div>
            <span class="loading-text">配置加载中...</span>
          </div>
        </div>
      </div>

      <el-dialog
        v-model="showFolder"
        :title="showFolderType == 0 ? '添加目录' : '编辑目录'"
        width="400"
      >
        <el-form
          ref="folderRuleFormRef"
          :model="folderData.form"
          :rules="folderData.rules"
          label-width="80"
        >
          <el-row :gutter="20">
            <el-col :span="24">
              <el-form-item label="目录名称" prop="name">
                <el-input
                  v-model="folderData.form.name"
                  placeholder="请输入目录名称"
                />
              </el-form-item>
              <el-form-item label="目录key" prop="key">
                <el-input
                  v-model="folderData.form.key"
                  placeholder="仅限英文、数字、下划线、中划线"
                  :disabled="showFolderType == 1"
                />
              </el-form-item>
              <el-form-item label="排序" prop="sort">
                <el-input-number
                  v-model="folderData.form.sort"
                  :min="0"
                  :max="9999"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
        <template #footer>
          <div class="dialog-footer">
            <el-button @click="showFolder = false">取消</el-button>
            <el-button type="primary" @click="addFolderSubmit">
              添加
            </el-button>
          </div>
        </template>
      </el-dialog>

      <el-dialog v-model="showAddTab" title="新增分类" width="400">
        <el-form
          ref="addTabFormRef"
          :model="addTabForm"
          :rules="addTabRules"
          label-width="auto"
        >
          <el-form-item label="名称" prop="label">
            <el-input v-model="addTabForm.label" placeholder="请输入名称" />
          </el-form-item>
          <el-form-item label="分类名称" prop="key">
            <el-input
              v-model="addTabForm.key"
              placeholder="仅限英文、数字、下划线、中划线"
            />
          </el-form-item>
          <el-form-item label="排序" prop="sort">
            <el-input-number
              v-model="addTabForm.sort"
              :min="0"
              :max="9999"
              style="width: 100%"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="showAddTab = false">取消</el-button>
          <el-button type="primary" @click="addTabSubmit">确认</el-button>
        </template>
      </el-dialog>

      <el-dialog v-model="showUploadDialog" title="上传文件" width="750">
        <UploadFileSelector
          ref="uploadSelectorRef"
          v-model:files="uploadFileList"
          :accept="allowFileTypes.join(',')"
          :supportExts="supportFileExts"
          :maxCount="maxFileCount"
          :maxFileSize="1024 * 1024 * 1024"
          boxSize="140px"
        />
        <el-form
          ref="uploadFormRef"
          :model="uploadForm"
          :rules="uploadFormRules"
          label-width="100"
          class="upload-form"
        >
          <el-row :gutter="16">
            <el-col :span="12" v-if="uploadFileList.length <= 1">
              <el-form-item label="文件名" prop="file_name">
                <el-input
                  v-model="uploadForm.file_name"
                  placeholder="请输入文件名"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="访问权限">
                <el-select v-model="uploadForm.acl" style="width: 100%">
                  <el-option label="私有读写" value="private" />
                  <el-option label="公共读" value="public-read" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16">
            <el-col :span="12">
              <el-form-item label="文件名类型">
                <el-select v-model="uploadForm.name_mode" style="width: 100%">
                  <el-option label="直接使用文件名" :value="1" />
                  <el-option label="随机文件名" :value="2" />
                  <el-option label="文件名后增加随机字符" :value="3" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12" v-if="isImageFile">
              <el-form-item label="图片压缩">
                <el-switch v-model="uploadForm.image_compress" />
                <div
                  class="cover-tip ml-[10px]"
                  v-if="!uploadForm.image_compress"
                  >原图上传，不压缩、不转换格式</div
                >
              </el-form-item>
            </el-col>
            <el-col :span="12" v-if="isMediaFile">
              <el-form-item label="使用封面">
                <el-switch v-model="uploadForm.cover_enabled" />
                <div class="cover-tip ml-[10px]" v-if="uploadForm.cover_enabled"
                  >默认取图片缩略图或视频首帧</div
                >
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="15" v-if="isImageFile && uploadForm.image_compress">
            <el-col :span="12">
              <el-form-item label="压缩质量">
                <el-slider
                  size="small"
                  v-model="uploadForm.image_quality"
                  :min="0.01"
                  :max="1"
                  :step="0.01"
                  :format-tooltip="(v: number) => Math.round(v * 100) + '%'"
                />
                <div class="cover-tip"
                  >当前质量：{{
                    Math.round(uploadForm.image_quality * 100)
                  }}%</div
                >
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="转为 WebP">
                <el-switch v-model="uploadForm.image_to_webp" />
                <div class="cover-tip">关闭时保留原图片格式</div>
              </el-form-item>
            </el-col>
            <el-col :span="24">
              <el-form-item>
                <div class="cover-tip"
                  >质量参数主要适用于 JPEG/WebP，PNG
                  保留原格式时质量参数通常不生效。100%
                  仍会重新编码，不等于原图，体积不保证更小。</div
                >
                <div class="cover-tip"
                  >GIF/SVG 保留原格式时直接上传原文件；转为 WebP
                  会丢失动画或矢量特性。</div
                >
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16" v-if="isMediaFile">
            <el-col :span="12" v-if="uploadForm.cover_enabled">
              <el-form-item label="自定义封面">
                <div class="cover-picker">
                  <el-button
                    size="small"
                    @click="triggerCoverInput"
                    v-if="!coverFile"
                    >选择图片</el-button
                  >
                  <div class="cover-picker-selected" v-else>
                    <el-button
                      size="small"
                      type="success"
                      @click="coverPreviewVisible = true"
                      >已选择，查看</el-button
                    >
                    <el-button
                      size="small"
                      type="danger"
                      link
                      @click="clearCover"
                      >移除</el-button
                    >
                  </div>
                  <input
                    ref="coverInputRef"
                    type="file"
                    accept="image/*"
                    style="display: none"
                    @change="onCoverInputChange"
                  />
                </div>
                <div
                  class="cover-preview-overlay"
                  v-if="coverPreviewVisible"
                  @click="coverPreviewVisible = false"
                >
                  <div class="cover-preview-content" @click.stop>
                    <el-icon
                      class="cover-preview-close"
                      @click="coverPreviewVisible = false"
                    >
                      <Close />
                    </el-icon>
                    <img :src="coverUrl" class="cover-preview-img" />
                  </div>
                </div>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16" v-if="isMediaFile && uploadForm.cover_enabled">
            <el-col :span="12">
              <el-form-item label="压缩质量">
                <el-slider
                  size="small"
                  v-model="uploadForm.cover_quality"
                  :min="0.01"
                  :max="1"
                  :step="0.01"
                  :format-tooltip="(v: number) => Math.round(v * 100) + '%'"
                />
                <div class="cover-tip"
                  >数值越小压缩率越高，文件越小画质越低</div
                >
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="封面转WebP">
                <el-switch v-model="uploadForm.cover_to_webp" />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
        <template #footer>
          <el-button @click="showUploadDialog = false">取消</el-button>
          <el-button type="primary" @click="onSubmitUpload">上传</el-button>
        </template>
      </el-dialog>

      <el-image-viewer
        v-if="previewVisible"
        :url-list="[previewImageUrl]"
        @close="previewVisible = false"
        teleported
      />

      <div
        class="video-preview-overlay"
        v-if="previewVideoVisible"
        @click="previewVideoVisible = false"
      >
        <div class="video-preview-content" @click.stop>
          <el-icon
            class="video-preview-close"
            @click="previewVideoVisible = false"
            ><Close
          /></el-icon>
          <video
            :src="previewVideoUrl"
            controls
            autoplay
            class="video-preview-player"
          />
        </div>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts" name="documentCenterPage">
import {
  Delete,
  Lock,
  Operation,
  Picture,
  Plus,
  RefreshRight,
  Select,
  ZoomIn,
} from "@element-plus/icons-vue";
import type { PropType } from "vue";
import { ElMessageBox, FormInstance } from "element-plus";
import dayjs from "dayjs";
import UploadFileSelector from "@/components/UploadFileSelector/index.vue";
import type { UploadFileItem } from "@/components/UploadFileSelector/types";
import {
  addFileManageDirectory,
  deleteFileManageDirectory,
  editFileManageDirectory,
  getFileManageDirectoryTree,
} from "@/api/documentCenter";
import { listToTreeOptimized } from "@/utils/array";
import {
  useFileManage,
  allowFileTypes,
  maxFileCount,
} from "./modules/fileManage";
import { useUploadTask, type UploadTask } from "./modules/uploadTask";
import { FileItem } from "./modules/object";
import documentCenterAside from "./components/document-center-aside.vue";

const emits = defineEmits(["select"]);
const props = defineProps({
  selectMode: {
    type: Boolean,
    default: false,
  },
  defaultTabKey: {
    type: String,
    default: "",
  },
  selectQuantity: {
    type: Number,
    default: 1,
  },
  imageCardMode: {
    type: Boolean,
    default: false,
  },
  mediaType: {
    type: String as PropType<"image" | "video">,
    default: "image",
  },
  update: {
    type: Number,
    default: 0,
  },
});

const baseAssetUrl = import.meta.env.BASE_URL;

const mimeMap: Record<string, string> = {
  "image/jpeg": "jpg",
  "image/png": "png",
  "image/jpg": "jpg",
  "image/webp": "webp",
  "image/gif": "gif",
  "image/svg+xml": "svg",
  "video/mp4": "mp4",
  "video/webm": "webm",
  "audio/mpeg": "mp3",
  "audio/wav": "wav",
  "application/pdf": "pdf",
  "application/msword": "doc",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
    "docx",
  "application/vnd.ms-excel": "xls",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "xlsx",
  "application/zip": "zip",
  "text/plain": "txt",
};

const supportFileExts = allowFileTypes
  .map((mime: string) => mimeMap[mime] || mime.split("/").pop())
  .filter(
    (v: string | undefined, i: number, arr: (string | undefined)[]) =>
      arr.indexOf(v) === i,
  );

const isEmptyTab = ref<boolean>(false);
const loading = ref<boolean>(false);
const loadAnimationClass = ref<string>("");
const uploadFileList = ref<UploadFileItem[]>([]);
const isLoad = ref<boolean>(false);
const mainLoading = ref<boolean>(false);
const tabs = ref<any[]>([]);
const tabActive = ref(-1);
let lastActive = -1;

const asideActive = ref(-1);
const asideList = ref<any[]>([]);

const showFolder = ref(false);
let addFolderItem: any = null;
const showFolderType: Ref<number> = ref(0);
let addFolderEdit: any = null;
const folderRuleFormRef: Ref = ref<FormInstance>();
const initFolderFormData = {
  name: "",
  key: "",
  sort: 0,
  parent_id: 0,
};
const folderData = reactive({
  form: <any>{ ...initFolderFormData },
  coverFile: <any>{},
  rules: {
    name: [{ required: true, message: "请填写目录名称", trigger: "blur" }],
    key: [
      { required: true, message: "请填写目录key", trigger: "blur" },
      {
        pattern: /^[a-zA-Z0-9_-]+$/,
        message: "仅限英文、数字、下划线、中划线",
        trigger: "blur",
      },
    ],
  },
});
let lastSelectItems: any[] = [];

const showAddTab = ref(false);
const addTabFormRef: Ref = ref<FormInstance>();
const addTabForm = reactive({
  label: "",
  key: "",
  sort: 0,
});
const addTabRules = {
  label: [{ required: true, message: "请输入名称", trigger: "blur" }],
  key: [
    { required: true, message: "请输入Key", trigger: "blur" },
    {
      pattern: /^[a-zA-Z0-9_-]+$/,
      message: "仅限英文、数字、下划线、中划线",
      trigger: "blur",
    },
  ],
};

const coverFile = ref<File | null>(null);
const coverUrl = ref("");
const coverPreviewVisible = ref(false);
const coverInputRef = ref<HTMLInputElement>();

const uploadFormRef = ref<FormInstance>();

const onEndReached = (direction: string) => {
  if (direction === "bottom") loadMore();
};

const {
  uploadTasks,
  uploadingCount,
  createUploadTasks,
  cancelUploadTask,
  removeUploadTask,
} = useUploadTask();
const uploadFormRules = {
  file_name: [{ required: true, message: "请输入文件名", trigger: "blur" }],
};

const {
  isCcopyFullPath,
  isContentEmpty,
  isContentChecked,
  contents,
  storageOverview,
  storageSizeText,
  storageOverviewLoading,
  storageOverviewError,
  refreshStorageOverview,
  queryFileList,
  handlerDelContent,
  handlerUpFile,
  handlerBatchDelContent,
  changeFilePermission,
  copyDir,
  copyFile,
  fileDownload,
  initFileManage,
  loadMore,
  loadErrorInfo,
  showUploadDialog,
  uploadForm,
  uploadToStorage,
  saveFileRecord,
} = useFileManage({ loading: mainLoading });

const handleRefreshStorageOverview = async () => {
  if (storageOverviewLoading.value) return;
  showLoading();
  try {
    await refreshStorageOverview();
    if (storageOverviewError.value) {
      showToastFail(storageOverviewError.value);
    } else {
      showToastOk("存储概览已刷新");
    }
  } finally {
    hideLoading();
  }
};

const selectMode = computed(() => props.selectMode);

const isMediaFile = computed(() =>
  uploadFileList.value.some((item) => item.file.type.startsWith("video/")),
);
const isImageFile = computed(() =>
  uploadFileList.value.some((item) => item.file.type.startsWith("image/")),
);

watch(
  () => uploadFileList.value.map((f) => f.file.name),
  (names) => {
    uploadForm.file_name = names.length === 1 ? names[0] : "";
  },
);

watch(showUploadDialog, (val) => {
  if (!val) {
    clearCover();
    uploadFileList.value = [];
  }
});

watch(isMediaFile, (val) => {
  if (val) {
    uploadForm.cover_enabled = true;
  } else {
    clearCover();
  }
});

if (props.selectMode) {
  watch(
    () => props.update,
    () => {
      for (let i = 0; i < contents.value.length; i++) {
        contents.value[i].checked = false;
      }
    },
    { immediate: false },
  );
}

const permissionEditId = ref("");
const permissionDraft = ref<"private" | "public-read">("public-read");
const permissionSaving = ref(false);

const editFilePermission = (item: FileItem) => {
  if (permissionSaving.value) return;
  permissionEditId.value = item.data.id;
  permissionDraft.value =
    item.data.acl === "private" ? "private" : "public-read";
};

const saveFilePermission = async (item: FileItem) => {
  if (
    permissionSaving.value ||
    permissionEditId.value !== item.data.id ||
    permissionDraft.value === item.data.acl
  )
    return;
  const acl = permissionDraft.value;
  permissionSaving.value = true;
  try {
    try {
      await ElMessageBox.confirm(
        acl === "private"
          ? "改为私有读写后，文件及封面的原公开链接将无法直接访问。已有缓存和未过期的签名链接可能仍可访问，确定更改吗？"
          : "改为公共读后，持有公开链接的人可访问文件及封面，确定更改吗？",
        "更改文件权限",
        {
          confirmButtonText: "确认更改",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }
    const oldPreviewUrl = item.previewUrl;
    const oldCoverUrl = item.coverPreviewUrl;
    showLoading();
    try {
      await changeFilePermission(item, acl);
      if (
        previewImageUrl.value &&
        (previewImageUrl.value === oldPreviewUrl ||
          previewImageUrl.value === oldCoverUrl)
      ) {
        previewVisible.value = false;
        previewImageUrl.value = "";
      }
      if (previewVideoUrl.value && previewVideoUrl.value === oldPreviewUrl) {
        previewVideoVisible.value = false;
        previewVideoUrl.value = "";
      }
      if (selectMode.value && props.imageCardMode && acl === "private") {
        const current = contents.value.find(
          (entry) => entry.data.id === item.data.id,
        );
        const wasSelected =
          item.checked ||
          current?.checked ||
          lastSelectItems.some((entry) => entry.data.id === item.data.id);
        item.checked = false;
        if (current) current.checked = false;
        if (wasSelected) {
          lastSelectItems = lastSelectItems.filter(
            (entry) => entry.data.id !== item.data.id,
          );
          emits("select", lastSelectItems);
        }
      }
      permissionEditId.value = "";
      showToastOk("文件权限已更改");
    } catch (error: any) {
      showToastFail(error?.err_msg || "权限更改失败，请重试");
    } finally {
      hideLoading();
    }
  } finally {
    permissionSaving.value = false;
  }
};

const getFileDetails = (item: FileItem) => {
  const data = item.data;
  const aclLabels: Record<string, string> = {
    "public-read": "公共读",
    public: "公开",
    private: "私有读写",
  };
  const permission = data.acl
    ? `${aclLabels[data.acl] || "未知权限"}（${data.acl}）`
    : "未知";
  const formatTime = (value?: string) =>
    value && dayjs(value).isValid()
      ? dayjs(value).format("YYYY-MM-DD HH:mm:ss")
      : "-";
  return [
    { label: "文件名", value: data.file_name },
    { label: "访问权限", value: permission },
    {
      label: "文件大小",
      value:
        data.file_size != null
          ? `${item.sizeText}（${data.file_size} B）`
          : "-",
    },
    { label: "文件类型", value: data.mime_type },
    { label: "扩展名", value: data.file_ext },
    { label: "所属目录", value: data.directory },
    { label: "存储桶", value: data.bucket },
    { label: "对象 Key", value: data.storage_key },
    { label: "文件路径", value: data.file_path },
    { label: "文件 ID", value: data.id },
    { label: "上传者 ID", value: data.upload_by },
    { label: "创建时间", value: formatTime(data.create_time) },
    { label: "更新时间", value: formatTime(data.update_time) },
    { label: "ETag", value: data.etag },
  ].map((field) => ({
    ...field,
    value:
      field.value == null || field.value === "" ? "-" : String(field.value),
  }));
};

const formatBytes = (bytes: number): string => {
  if (bytes < 1024) return bytes + " B";
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
  return (bytes / 1024 / 1024).toFixed(2) + " MB";
};

const triggerCoverInput = () => coverInputRef.value?.click();

const onCancelUploadTask = async (task: UploadTask) => {
  try {
    await ElMessageBox.confirm(
      `确定取消上传「${task.params.file_name}」吗？`,
      "取消上传",
      {
        confirmButtonText: "确认取消",
        cancelButtonText: "返回",
        type: "warning",
      },
    );
    cancelUploadTask(task.id);
  } catch {}
};

const onCoverInputChange = (e: Event) => {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  if (coverUrl.value) URL.revokeObjectURL(coverUrl.value);
  coverFile.value = file;
  coverUrl.value = URL.createObjectURL(file);
  (e.target as HTMLInputElement).value = "";
};

const onFileDblClick = (item: FileItem) => {
  if (!item.previewUrl) {
    showToastFail("文件预览地址不可用，请刷新后重试");
    return;
  }
  window.open(item.previewUrl, "_blank");
};

const previewImageUrl = ref("");
const previewVisible = ref(false);
const previewVideoUrl = ref("");
const previewVideoVisible = ref(false);

const onItemDblClick = (item: FileItem) => {
  if (!item.previewUrl) {
    showToastFail("图片预览地址不可用，请刷新后重试");
    return;
  }
  previewImageUrl.value = item.previewUrl;
  previewVisible.value = true;
};

const previewVideoCover = (item: FileItem) => {
  if (!item.coverPreviewUrl) {
    showToastFail("封面预览地址不可用，请刷新后重试");
    return;
  }
  previewImageUrl.value = item.coverPreviewUrl;
  previewVisible.value = true;
};

const onVideoClick = (item: FileItem) => {
  if (!item.previewUrl) {
    showToastFail("视频预览地址不可用，请刷新后重试");
    return;
  }
  previewVideoUrl.value = item.previewUrl;
  previewVideoVisible.value = true;
};

const previewPickerItem = (item: FileItem) => {
  if (item.data.mime_type?.startsWith("image/")) onItemDblClick(item);
  else if (item.data.mime_type?.startsWith("video/")) onVideoClick(item);
  else onFileDblClick(item);
};

const clearCover = () => {
  if (coverUrl.value) URL.revokeObjectURL(coverUrl.value);
  coverFile.value = null;
  coverUrl.value = "";
  coverPreviewVisible.value = false;
  uploadForm.cover_enabled = false;
  uploadForm.cover_quality = 0.4;
};

const openAddTabDialog = () => {
  addTabForm.label = "";
  addTabForm.key = "";
  addTabForm.sort = 0;
  showAddTab.value = true;
};

const addTabSubmit = async () => {
  const valid = await addTabFormRef.value?.validate().catch(() => false);
  if (!valid) return;

  showLoading();
  try {
    await addFileManageDirectory({
      label: addTabForm.label,
      key: addTabForm.key,
      sort: addTabForm.sort,
    });
    hideLoading();
    showToastOk("新增成功");
    showAddTab.value = false;
    await refreshDirectoryTree(tabs.value.length);
  } catch (error: any) {
    hideLoading();
    showToastFail(error.err_msg);
  }
};

const onSubmitUpload = async () => {
  if (uploadFileList.value.length === 0) {
    showToastFail("请选择文件");
    return;
  }
  const valid = await uploadFormRef.value?.validate().catch(() => false);
  if (!valid) return;

  const directory = queryDirs();
  const isBatch = uploadFileList.value.length > 1;
  const files = uploadFileList.value.map((item) => {
    const isVideo = item.file.type.startsWith("video/");
    const isImage = item.file.type.startsWith("image/");
    return {
      file: item.file,
      params: {
        file_name: isBatch
          ? item.file.name
          : uploadForm.file_name || item.file.name,
        directory,
        content_type: item.file.type,
        acl: uploadForm.acl,
        name_mode: uploadForm.name_mode,
        cover_enabled: isVideo ? uploadForm.cover_enabled : undefined,
        cover_quality: isVideo ? uploadForm.cover_quality : undefined,
        cover_file:
          isVideo && uploadForm.cover_enabled && coverFile.value
            ? coverFile.value
            : undefined,
        cover_to_webp: isVideo ? uploadForm.cover_to_webp : undefined,
        image_compress: isImage ? uploadForm.image_compress : undefined,
        image_to_webp: isImage ? uploadForm.image_to_webp : undefined,
        image_quality: isImage ? uploadForm.image_quality : undefined,
      },
    };
  });

  createUploadTasks(files, uploadToStorage, saveFileRecord, () =>
    setTimeout(() => {
      queryData();
      void refreshStorageOverview(true);
    }, 1000),
  );
  showUploadDialog.value = false;
};

const openAddFolder = (item: any = null) => {
  showFolderType.value = 0;
  folderData.form = { ...initFolderFormData };
  if (item) {
    folderData.form.parent_id = item.id;
    addFolderItem = item;
  } else {
    folderData.form.parent_id = tabs.value[tabActive.value].id;
  }
  showFolder.value = true;
};

const openEditFolderDialog = (item: any) => {
  showFolderType.value = 1;
  addFolderEdit = item;
  folderData.form.name = item.label;
  folderData.form.key = item.key;
  showFolder.value = true;
};

const tabChange = async (item: any, ref: boolean = false) => {
  if (asideActive.value == item.id && !ref) return;
  asideActive.value = item.id;
  tabs.value[tabActive.value].lastActive = item.id;
  isContentChecked.value = false;
  if (props.selectMode && props.selectQuantity > 1) {
    emits("select", []);
  }
  queryData();
};

const refreshTabChange = () => {
  isContentChecked.value = false;
  if (props.selectMode && props.selectQuantity > 1) emits("select", []);
  queryData();
  void refreshStorageOverview(true);
};

const selectItem = (item: FileItem) => {
  if (selectMode.value && props.imageCardMode) {
    if (!item.data.mime_type?.startsWith(`${props.mediaType}/`)) {
      showToastFail(
        `请选择${props.mediaType === "video" ? "视频" : "图片"}文件`,
      );
      return;
    }
    if (!["public-read", "public"].includes(item.data.acl)) {
      showToastFail(
        `请选择公开可访问的${props.mediaType === "video" ? "视频" : "图片"}`,
      );
      return;
    }
  }
  if (selectMode.value) {
    if (props.selectQuantity == 1) {
      item.checked = !item.checked;
      for (let i = 0; i < contents.value.length; i++) {
        const element = contents.value[i];
        if (element.data.id != item.data.id) {
          element.checked = false;
        }
      }
      if (item.checked) {
        emits("select", [item]);
        lastSelectItems = [item];
      }
      return;
    }
    item.checked = !item.checked;
    let checkedList = [];
    for (let i = 0; i < contents.value.length; i++) {
      const element = contents.value[i];
      if (element.checked) {
        checkedList.push(element);
      }
    }
    if (checkedList.length > 0 && checkedList.length > props.selectQuantity) {
      showToastFail("最多选择" + props.selectQuantity + "个文件");
      checkedList.pop();
      item.checked = false;
      return;
    }
    emits("select", checkedList);
    lastSelectItems = checkedList;
    return;
  }
  item.checked = !item.checked;
};

const deleteItem = async (item: FileItem) => {
  await handlerDelContent(item);
  const respIndex = lastSelectItems.findIndex((e: FileItem) => e == item);
  if (respIndex != -1) {
    lastSelectItems.splice(respIndex, 1);
    emits("select", lastSelectItems);
  }
};

const handlerAddFolder = async (item: any) => {
  openAddFolder(item);
};

const handlerEditFolder = async (item: any) => {
  openEditFolderDialog(item);
};

const handlerDelFolder = async (item: any) => {
  try {
    await ElMessageBox.confirm(
      "删除后目录中的文件将永久删除，如果应用程序中使用了该文件，将导致无法访问，请谨慎操作！",
      "确认删除？",
      {
        confirmButtonText: "确认",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch (error) {
    return;
  }

  showLoading();
  try {
    await deleteFileManageDirectory(item.id);
    hideLoading();
    removeNodeFromTree(asideList.value, item.id);
    asideActive.value =
      item.parent_id === tabs.value[tabActive.value].id
        ? asideList.value[0]?.id
        : item.parent_id;
    queryData();
    void refreshStorageOverview(true);
  } catch (error: any) {
    hideLoading();
    showToastFail(error.err_msg);
  }
};

const addFolderSubmit = async () => {
  const validate = await folderRuleFormRef.value.validate(
    (valid: any) => valid,
  );
  if (!validate) return;

  showLoading();
  try {
    const form = { ...folderData.form };

    if (showFolderType.value == 0) {
      const { data: res } = await addFileManageDirectory({
        label: form.name,
        key: form.key,
        sort: form.sort,
        parent_id: form.parent_id,
      });
      hideLoading();
      showToastOk("新增成功");
      showFolder.value = false;

      const newDir = { ...res.result, children: [] };
      if (addFolderItem) {
        addFolderItem.children.push(newDir);
        addFolderItem.show = true;
        addFolderItem = null;
      } else {
        asideList.value.push(newDir);
      }
      asideActive.value = newDir.id;
      queryData();
      return;
    }

    if (showFolderType.value == 1) {
      form.id = addFolderEdit.id;
      await editFileManageDirectory(form);
      hideLoading();
      showToastOk("操作成功");
      showFolder.value = false;
      addFolderEdit.label = form.name;
      return;
    }
  } catch (error: any) {
    hideLoading();
    showToastFail(error.err_msg);
  }
};

const handlerQueryDirKey = (list: any[], targetId: number): string[] => {
  for (let i = 0; i < list.length; i++) {
    const item = list[i];
    if (item.id == targetId) {
      return [item.key];
    }
    if (item.children && item.children.length > 0) {
      const arr = handlerQueryDirKey(item.children, targetId);
      if (arr.length > 0) {
        return [item.key, ...arr];
      }
    }
  }
  return [];
};

const joinKey = (arr: any[]): string => {
  const s: string[] = [];
  s.push(tabs.value[tabActive.value].key);
  s.push(...arr.filter((k) => k != "/"));
  return s.join("/");
};

const removeNodeFromTree = (list: any[], targetId: number): boolean => {
  for (let i = list.length - 1; i >= 0; i--) {
    if (list[i].id === targetId) {
      list.splice(i, 1);
      return true;
    }
    if (
      list[i].children?.length &&
      removeNodeFromTree(list[i].children, targetId)
    ) {
      return true;
    }
  }
  return false;
};

const sortTree = (nodes: any[]) => {
  nodes.sort((a: any, b: any) => {
    const sortDiff = (b.sort || 0) - (a.sort || 0);
    if (sortDiff !== 0) return sortDiff;
    return (
      new Date(b.created_at || 0).getTime() -
      new Date(a.created_at || 0).getTime()
    );
  });
  nodes.forEach((node: any) => {
    if (node.children?.length) sortTree(node.children);
  });
};

const buildTabsTree = (list: any[]) => {
  const tree = listToTreeOptimized(list);
  sortTree(tree);
  for (let i = 0; i < tree.length; i++) {
    tree[i].children = [
      { label: "全部", id: 1, key: "/" },
      ...(tree[i].children || []),
    ];
  }
  return tree;
};

const handleTabClick = async () => {
  await nextTick();
  if (tabActive.value == lastActive) return;
  lastActive = tabActive.value;
  asideList.value = tabs.value[tabActive.value].children;
  if (tabs.value[tabActive.value].lastActive) {
    asideActive.value = tabs.value[tabActive.value].lastActive;
  } else {
    asideActive.value = asideList.value[0].id;
  }
  queryData();
};

async function refreshDirectoryTree(selectLast?: number) {
  try {
    const { data: response } = await getFileManageDirectoryTree();
    const list = response.result || [];
    tabs.value = buildTabsTree(list);
    if (selectLast !== undefined) {
      tabActive.value = selectLast;
    }
    lastActive = -1;
    handleTabClick();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
}

async function queryData() {
  const res = handlerQueryDirKey(asideList.value, asideActive.value);
  queryFileList(joinKey(res), "", true);
}

function queryDirs(): string {
  const res = handlerQueryDirKey(asideList.value, asideActive.value);
  return joinKey(res);
}

onMounted(async () => {
  void initFileManage();
  const startTime = Date.now();
  try {
    const { data: response } = await getFileManageDirectoryTree();
    const list = response.result || [];
    if (list.length == 0) {
      isEmptyTab.value = true;
      return;
    }

    const tbs = buildTabsTree(list);
    tabActive.value = 0;
    if (props.selectMode && props.defaultTabKey) {
      const indx = tbs.findIndex((e: any) => e.key == props.defaultTabKey);
      if (indx != -1) {
        tabActive.value = indx;
      }
    }

    const elapsed = Date.now() - startTime;
    const remaining = Math.max(0, 800 - elapsed);
    await new Promise((r) => setTimeout(r, remaining));

    loadAnimationClass.value = "loading-box-shrink";
    setTimeout(() => {
      isLoad.value = true;
    }, 300);

    tabs.value = tbs;
    handleTabClick();
  } catch (error: any) {
    showToastFail(error.err_msg);
    isEmptyTab.value = true;
  }
});
</script>
<style lang="scss" scoped>
:deep(.el-alert--info.is-dark) {
  background-color: white;
  color: #010101;
}

:deep(.el-alert__title) {
  font-size: 12px;
}

:deep(.el-alert.is-dark .el-alert__close-btn) {
  color: var(--el-color-danger);
}

:deep(.el-tabs__nav-wrap::after) {
  height: 0;
}

.page {
  height: 100%;
  padding: 10px;
}

.page-box-shadow {
  box-shadow:
    rgba(0, 0, 0, 0.1) 0px 0px 15px -3px,
    rgba(0, 0, 0, 0.05) 0px 4px 6px -2px;
}

.document-center-container {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;

  :deep(.el-tabs__header) {
    margin: 0;
  }

  .main-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border-radius: 8px;
    background-color: white;
    position: relative;

    .tabs {
      padding-top: 5px;
      padding-left: 20px;
      position: relative;
      display: flex;
      align-items: center;

      &::after {
        content: "";
        position: absolute;
        left: 0;
        right: 0;
        bottom: -1px;
        height: 1px;
        background-color: var(--el-border-color-light);
      }

      .el-tab-box {
        flex: 1;

        .tab-item {
          position: relative;

          .lock-icon {
            position: absolute;
            top: 0;
            right: -12px;
          }
        }
      }

      .active {
        height: 100%;
        margin-right: 15px;
        display: flex;
        align-items: center;

        .current-system {
          display: flex;
          align-items: center;
          font-size: 13px;

          .label {
            color: #909399;
          }

          .value {
            color: #606266;
          }
        }
      }

      .close {
        position: absolute;
        top: 50%;
        right: 20px;
        transform: translateY(-50%);
        font-size: 22px;
        color: var(--el-color-danger);
        margin-top: 2px;
        cursor: pointer;
        user-select: none;
        transition: all 0.2s;

        &:hover {
          opacity: 0.8;
        }

        &:active {
          opacity: 0.6;
        }
      }

      .loading {
        position: absolute;
        top: 50%;
        right: 20px;
        transform: translateY(-50%);
      }
    }

    .empty-tab {
      height: 100%;
      height: 100%;
    }

    .content {
      flex: 1;
      display: flex;

      .aside {
        display: flex;
        flex-direction: column;
        transition: all 0.2s;
        min-width: 240px;

        .listview-container {
          flex: 1;
          position: relative;

          .listview {
            position: absolute;
            inset: 0;
            margin-top: 10px;
            overflow-y: auto;
          }
        }

        .footer {
          display: flex;
          flex-direction: column;
          flex-shrink: 0;
          gap: 12px;
          padding: 16px;

          > .el-button {
            margin: 0;
            min-height: 34px;
            border-radius: 8px;
            background: var(--el-fill-color-light);

            &:hover {
              background: var(--el-color-primary-light-9);
            }
          }

          .storage-overview {
            padding: 0 4px;

            .storage-overview-head {
              display: flex;
              align-items: center;
              justify-content: space-between;
              gap: 10px;
              margin-bottom: 4px;

              .storage-title {
                color: var(--el-text-color-secondary);
                font-size: 12px;
                font-weight: 500;
                letter-spacing: 0.5px;
              }

              .el-button {
                width: 24px;
                height: 24px;
                color: var(--el-text-color-placeholder);

                &:hover {
                  color: var(--el-color-primary);
                }
              }
            }

            .storage-overview-metrics {
              display: grid;
              grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
              gap: 16px;

              .storage-overview-metric {
                display: flex;
                flex-direction: column;
                align-items: flex-start;
                min-width: 0;
                gap: 5px;

                strong {
                  max-width: 100%;
                  color: var(--el-text-color-primary);
                  font-size: 14px;
                  font-weight: 500;
                  font-variant-numeric: tabular-nums;
                  line-height: 1.4;
                  overflow-wrap: anywhere;
                }

                span {
                  color: var(--el-text-color-secondary);
                  font-size: 11px;
                  line-height: 1.5;
                }
              }
            }

            .storage-overview-error {
              margin-top: 8px;
              color: var(--el-color-warning);
              font-size: 12px;
            }
          }
        }
      }

      .main {
        flex: 1;
        display: flex;
        flex-direction: column;
        border-left: 1px solid var(--el-border-color-light);

        .head {
          display: flex;
          align-items: center;
          height: 50px;
          padding: 0 15px;
          margin-top: 5px;

          .file-more-action {
            margin-left: 10px;
          }
        }

        .listview-container {
          min-height: 0;
          flex: 1;
          position: relative;

          .listview {
            position: absolute;
            inset: 0;
            bottom: 10px;

            .listview-inner {
              padding: 10px 15px;
              display: flex;
              flex-direction: row;
              flex-wrap: wrap;
              align-content: flex-start;
              column-gap: 12px;
              row-gap: 12px;
            }

            .item {
              --file-card-size: 144px;
              display: flex;
              flex-direction: column;
              width: var(--file-card-size);

              &.image-picker-card {
                --file-card-size: 176px;

                &:hover .item-content {
                  transform: none;
                }
              }

              &:hover {
                .fn {
                  animation: item-hover-show 0.5s;
                  animation-fill-mode: forwards;
                }

                .item-content {
                  transform: scale(1.05);
                }
              }

              .item-content {
                display: flex;
                flex-direction: column;
                width: 100%;
                height: var(--file-card-size);
                box-sizing: border-box;
                border: 1px solid transparent;
                position: relative;
                transition: all 0.3s;

                &.image-picker-item {
                  overflow: hidden;
                  border: 2px solid transparent;
                  border-radius: 10px;
                  background: var(--el-bg-color);
                  cursor: pointer;
                  transition: box-shadow 280ms ease;

                  &:hover {
                    box-shadow: 0 6px 16px rgb(15 23 42 / 10%);
                  }
                  &.image-picker-item-checked {
                    border-color: var(--el-color-primary);
                  }
                  &:focus-visible {
                    outline: 2px solid var(--el-color-primary);
                  }

                  .img,
                  .image-picker-placeholder {
                    height: 100%;
                    border-radius: 0;
                    background: var(--el-fill-color-lighter);
                  }
                  .image-picker-placeholder {
                    display: grid;
                    place-items: center;
                    color: var(--el-text-color-secondary);
                    font-size: 14px;
                  }
                  .image-picker-video-preview {
                    height: 100%;
                    border-radius: 0;
                  }
                  .image-picker-video-preview .img {
                    height: 100%;
                    border-radius: 0;
                  }
                  .image-picker-actions {
                    position: absolute;
                    right: 0;
                    bottom: 0;
                    left: 0;
                    z-index: 4;
                    display: flex;
                    height: 0;
                    align-items: center;
                    justify-content: center;
                    gap: 14px;
                    overflow: hidden;
                    background: linear-gradient(
                      to bottom,
                      rgb(15 23 42 / 8%),
                      rgb(15 23 42 / 88%)
                    );
                    opacity: 0;
                    transition:
                      height 240ms ease,
                      opacity 240ms ease;
                  }
                  &:hover .image-picker-actions,
                  &:focus-within .image-picker-actions {
                    height: 22px;
                    opacity: 1;
                  }
                  .image-picker-action {
                    display: flex;
                    width: 14px;
                    height: 22px;
                    align-items: center;
                    justify-content: center;
                    padding: 0;
                    border: 0;
                    background: transparent;
                    color: #fff;
                    font-size: 14px;
                    cursor: pointer;
                  }
                  .image-picker-action:hover {
                    opacity: 0.8;
                  }
                }

                .img {
                  width: 100%;
                  height: 100%;
                  background-color: #f1f1f1;
                  object-fit: cover;
                  border-radius: 8px;
                }

                .video-type {
                  height: 100%;
                  position: relative;
                  border-radius: 8px;
                  overflow: hidden;
                  cursor: pointer;

                  .img {
                    width: 100%;
                    height: 100%;
                    object-fit: cover;
                    border-radius: 8px;
                  }

                  .video-no-cover {
                    width: 100%;
                    height: 100%;
                    background-color: #1a1a2e;
                  }

                  .video-play-mask {
                    position: absolute;
                    inset: 0;
                    background-color: rgba(0, 0, 0, 0.3);
                    border-radius: 8px;
                  }

                  .video-play-icon {
                    position: absolute;
                    top: 50%;
                    left: 50%;
                    transform: translate(-50%, -50%);
                    width: 36px;
                    height: 36px;
                    border-radius: 50%;
                    background-color: rgba(255, 255, 255, 0.35);
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    transition: background-color 0.2s;

                    &:hover {
                      background-color: rgba(255, 255, 255, 0.55);
                    }
                  }
                }

                .file-icon-type {
                  height: 100%;
                  background-color: rgb(244, 244, 244);
                  display: flex;
                  align-items: center;
                  justify-content: center;
                  border-radius: 8px;
                  cursor: pointer;
                  transition: all 0.3s;

                  &:hover {
                    transform: scale(1.05);
                  }

                  .file-icon-img {
                    width: 80px;
                    height: 80px;
                    object-fit: contain;
                  }
                }

                .other-type {
                  height: 100%;
                  background-color: rgb(244, 244, 244);
                  display: flex;
                  flex-direction: column;
                  justify-content: center;
                  align-items: center;
                  border-radius: 8px;

                  .label {
                    font-size: 12px;
                    color: #8d8d8d;
                  }
                }

                .name {
                  margin-top: 10px;
                  font-size: 14px;
                  color: #333;
                }

                .select-mask {
                  position: absolute;
                  inset: 0;
                  z-index: 1;
                  border-radius: 8px;
                  background: rgb(15 23 42 / 8%);
                  cursor: pointer;
                  transition: background-color 200ms ease;

                  &.select-mask-active {
                    background: rgb(15 23 42 / 18%);
                    box-shadow: inset 0 0 0 2px var(--el-color-primary);
                  }
                }

                .file-meta {
                  position: absolute;
                  top: 7px;
                  left: 7px;
                  z-index: 2;
                  display: flex;
                  align-items: center;
                  gap: 5px;
                  max-width: calc(100% - 40px);

                  .file-size {
                    min-width: 0;
                    overflow: hidden;
                    text-overflow: ellipsis;
                    padding: 2px 5px;
                    border-radius: 4px;
                    background: rgb(15 23 42 / 70%);
                    color: #fff;
                    font-size: 10px;
                    line-height: 16px;
                    white-space: nowrap;
                    pointer-events: none;
                  }

                  .private-badge {
                    display: inline-flex;
                    flex-shrink: 0;
                    width: 20px;
                    height: 20px;
                    align-items: center;
                    justify-content: center;
                    border-radius: 4px;
                    background: rgb(15 23 42 / 70%);
                    color: #fff;
                    font-size: 12px;
                  }
                }

                .checked-mark,
                .file-delete {
                  position: absolute;
                  right: 7px;
                  z-index: 3;
                  display: flex;
                  width: 20px;
                  height: 20px;
                  align-items: center;
                  justify-content: center;
                  padding: 0;
                  border: 0;
                  background: rgb(15 23 42 / 55%);
                  color: #fff;
                  font-size: 12px;
                  cursor: pointer;
                  transition: background-color 200ms ease;

                  &:focus-visible {
                    outline: 2px solid var(--el-color-primary);
                    outline-offset: 2px;
                  }
                }

                .checked-mark {
                  top: 7px;
                  border-radius: 50%;

                  &:hover,
                  &.checked {
                    background: var(--el-color-primary);
                  }
                }

                .file-delete {
                  bottom: 7px;
                  border-radius: 4px;

                  &:hover {
                    background: var(--el-color-danger);
                  }
                }

                .fn {
                  position: absolute;
                  z-index: 4;
                  left: 0;
                  right: 0;
                  bottom: 0;
                  display: flex;
                  justify-content: center;
                  align-items: center;
                  column-gap: 10px;
                  border-bottom-left-radius: 8px;
                  border-bottom-right-radius: 8px;
                  opacity: 0;
                  height: 0;
                  transition: all 0.2s;
                  background-color: var(--el-color-primary);
                  overflow: hidden;

                  .cover-preview-action {
                    display: inline-flex;
                    align-items: center;
                    justify-content: center;
                    padding: 0;
                    border: 0;
                    background: transparent;
                    color: #fff;
                    font-size: 12px;
                    cursor: pointer;

                    &:hover {
                      opacity: 0.8;
                    }
                    &:focus-visible {
                      outline: 1px solid #fff;
                      outline-offset: 2px;
                    }
                  }

                  .icon {
                    cursor: pointer;
                    user-select: none;

                    &:hover {
                      opacity: 0.8;
                    }

                    &:active {
                      opacity: 0.6;
                      transform: scale(0.95);
                    }
                  }

                  .tag {
                    font-size: 10px;
                    font-weight: 500;
                    cursor: pointer;
                    user-select: none;
                    transition: all 0.2s;
                    color: #fff;

                    &:hover {
                      opacity: 0.8;
                    }

                    &:active {
                      opacity: 0.6;
                      transform: scale(0.95);
                    }
                  }
                }
              }

              .item-content-active {
                border-color: var(--el-color-primary);
              }
            }
          }
        }
      }
    }

    .loading-box {
      position: absolute;
      inset: 0;
      z-index: 1;
      display: flex;
      justify-content: center;
      align-items: center;

      .box {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        transition: all 0.3s ease-in-out;
      }

      .loading-text {
        font-size: 14px;
        color: #8d8d8d;
        margin-top: 60px;
      }

      .container {
        width: 100%;
        display: flex;
        justify-content: center;
        align-items: center;
      }

      .tree {
        position: relative;
        width: 50px;
        height: 50px;
        transform-style: preserve-3d;
        transform: rotateX(-20deg) rotateY(30deg);
        animation: treeAnimate 5s linear infinite;
      }

      @keyframes treeAnimate {
        0% {
          transform: rotateX(-20deg) rotateY(360deg);
        }

        100% {
          transform: rotateX(-20deg) rotateY(0deg);
        }
      }

      .tree div {
        position: absolute;
        top: -50px;
        left: 0;
        width: 100%;
        height: 100%;
        transform-style: preserve-3d;
        transform: translateY(calc(25px * var(--x))) translateZ(0px);
      }

      .tree div.branch span {
        position: absolute;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: linear-gradient(90deg, #69c069, #77dd77);
        clip-path: polygon(50% 0%, 0% 100%, 100% 100%);
        border-bottom: 5px solid #00000019;
        transform-origin: bottom;
        transform: rotateY(calc(90deg * var(--i))) rotateX(30deg)
          translateZ(28.5px);
      }

      .tree div.stem span {
        position: absolute;
        top: 110px;
        left: calc(50% - 7.5px);
        width: 15px;
        height: 50%;
        background: linear-gradient(90deg, #bb4622, #df7214);
        border-bottom: 5px solid #00000019;
        transform-origin: bottom;
        transform: rotateY(calc(90deg * var(--i))) translateZ(7.5px);
      }

      .shadow {
        position: absolute;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: rgba(0, 0, 0, 0.4);
        filter: blur(20px);
        transform-style: preserve-3d;
        transform: rotateX(90deg) translateZ(-65px);
      }
    }
  }
}

@keyframes item-hover-show {
  0% {
    opacity: 0;
    height: 0;
  }

  100% {
    opacity: 1;
    height: 22px;
  }
}

.loading-box-shrink {
  transform: scale(0.8);
  opacity: 0;
}

.upload-task-badge {
  :deep(.el-badge__content) {
    top: -4px;
  }
}

.upload-task-list {
  max-height: 360px;
  overflow-y: auto;
  margin: -12px;

  .upload-task-item {
    padding: 10px 16px;
    border-bottom: 1px solid #f5f5f5;

    &:last-child {
      border-bottom: none;
    }

    .upload-task-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
    }

    .upload-task-title {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
      flex: 1;
    }

    .upload-task-extra {
      display: flex;
      align-items: center;
      gap: 4px;
      flex-shrink: 0;
      font-size: 11px;
      color: #909399;
    }

    .upload-task-size {
      color: #909399;
    }

    .upload-task-divider {
      color: #dcdfe6;
    }

    .upload-task-speed {
      color: #409eff;
      min-width: 55px;
      text-align: right;
    }

    .upload-task-status-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      flex-shrink: 0;

      &.uploading {
        background-color: #409eff;
        animation: dot-pulse 1.5s ease-in-out infinite;
      }

      &.success {
        background-color: #67c23a;
      }

      &.error {
        background-color: #f56c6c;
      }
    }

    .upload-task-name {
      font-size: 13px;
      color: #303133;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    .upload-task-body {
      margin-top: 6px;
      padding-left: 16px;

      .upload-task-done {
        font-size: 12px;
        color: #67c23a;
      }

      .upload-task-error {
        font-size: 12px;
        color: #f56c6c;
      }
    }

    .upload-task-cancel {
      color: #c0c4cc;
      cursor: pointer;
      flex-shrink: 0;
      margin-left: 4px;
      transition: color 0.2s;

      &:hover {
        color: #f56c6c;
      }
    }
  }

  :deep(.el-progress-bar__inner) {
    transition-duration: 0s !important;
  }
}

@keyframes dot-pulse {
  0%,
  100% {
    opacity: 1;
  }

  50% {
    opacity: 0.4;
  }
}

.upload-task-item {
  :deep(.el-progress-bar__inner) {
    transition-duration: 0s !important;
  }
}

.upload-form {
  margin-top: 10px;

  .cover-tip {
    font-size: 11px;
    color: var(--el-color-warning);
    line-height: 1.4;
    margin-top: 2px;
  }

  .cover-picker {
    display: flex;
    align-items: center;

    .cover-picker-selected {
      display: flex;
      align-items: center;
      gap: 4px;
    }
  }

  .cover-preview-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    z-index: 9999;
    display: flex;
    align-items: center;
    justify-content: center;

    .cover-preview-content {
      position: relative;

      .cover-preview-close {
        position: absolute;
        top: -30px;
        right: 0;
        color: #fff;
        font-size: 22px;
        cursor: pointer;

        &:hover {
          opacity: 0.8;
        }
      }

      .cover-preview-img {
        max-width: 90vw;
        max-height: 85vh;
        object-fit: contain;
        border-radius: 4px;
      }
    }
  }
}

.video-preview-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;

  .video-preview-content {
    position: relative;

    .video-preview-close {
      position: absolute;
      top: -30px;
      right: 0;
      color: #fff;
      font-size: 22px;
      cursor: pointer;

      &:hover {
        opacity: 0.8;
      }
    }

    .video-preview-player {
      max-width: 90vw;
      max-height: 85vh;
      border-radius: 4px;
    }
  }
}

.file-info-content {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: min(60vh, 420px);
  overflow-y: auto;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }

  .file-info-row {
    display: flex;
    gap: 10px;
    align-items: baseline;
    line-height: 1.5;

    > span {
      flex: 0 0 76px;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    .file-permission-value {
      flex: 1;
      min-width: 0;

      .file-permission-current {
        display: flex;
        align-items: baseline;
        gap: 6px;

        .el-button {
          flex-shrink: 0;
          height: 22px;
          padding: 0 6px;
        }
      }

      .file-permission-editor {
        display: flex;
        flex-direction: column;
        gap: 4px;
        margin-top: 6px;

        .el-select {
          width: 100%;
        }

        .file-permission-actions {
          display: flex;
          align-items: center;
          gap: 4px;

          .el-button {
            margin: 0;
            padding: 0 8px;
          }
        }
      }
    }

    strong {
      flex: 1;
      min-width: 0;
      color: var(--el-text-color-primary);
      font-size: 12px;
      font-weight: 400;
      overflow-wrap: anywhere;
      white-space: normal;
    }
  }
}
</style>
