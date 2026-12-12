<template>
  <div class="page">
    <div class="gallery-container">
      <template v-if="isLoad">
        <div v-if="tabs.length > 0" class="gallery-tabs">
          <el-tabs
            class="gallery-tab-box"
            v-model="tabActive"
            @tab-click="handleTabClick"
          >
            <el-tab-pane
              v-for="(item, index) in tabs"
              :key="item.id"
              :name="index"
            >
              <template #label>
                <div class="gallery-tab-item">
                  <span>{{ item.label }}</span>
                </div>
              </template>
            </el-tab-pane>
          </el-tabs>
          <div class="gallery-tab-actions">
            <el-tooltip content="添加分类" placement="top">
              <button
                class="gallery-icon-button gallery-tab-add"
                type="button"
                aria-label="添加分类"
                @click.stop="openAddTopCategory"
              >
                <el-icon size="16">
                  <CirclePlus />
                </el-icon>
              </button>
            </el-tooltip>
          </div>
        </div>

        <div class="gallery-content">
          <div v-if="!isEmptyTab" class="gallery-aside">
            <div class="gallery-group-list-container">
              <el-scrollbar class="gallery-group-list">
                <div
                  v-for="group in visibleGroupList"
                  :key="group.node.id"
                  class="gallery-group-item"
                  :class="{ 'is-active': group.node.id === asideActive }"
                  :style="{ paddingLeft: `${12 + 18 * (group.level - 1)}px` }"
                  role="button"
                  tabindex="0"
                  :aria-label="`切换到分组：${group.node.label}`"
                  @click.stop="handleGroupClick(group.node)"
                  @keydown.enter.prevent="handleGroupClick(group.node)"
                  @keydown.space.prevent="handleGroupClick(group.node)"
                >
                  <el-icon
                    v-if="group.node.children && group.node.children.length > 0"
                    class="gallery-group-caret"
                    :class="{ 'is-open': group.node.show }"
                    role="button"
                    tabindex="0"
                    :aria-label="group.node.show ? '收起分组' : '展开分组'"
                    @click.stop="handleToggleGroup(group.node)"
                    @keydown.enter.stop.prevent="handleToggleGroup(group.node)"
                    @keydown.space.stop.prevent="handleToggleGroup(group.node)"
                  >
                    <CaretRight />
                  </el-icon>
                  <div v-else class="gallery-group-caret-placeholder"></div>
                  <f-svg-icon name="folder" size="20" />
                  <span class="gallery-group-label" :title="group.node.label">{{
                    group.node.label
                  }}</span>
                  <el-tooltip
                    v-if="group.node.key === allGroupKey"
                    content="添加分组"
                    placement="top"
                  >
                    <button
                      class="gallery-group-icon-button gallery-group-add"
                      type="button"
                      aria-label="添加分组"
                      @click.stop="openAddFolder()"
                    >
                      <el-icon>
                        <CirclePlus />
                      </el-icon>
                    </button>
                  </el-tooltip>
                  <el-dropdown v-else trigger="click">
                    <button
                      class="gallery-group-icon-button gallery-group-more"
                      type="button"
                      aria-label="更多分组操作"
                      @click.stop
                    >
                      <el-icon>
                        <MoreFilled />
                      </el-icon>
                    </button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item @click="handlerAddFolder(group.node)"
                          >添加目录</el-dropdown-item
                        >
                        <el-dropdown-item @click="handlerEditFolder(group.node)"
                          >命名目录</el-dropdown-item
                        >
                        <el-dropdown-item @click="handlerDelFolder(group.node)"
                          >删除目录</el-dropdown-item
                        >
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
              </el-scrollbar>
            </div>
            <div class="gallery-capacity-footer">
              <div class="gallery-capacity-icon">
                <f-svg-icon
                  name="m-file-manage"
                  size="16"
                  color="var(--el-color-primary)"
                />
              </div>
              <div class="gallery-capacity-info">
                <div class="gallery-capacity-title-row">
                  <div class="gallery-capacity-label">云空间</div>
                  <el-button
                    class="gallery-capacity-expand"
                    link
                    @click="openCapacityExpansion"
                  >
                    扩容
                    <el-icon class="gallery-capacity-expand-icon" size="12">
                      <ArrowRight />
                    </el-icon>
                  </el-button>
                </div>
                <div class="gallery-capacity-progress">
                  <el-progress
                    :percentage="userSpacePercent"
                    :show-text="false"
                    :stroke-width="6"
                  />
                  <div class="gallery-capacity-value">{{ userSpaceText }}</div>
                </div>
              </div>
            </div>
          </div>

          <div class="gallery-main">
            <div class="gallery-head">
              <div class="gallery-head-left">
                <el-button
                  v-if="!isEmptyTab"
                  type="primary"
                  :disabled="!currentTabItem"
                  @click="handlerUpFile(queryDirs())"
                >
                  本地上传
                </el-button>
                <template v-if="contents.length > 0">
                  <el-button
                    type="danger"
                    plain
                    :disabled="selectedContentCount === 0"
                    @click="handlerBatchDelContent"
                  >
                    {{
                      selectedContentCount > 0
                        ? `删除已选 ${selectedContentCount} 项`
                        : "删除"
                    }}
                  </el-button>
                  <el-checkbox
                    v-model="isContentChecked"
                    class="gallery-select-switch"
                    size="large"
                    label="选择"
                  />
                </template>
              </div>
              <div class="gallery-head-spacer"></div>
              <div class="gallery-head-right">
                <el-popover
                  placement="bottom-end"
                  :width="340"
                  trigger="click"
                  v-if="uploadTasks.length > 0"
                >
                  <template #reference>
                    <button
                      class="gallery-icon-button gallery-head-icon"
                      type="button"
                      aria-label="查看上传任务"
                    >
                      <el-badge
                        :value="uploadingCount"
                        :hidden="uploadingCount === 0"
                        class="gallery-upload-task-badge"
                      >
                        <el-icon size="18">
                          <UploadFilled />
                        </el-icon>
                      </el-badge>
                    </button>
                  </template>
                  <div class="gallery-upload-task-list">
                    <div
                      class="gallery-upload-task-item"
                      v-for="task in uploadTasks"
                      :key="task.id"
                    >
                      <div class="gallery-upload-task-header">
                        <div class="gallery-upload-task-title">
                          <div
                            class="gallery-upload-task-status-dot"
                            :class="task.status"
                          ></div>
                          <span
                            class="gallery-upload-task-name"
                            :title="task.params.file_name"
                          >
                            {{ task.params.file_name }}
                          </span>
                        </div>
                        <div class="gallery-upload-task-extra">
                          <span class="gallery-upload-task-size">{{
                            formatBytes(task.file.size)
                          }}</span>
                          <span
                            v-if="task.status === 'uploading'"
                            class="gallery-upload-task-speed"
                          >
                            {{ task.speed || "计算中..." }}
                          </span>
                          <button
                            v-if="task.status !== 'success'"
                            class="gallery-upload-task-cancel"
                            type="button"
                            :aria-label="
                              task.status === 'uploading'
                                ? '取消上传任务'
                                : '移除上传任务'
                            "
                            @click="
                              task.status === 'uploading'
                                ? onCancelUploadTask(task)
                                : removeUploadTask(task.id)
                            "
                          >
                            <el-icon size="16">
                              <Close />
                            </el-icon>
                          </button>
                        </div>
                      </div>
                      <div class="gallery-upload-task-body">
                        <el-progress
                          v-if="task.status === 'uploading'"
                          :percentage="task.progress"
                          :stroke-width="4"
                          :format="(p: number) => p + '%'"
                          color="#409eff"
                        />
                        <div
                          v-else-if="task.status === 'success'"
                          class="gallery-upload-task-done"
                          >上传完成</div
                        >
                        <div
                          v-else-if="task.status === 'pending'"
                          class="gallery-upload-task-pending"
                          >等待上传</div
                        >
                        <div v-else class="gallery-upload-task-error">{{
                          task.errorMsg || "上传失败"
                        }}</div>
                      </div>
                    </div>
                  </div>
                </el-popover>
                <button
                  v-if="oldGroupItem"
                  class="gallery-icon-button gallery-head-icon"
                  type="button"
                  aria-label="刷新当前分组"
                  @click="refreshGroupChange"
                >
                  <el-icon size="18">
                    <Refresh />
                  </el-icon>
                </button>
                <el-popover placement="bottom" :width="200" trigger="click">
                  <template #reference>
                    <button
                      class="gallery-icon-button gallery-head-icon"
                      type="button"
                      aria-label="复制路径设置"
                    >
                      <el-icon size="18">
                        <Tools />
                      </el-icon>
                    </button>
                  </template>
                  <el-form label-width="auto">
                    <el-form-item
                      label="复制完整文件路径"
                      style="margin-bottom: 0"
                    >
                      <el-switch v-model="isCcopyFullPath" />
                    </el-form-item>
                  </el-form>
                </el-popover>
              </div>
            </div>

            <div class="gallery-file-area" v-loading="mainLoading">
              <div class="gallery-list-container" v-if="contents.length > 0">
                <el-scrollbar class="gallery-list" @end-reached="onEndReached">
                  <div class="gallery-list-inner">
                    <div
                      class="gallery-file-item animation-show"
                      v-for="(item, index) in contents"
                      :key="item.data.id || index"
                    >
                      <div class="gallery-file-card">
                        <button
                          v-if="item.data.mime_type?.startsWith('image/')"
                          class="gallery-preview-button"
                          type="button"
                          :aria-label="`预览图片：${item.data.file_name || '-'}`"
                          @click="onImagePreview(item)"
                        >
                          <el-image
                            :src="item.previewUrl"
                            fit="cover"
                            class="gallery-file-img"
                            lazy
                          />
                        </button>

                        <button
                          v-else-if="item.data.mime_type?.startsWith('video/')"
                          class="gallery-preview-button gallery-video-type"
                          type="button"
                          :aria-label="`预览视频：${item.data.file_name || '-'}`"
                          @click="onVideoPreview(item)"
                        >
                          <el-image
                            v-if="
                              item.data.cover_preview_url ||
                              item.data.cover_presigned_url ||
                              item.data.cover_url
                            "
                            :src="
                              item.data.cover_preview_url ||
                              item.data.cover_presigned_url ||
                              fileBaseUrl + item.data.cover_url
                            "
                            fit="cover"
                            class="gallery-file-img"
                            lazy
                          />
                          <div v-else class="gallery-video-no-cover"></div>
                          <div class="gallery-video-play-mask"></div>
                          <div class="gallery-video-play-icon">
                            <svg viewBox="0 0 24 24" width="28" height="28">
                              <path d="M8 5v14l11-7z" fill="#fff" />
                            </svg>
                          </div>
                        </button>

                        <button
                          v-else-if="item.iconName"
                          class="gallery-preview-button gallery-file-icon-type"
                          type="button"
                          :aria-label="`打开文件预览：${item.data.file_name || '-'}`"
                          @click="onFilePreview(item)"
                        >
                          <img
                            :src="`${baseAssetUrl}svg/${item.iconName}.svg`"
                            class="gallery-file-icon-img"
                          />
                        </button>

                        <div v-else class="gallery-other-type">
                          <span class="gallery-other-label">不支持预览</span>
                          <span class="gallery-other-label">{{
                            item.suffix
                          }}</span>
                        </div>

                        <div
                          v-if="isContentChecked"
                          class="gallery-select-mask"
                          :class="{ 'is-active': item.checked }"
                          role="checkbox"
                          tabindex="0"
                          :aria-checked="item.checked"
                          :aria-label="`${item.checked ? '取消选择' : '选择'}文件：${item.data.file_name || '-'}`"
                          @click.stop="selectItem(item)"
                          @keydown.enter.stop.prevent="selectItem(item)"
                          @keydown.space.stop.prevent="selectItem(item)"
                        >
                          <el-checkbox
                            :model-value="item.checked"
                            size="small"
                            class="gallery-select-checkbox"
                            @click.stop
                            @change="selectItem(item)"
                          />
                          <el-icon
                            class="gallery-select-icon"
                            v-if="item.checked"
                          >
                            <Check />
                          </el-icon>
                        </div>

                        <div
                          class="gallery-size-mask"
                          :class="{
                            'is-dark':
                              !item.data.mime_type?.startsWith('image/') &&
                              !item.data.mime_type?.startsWith('video/'),
                          }"
                        >
                          <span class="gallery-size-text">{{
                            item.sizeText
                          }}</span>
                        </div>

                        <el-tooltip
                          v-if="item.data.acl === 'private'"
                          content="私有"
                          placement="top"
                        >
                          <span
                            class="gallery-private-badge"
                            :class="{ 'is-selecting': isContentChecked }"
                            aria-label="私有"
                          >
                            <el-icon><Lock /></el-icon>
                          </span>
                        </el-tooltip>

                        <div
                          class="gallery-file-actions"
                          v-if="!isContentChecked"
                          @click.stop
                        >
                          <el-tooltip content="下载文件" placement="top">
                            <button
                              class="gallery-file-action"
                              type="button"
                              aria-label="下载文件"
                              @click="fileDownload(item)"
                            >
                              <f-svg-icon
                                color="var(--el-color-white)"
                                size="12"
                                name="download"
                              />
                            </button>
                          </el-tooltip>
                          <el-tooltip
                            content="复制文件"
                            placement="top"
                            v-if="item.isCopyable"
                          >
                            <button
                              class="gallery-file-action"
                              type="button"
                              aria-label="复制文件"
                              @click="copyFile(item)"
                            >
                              <f-svg-icon
                                color="var(--el-color-white)"
                                size="12"
                                name="copy"
                              />
                            </button>
                          </el-tooltip>
                          <el-tooltip content="复制地址" placement="top">
                            <button
                              class="gallery-file-action"
                              type="button"
                              aria-label="复制文件地址"
                              @click="copyDir(item)"
                            >
                              <f-svg-icon
                                color="var(--el-color-white)"
                                size="12"
                                name="copy-text"
                              />
                            </button>
                          </el-tooltip>
                          <el-tooltip content="删除文件" placement="top">
                            <button
                              class="gallery-file-action"
                              type="button"
                              aria-label="删除文件"
                              @click="handlerDelContent(item)"
                            >
                              <f-svg-icon
                                color="var(--el-color-white)"
                                size="12"
                                name="delete"
                              />
                            </button>
                          </el-tooltip>
                          <el-popover
                            title="文件详情"
                            trigger="click"
                            placement="top-start"
                            :width="300"
                          >
                            <template #reference>
                              <button
                                class="gallery-file-action"
                                type="button"
                                aria-label="查看文件详情"
                              >
                                <f-svg-icon
                                  color="var(--el-color-white)"
                                  size="12"
                                  name="detail"
                                />
                              </button>
                            </template>
                            <template #default>
                              <div class="gallery-file-detail">
                                <div class="gallery-file-detail-item">
                                  <p class="gallery-file-detail-label"
                                    >文件名称</p
                                  >
                                  <p class="gallery-file-detail-value">{{
                                    item.data.file_name || "-"
                                  }}</p>
                                </div>
                                <div class="gallery-file-detail-item">
                                  <p class="gallery-file-detail-label"
                                    >文件路径</p
                                  >
                                  <p class="gallery-file-detail-value">{{
                                    item.data.storage_key
                                  }}</p>
                                </div>
                                <div class="gallery-file-detail-item">
                                  <p class="gallery-file-detail-label"
                                    >文件MD5</p
                                  >
                                  <p class="gallery-file-detail-value">{{
                                    item.data.etag
                                  }}</p>
                                </div>
                                <div class="gallery-file-detail-item">
                                  <p class="gallery-file-detail-label"
                                    >文件大小</p
                                  >
                                  <p class="gallery-file-detail-value">{{
                                    item.sizeText
                                  }}</p>
                                </div>
                                <div
                                  class="gallery-file-detail-item"
                                  v-if="item.data.create_time"
                                >
                                  <p class="gallery-file-detail-label"
                                    >上传时间</p
                                  >
                                  <p class="gallery-file-detail-value">
                                    {{
                                      dayjs(item.data.create_time).format(
                                        "YYYY-MM-DD HH:mm:ss",
                                      )
                                    }}
                                  </p>
                                </div>
                              </div>
                            </template>
                          </el-popover>
                        </div>
                      </div>
                      <div
                        class="gallery-file-name"
                        :title="item.data.file_name"
                        >{{ item.data.file_name || "-" }}</div
                      >
                    </div>
                  </div>
                </el-scrollbar>
              </div>
              <div class="gallery-empty" v-else-if="loadErrorInfo">
                <el-empty :description="`请求失败：${loadErrorInfo}`" />
              </div>
              <div
                class="gallery-empty gallery-empty-category"
                v-else-if="isEmptyTab"
              >
                <div class="gallery-unopened-empty">
                  <UnopenedGalleryIcon v-if="isEmptyTab" />
                  <div class="gallery-unopened-title">你还没有开通云空间</div>
                  <el-button type="primary" @click="openCloudSpaceOpenDialog"
                    >免费开通</el-button
                  >
                </div>
              </div>
              <div class="gallery-empty" v-else-if="isContentEmpty">
                <el-empty description="暂无文件资源" />
              </div>
            </div>
          </div>
        </div>
      </template>

      <div class="gallery-loading-box" v-if="!isLoad">
        <div class="gallery-loading-box-inner" :class="loadAnimationClass">
          <div class="gallery-loading-container">
            <div class="gallery-loading-tree">
              <div class="gallery-loading-branch" style="--x: 0">
                <span style="--i: 0"></span>
                <span style="--i: 1"></span>
                <span style="--i: 2"></span>
                <span style="--i: 3"></span>
              </div>
              <div class="gallery-loading-branch" style="--x: 1">
                <span style="--i: 0"></span>
                <span style="--i: 1"></span>
                <span style="--i: 2"></span>
                <span style="--i: 3"></span>
              </div>
              <div class="gallery-loading-branch" style="--x: 2">
                <span style="--i: 0"></span>
                <span style="--i: 1"></span>
                <span style="--i: 2"></span>
                <span style="--i: 3"></span>
              </div>
              <div class="gallery-loading-branch" style="--x: 3">
                <span style="--i: 0"></span>
                <span style="--i: 1"></span>
                <span style="--i: 2"></span>
                <span style="--i: 3"></span>
              </div>
              <div class="gallery-loading-stem">
                <span style="--i: 0"></span>
                <span style="--i: 1"></span>
                <span style="--i: 2"></span>
                <span style="--i: 3"></span>
              </div>
              <span class="gallery-loading-shadow"></span>
            </div>
          </div>
          <span class="gallery-loading-text">配置加载中...</span>
        </div>
      </div>

      <el-dialog
        v-model="showFolder"
        :title="folderDialogTitle"
        width="400px"
        append-to-body
      >
        <el-form
          ref="folderRuleFormRef"
          :model="folderForm"
          :rules="folderRules"
          label-width="80px"
        >
          <el-form-item :label="folderNameLabel" prop="name">
            <el-input
              v-model="folderForm.name"
              :placeholder="`请输入${folderNameLabel}`"
            />
          </el-form-item>
          <el-form-item label="排序" prop="sort">
            <el-input-number
              v-model="folderForm.sort"
              :min="0"
              :max="9999"
              style="width: 100%"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="showFolder = false">取消</el-button>
          <el-button type="primary" @click="addFolderSubmit">{{
            showFolderType === 0 ? "添加" : "保存"
          }}</el-button>
        </template>
      </el-dialog>

      <el-dialog
        v-model="showUploadDialog"
        title="上传文件"
        width="750px"
        append-to-body
      >
        <UploadFileSelector
          ref="uploadSelectorRef"
          v-model:files="uploadFileList"
          :accept="allowFileTypes.join(',')"
          :supportExts="supportFileExts"
          :maxCount="maxFileCount"
          :nativeMultiple="false"
          :maxFileSize="1024 * 1024 * 1024"
          boxSize="140px"
        />
        <el-form
          ref="uploadFormRef"
          :model="uploadForm"
          :rules="uploadFormRules"
          label-width="100px"
          class="gallery-upload-form"
        >
          <el-row :gutter="16">
            <el-col :span="12">
              <el-form-item
                v-if="isSingleUpload"
                label="文件名"
                prop="file_name"
              >
                <el-input
                  v-model="uploadForm.file_name"
                  placeholder="请输入文件名"
                />
              </el-form-item>
              <el-form-item v-else label="文件名称">
                <span class="gallery-upload-batch-tip"
                  >批量上传将分别使用每个文件的原始名称</span
                >
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="访问权限">
                <el-select v-model="uploadForm.acl" style="width: 100%">
                  <el-option label="公开" value="public-read" />
                  <el-option label="私有读写" value="private" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-alert
            v-if="uploadForm.acl === 'private'"
            title="私有读写的素材不能通过公开链接访问；用于公开展示或分享的图片、视频可能无法加载。"
            type="warning"
            :closable="false"
            show-icon
            class="gallery-acl-warning"
          />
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
              <el-form-item label="转WebP">
                <el-switch v-model="uploadForm.image_to_webp" />
              </el-form-item>
            </el-col>
            <el-col :span="12" v-if="isMediaFile">
              <el-form-item label="使用封面">
                <el-switch v-model="uploadForm.cover_enabled" />
                <div class="gallery-cover-tip" v-if="uploadForm.cover_enabled"
                  >默认取视频首帧</div
                >
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16" v-if="isMediaFile && uploadForm.cover_enabled">
            <el-col :span="12">
              <el-form-item label="自定义封面">
                <div class="gallery-cover-picker">
                  <el-button
                    size="small"
                    @click="triggerCoverInput"
                    v-if="!coverFile"
                    >选择图片</el-button
                  >
                  <div class="gallery-cover-picker-selected" v-else>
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
                    class="gallery-cover-input"
                    @change="onCoverInputChange"
                  />
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="压缩质量">
                <el-slider
                  size="small"
                  v-model="uploadForm.cover_quality"
                  :min="0.01"
                  :max="1"
                  :step="0.01"
                  :format-tooltip="
                    (value: number) => Math.round(value * 100) + '%'
                  "
                />
                <div class="gallery-cover-tip">数值越小压缩率越高</div>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16" v-if="isMediaFile && uploadForm.cover_enabled">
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

      <CloudSpaceOpenDialog
        v-model="cloudSpaceOpenShow"
        :loading="cloudSpaceOpenLoading"
        :show-first-expansion-coupon="showFirstExpansionCoupon"
        :first-expansion-offer="firstExpansionOffer"
        @confirm="submitCloudSpaceOpen"
      />

      <CapacityExpansionDialog v-model="capacityExpansionShow" />

      <el-image-viewer
        v-if="previewVisible"
        :url-list="[previewImageUrl]"
        @close="previewVisible = false"
        teleported
      />

      <div
        class="gallery-video-preview-overlay"
        v-if="previewVideoVisible"
        @click="previewVideoVisible = false"
      >
        <div class="gallery-video-preview-content" @click.stop>
          <button
            class="gallery-preview-close gallery-video-preview-close"
            type="button"
            aria-label="关闭视频预览"
            @click="previewVideoVisible = false"
          >
            <el-icon>
              <Close />
            </el-icon>
          </button>
          <video
            :src="previewVideoUrl"
            controls
            autoplay
            class="gallery-video-preview-player"
          />
        </div>
      </div>

      <div
        class="gallery-cover-preview-overlay"
        v-if="coverPreviewVisible"
        @click="coverPreviewVisible = false"
      >
        <div class="gallery-cover-preview-content" @click.stop>
          <button
            class="gallery-preview-close gallery-cover-preview-close"
            type="button"
            aria-label="关闭封面预览"
            @click="coverPreviewVisible = false"
          >
            <el-icon>
              <Close />
            </el-icon>
          </button>
          <img :src="coverUrl" class="gallery-cover-preview-img" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="gallery">
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import dayjs from "dayjs";
import { pinyin } from "pinyin-pro";
import UploadFileSelector from "@/components/UploadFileSelector/index.vue";
import type { UploadFileItem } from "@/components/UploadFileSelector/types";
import CapacityExpansionDialog from "./components/CapacityExpansionDialog.vue";
import CloudSpaceOpenDialog from "./components/CloudSpaceOpenDialog.vue";
import UnopenedGalleryIcon from "./components/UnopenedGalleryIcon.vue";
import { getAccountInfo } from "@/api/biz/accountInfo";
import {
  activateUserCloudStorage,
  createUserCloudFolder,
  deleteUserCloudFolder,
  getUserCloudFolderTree,
  getUserCloudStorageExpansionPackage,
  updateUserCloudFolder,
} from "@/api/biz/userCloudFolder";
import { getUserCloudSpace } from "@/api/biz/userCloudSpace";
import { listToTreeOptimized } from "@/utils/array";
import {
  allowFileTypes,
  maxFileCount,
  useGalleryFileManage,
  type GalleryFileItem,
} from "./modules/fileManage";
import { useUploadTask, type UploadTask } from "./modules/uploadTask";

interface DirectoryNode {
  id: number | string;
  parent_id?: number;
  key: string;
  label: string;
  sort?: number;
  created_at?: string;
  children?: DirectoryNode[];
  show?: boolean;
  lastActive?: number | string;
}

interface GroupViewItem {
  node: DirectoryNode;
  level: number;
}

interface FolderFormData {
  name: string;
  key: string;
  sort: number;
  parent_id?: number;
}

interface UserCloudSpaceData {
  quota?: number;
  used?: number;
}

interface UserAccountData {
  balance?: number;
}

interface CloudStorageExpansionPackageData {
  original_capacity?: number;
  gifted_capacity?: number;
  total_capacity?: number;
  price?: {
    original?: number;
    actual?: number;
  };
}

interface FirstExpansionOffer {
  costPower: number;
  originalCostPower: number;
  baseCapacity: string;
  expansionCapacity: string;
  totalCapacity: string;
}

interface CloudSpaceOpenConfirmPayload {
  useFirstExpansionOffer: boolean;
}

const baseAssetUrl = import.meta.env.BASE_URL;
const allGroupKey = "/";
const allGroupLabel = "全部";
const firstExpansionOffer = ref<FirstExpansionOffer>();
const userSpaceText = ref("暂无容量数据");
const computePowerBalance = ref(0);
const userSpaceUsed = ref(0);
const userSpaceQuota = ref(0);
const mimeMap: Record<string, string> = {
  "image/jpeg": "jpg",
  "image/png": "png",
  "image/jpg": "jpg",
  "image/webp": "webp",
  "image/gif": "gif",
  "image/svg+xml": "svg",
  "image/x-icon": "ico",
  "image/vnd.microsoft.icon": "ico",
  "video/mp4": "mp4",
  "video/webm": "webm",
};
const supportFileExts = allowFileTypes
  .map((mime: string) =>
    (mimeMap[mime] || mime.split("/").pop() || "").replace(/^\./, ""),
  )
  .filter((value): value is string => Boolean(value))
  .filter((value, index, arr) => arr.indexOf(value) === index);
const isIcoFile = (file?: File) =>
  Boolean(
    file &&
    (["image/x-icon", "image/vnd.microsoft.icon"].includes(file.type) ||
      /\.ico$/i.test(file.name)),
  );
const isEmptyTab = ref(false);
const isLoad = ref(false);
const loadAnimationClass = ref("");
const mainLoading = ref(false);
const uploadFileList = ref<UploadFileItem[]>([]);
const tabs = ref<DirectoryNode[]>([]);
const tabActive = ref(0);
let lastActive = -1;
const asideActive = ref<number | string>("");
const asideList = ref<DirectoryNode[]>([]);
const oldGroupItem = ref<DirectoryNode | null>(null);
const showFolder = ref(false);
const showFolderType = ref<0 | 1>(0);
const isTopCategoryAdd = ref(false);
let addFolderItem: DirectoryNode | null = null;
let editFolderItem: DirectoryNode | null = null;
const folderRuleFormRef = ref<FormInstance>();
const folderFormInit: FolderFormData = {
  name: "",
  key: "",
  sort: 0,
  parent_id: undefined,
};
const folderForm = reactive<FolderFormData>({ ...folderFormInit });
const folderRules = reactive<FormRules>({
  name: [
    { required: true, message: "请填写分组名称", trigger: "blur" },
    {
      validator: (_rule, value, callback) => {
        if (
          showFolderType.value === 0 &&
          !createFolderKeyByName(String(value || ""))
        ) {
          callback(new Error(`${folderNameLabel.value}需包含中文、英文或数字`));
          return;
        }
        callback();
      },
      trigger: "blur",
    },
  ],
});
const coverFile = ref<File | null>(null);
const coverUrl = ref("");
const coverPreviewVisible = ref(false);
const coverInputRef = ref<HTMLInputElement>();
const uploadFormRef = ref<FormInstance>();
const uploadFormRules = reactive<FormRules>({
  file_name: [
    {
      validator: (_rule, value, callback) => {
        if (uploadFileList.value.length === 1 && !String(value || "").trim()) {
          callback(new Error("请输入文件名"));
          return;
        }
        callback();
      },
      trigger: "blur",
    },
  ],
});
const previewImageUrl = ref("");
const previewVisible = ref(false);
const previewVideoUrl = ref("");
const previewVideoVisible = ref(false);
const capacityExpansionShow = ref(false);
const cloudSpaceOpenShow = ref(false);
const cloudSpaceOpenLoading = ref(false);

const {
  uploadTasks,
  uploadingCount,
  createUploadTasks,
  cancelUploadTask,
  removeUploadTask,
} = useUploadTask();

const {
  isContentEmpty,
  isContentChecked,
  isCcopyFullPath,
  contents,
  fileBaseUrl,
  queryFileList,
  handlerDelContent: deleteContent,
  handlerUpFile,
  handlerBatchDelContent: batchDeleteContent,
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
} = useGalleryFileManage({ loading: mainLoading });

const showFirstExpansionCoupon = computed(() => {
  if (!firstExpansionOffer.value) return false;
  return computePowerBalance.value >= firstExpansionOffer.value.costPower;
});
const currentTabItem = computed(() => tabs.value[tabActive.value]);
const userSpacePercent = computed(() => {
  if (userSpaceQuota.value <= 0) return 0;
  return Math.min(
    100,
    Math.round((userSpaceUsed.value / userSpaceQuota.value) * 100),
  );
});
const selectedContentCount = computed(
  () => contents.value.filter((item) => item.checked).length,
);
const visibleGroupList = computed<GroupViewItem[]>(() => {
  const result: GroupViewItem[] = [];
  const walk = (list: DirectoryNode[], level: number) => {
    list.forEach((node) => {
      result.push({ node, level });
      if (node.show && node.children && node.children.length > 0) {
        walk(node.children, level + 1);
      }
    });
  };
  walk(asideList.value, 1);
  return result;
});
const folderDialogTitle = computed(() => {
  if (showFolderType.value === 1) return "编辑分组";
  return isTopCategoryAdd.value ? "添加分类" : "添加分组";
});
const folderNameLabel = computed(() =>
  isTopCategoryAdd.value ? "分类名称" : "分组名称",
);
const isSingleUpload = computed(() => uploadFileList.value.length <= 1);
const isMediaFile = computed(() => {
  const item = uploadFileList.value[0];
  return (
    uploadFileList.value.length === 1 &&
    Boolean(item?.file.type.startsWith("video/"))
  );
});
const isImageFile = computed(() => {
  return uploadFileList.value.some(
    (item) => item.file.type.startsWith("image/") && !isIcoFile(item.file),
  );
});

watch(
  () => folderForm.name,
  (value) => {
    if (showFolderType.value !== 0) return;
    folderForm.key = createFolderKeyByName(value);
  },
);

watch(
  () => uploadFileList.value.map((fileItem) => fileItem.file.name),
  (names) => {
    if (names.length !== 1) {
      uploadForm.file_name = "";
      if (names.length > 1) clearCover();
      return;
    }
    let name = names[0];
    if (uploadForm.image_to_webp && isImageFile.value) {
      const lastDot = name.lastIndexOf(".");
      if (lastDot !== -1) name = name.substring(0, lastDot) + ".webp";
    }
    uploadForm.file_name = name;
  },
);

watch(
  () => uploadForm.image_to_webp,
  (value) => {
    const item = uploadFileList.value[0];
    if (!item || !isSingleUpload.value || !isImageFile.value) return;
    const original = item.file.name;
    if (value) {
      const lastDot = original.lastIndexOf(".");
      if (lastDot !== -1)
        uploadForm.file_name = original.substring(0, lastDot) + ".webp";
      return;
    }
    uploadForm.file_name = original;
  },
);

watch(showUploadDialog, (value) => {
  if (!value) {
    clearCover();
    uploadFileList.value = [];
  }
});

watch(isContentChecked, (value) => {
  if (value) return;
  contents.value.forEach((item) => {
    item.checked = false;
  });
});

watch(isMediaFile, (value) => {
  if (value) {
    uploadForm.cover_enabled = true;
    return;
  }
  clearCover();
});

const createFolderKeyByName = (name: string): string => {
  const chunks = name.trim().match(/[\u4e00-\u9fff]+|[a-zA-Z0-9]+/g) || [];
  return chunks
    .flatMap((chunk) => {
      if (!/^[\u4e00-\u9fff]+$/.test(chunk)) return [chunk.toLowerCase()];
      const value = pinyin(chunk, { toneType: "none", type: "array" });
      return Array.isArray(value) ? value : value.split(/\s+/);
    })
    .filter((value): value is string => Boolean(value))
    .join("-")
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/-+/g, "-")
    .replace(/^[-_]+|[-_]+$/g, "");
};

const onEndReached = (direction: string) => {
  if (direction === "bottom") loadMore();
};

const formatBytes = (bytes?: number): string => {
  if (!Number.isFinite(bytes) || bytes < 0) return "-";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let size = bytes as number;
  let unitIndex = 0;
  while (size >= 1024 && unitIndex < units.length - 1) {
    size = size / 1024;
    unitIndex++;
  }
  return `${Math.round(size)} ${units[unitIndex]}`;
};

const sortTree = (nodes: DirectoryNode[]) => {
  nodes.sort((a, b) => {
    const sortDiff = (b.sort || 0) - (a.sort || 0);
    if (sortDiff !== 0) return sortDiff;
    return (
      new Date(a.created_at || 0).getTime() -
      new Date(b.created_at || 0).getTime()
    );
  });
  nodes.forEach((node) => {
    if (node.children && node.children.length > 0) sortTree(node.children);
  });
};

const createAllGroupNode = (parent: DirectoryNode): DirectoryNode => ({
  id: `all-${parent.id}`,
  parent_id: parent.id as number,
  label: allGroupLabel,
  key: allGroupKey,
  children: [],
});

const activateTopCategory = async (newDir: DirectoryNode) => {
  newDir.children = [createAllGroupNode(newDir)];
  tabs.value.push(newDir);
  isEmptyTab.value = false;
  tabActive.value = tabs.value.length - 1;
  lastActive = -1;
  await initFileManage();
  await handleTabClick();
};

const buildTabsTree = (list: any[]): DirectoryNode[] => {
  const tree = listToTreeOptimized(list) as DirectoryNode[];
  sortTree(tree);
  tree.forEach((node) => {
    node.children = [createAllGroupNode(node), ...(node.children || [])];
  });
  return tree;
};

const handleToggleGroup = (item: DirectoryNode) => {
  item.show = !item.show;
};

const handleGroupClick = (item: DirectoryNode, refresh = false) => {
  if (asideActive.value === item.id && !refresh) return;
  oldGroupItem.value = item;
  asideActive.value = item.id;
  if (currentTabItem.value) {
    currentTabItem.value.lastActive = item.id;
  }
  isContentChecked.value = false;
  queryData();
};

const refreshGroupChange = () => {
  if (oldGroupItem.value) {
    handleGroupClick(oldGroupItem.value, true);
  }
};

const openCapacityExpansion = () => {
  capacityExpansionShow.value = true;
};

const openCloudSpaceOpenDialog = () => {
  loadUserAccountInfo();
  loadCloudStorageExpansionPackage();
  cloudSpaceOpenShow.value = true;
};

const handlerDelContent = async (item: GalleryFileItem) => {
  await deleteContent(item);
  loadUserCloudSpace();
};

const handlerBatchDelContent = async () => {
  await batchDeleteContent();
  loadUserCloudSpace();
};

const handleTabClick = async () => {
  await nextTick();
  if (tabActive.value === lastActive) return;
  lastActive = tabActive.value;
  const tab = currentTabItem.value;
  if (!tab) {
    asideList.value = [];
    asideActive.value = "";
    oldGroupItem.value = null;
    return;
  }
  asideList.value = tab.children || [];
  const lastGroup = tab.lastActive
    ? findNodeById(asideList.value, tab.lastActive)
    : null;
  const activeGroup = lastGroup || asideList.value[0] || null;
  asideActive.value = activeGroup?.id || "";
  oldGroupItem.value = activeGroup;
  queryData();
};

const openAddTopCategory = () => {
  showFolderType.value = 0;
  Object.assign(folderForm, folderFormInit);
  addFolderItem = null;
  editFolderItem = null;
  isTopCategoryAdd.value = true;
  folderForm.parent_id = undefined;
  showFolder.value = true;
};

const submitCloudSpaceOpen = async (payload?: CloudSpaceOpenConfirmPayload) => {
  if (cloudSpaceOpenLoading.value) return;
  cloudSpaceOpenLoading.value = true;
  try {
    await activateUserCloudStorage({
      use_expansion_package: !!payload?.useFirstExpansionOffer,
    });
    await loadDirectoryTree();
    await loadUserCloudSpace();
    cloudSpaceOpenShow.value = false;
    showToastOk("云空间开通成功");
  } catch (error: any) {
    showToastFail(error.err_msg || error.msg || "开通失败");
  } finally {
    cloudSpaceOpenLoading.value = false;
  }
};

const openAddFolder = (item: DirectoryNode | null = null) => {
  const tab = currentTabItem.value;
  if (!tab && !item) {
    openAddTopCategory();
    return;
  }
  showFolderType.value = 0;
  Object.assign(folderForm, folderFormInit);
  addFolderItem = item && item.key !== allGroupKey ? item : null;
  editFolderItem = null;
  isTopCategoryAdd.value = false;
  folderForm.parent_id = (addFolderItem?.id ?? tab?.id) as number | undefined;
  showFolder.value = true;
};

const openEditFolderDialog = (item: DirectoryNode) => {
  showFolderType.value = 1;
  isTopCategoryAdd.value = false;
  editFolderItem = item;
  folderForm.name = item.label;
  folderForm.key = item.key;
  folderForm.sort = item.sort || 0;
  folderForm.parent_id = item.parent_id;
  showFolder.value = true;
};

const handlerAddFolder = (item: DirectoryNode) => {
  openAddFolder(item);
};

const handlerEditFolder = (item: DirectoryNode) => {
  openEditFolderDialog(item);
};

const handlerDelFolder = async (item: DirectoryNode) => {
  try {
    await ElMessageBox.confirm("确认删除该分组？删除后不可恢复。", "确认删除", {
      confirmButtonText: "确认删除",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch {
    return;
  }

  showLoading("删除中...");
  try {
    await deleteUserCloudFolder(item.id as number);
    removeNodeFromTree(asideList.value, item.id);
    const activeGroup = asideList.value[0] || null;
    asideActive.value = activeGroup?.id || "";
    oldGroupItem.value = activeGroup;
    showToastOk("删除成功");
    queryData();
  } catch (error: any) {
    showToastFail(error.err_msg || error.msg || "删除失败");
  } finally {
    hideLoading();
  }
};

const addFolderSubmit = async () => {
  const valid = await folderRuleFormRef.value?.validate().catch(() => false);
  if (!valid) return;
  if (showFolderType.value === 0) {
    folderForm.key = createFolderKeyByName(folderForm.name);
    if (!folderForm.key) {
      showToastFail(`${folderNameLabel.value}需包含中文、英文或数字`);
      return;
    }
  }

  showLoading("提交中...");
  try {
    if (showFolderType.value === 0) {
      const { data: response } = await createUserCloudFolder({
        label: folderForm.name,
        key: folderForm.key,
        sort: folderForm.sort,
        ...(folderForm.parent_id ? { parent_id: folderForm.parent_id } : {}),
      });
      const newDir = {
        ...(response.result || {}),
        children: [],
      } as DirectoryNode;
      if (isTopCategoryAdd.value) {
        await activateTopCategory(newDir);
        isTopCategoryAdd.value = false;
        showToastOk("新增成功");
        showFolder.value = false;
        return;
      } else if (addFolderItem) {
        addFolderItem.children = addFolderItem.children || [];
        addFolderItem.children.push(newDir);
        addFolderItem.show = true;
        addFolderItem = null;
      } else {
        asideList.value.push(newDir);
      }
      asideActive.value = newDir.id;
      oldGroupItem.value = newDir;
      showToastOk("新增成功");
      showFolder.value = false;
      queryData();
      return;
    }

    if (editFolderItem) {
      await updateUserCloudFolder(editFolderItem.id as number, {
        label: folderForm.name,
        sort: folderForm.sort,
      });
      editFolderItem.label = folderForm.name;
      editFolderItem.sort = folderForm.sort;
      showToastOk("操作成功");
      showFolder.value = false;
    }
  } catch (error: any) {
    showToastFail(error.err_msg || error.msg || "操作失败");
  } finally {
    hideLoading();
  }
};

const selectItem = (item: GalleryFileItem) => {
  item.checked = !item.checked;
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

const onCoverInputChange = (event: Event) => {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  if (!file.type.startsWith("image/")) {
    input.value = "";
    showToastFail("请选择图片作为封面");
    return;
  }
  if (coverUrl.value) URL.revokeObjectURL(coverUrl.value);
  coverFile.value = file;
  coverUrl.value = URL.createObjectURL(file);
  input.value = "";
};

const onFilePreview = (item: GalleryFileItem) => {
  window.open(item.previewUrl || "", "_blank");
};

const onImagePreview = (item: GalleryFileItem) => {
  previewImageUrl.value = item.previewUrl || "";
  previewVisible.value = true;
};

const onVideoPreview = (item: GalleryFileItem) => {
  previewVideoUrl.value = item.previewUrl || "";
  previewVideoVisible.value = true;
};

const clearCover = () => {
  if (coverUrl.value) URL.revokeObjectURL(coverUrl.value);
  coverFile.value = null;
  coverUrl.value = "";
  coverPreviewVisible.value = false;
  uploadForm.cover_enabled = false;
  uploadForm.cover_quality = 0.4;
};

const onSubmitUpload = async () => {
  if (uploadFileList.value.length === 0) {
    showToastFail("请选择文件");
    return;
  }
  const valid = await uploadFormRef.value?.validate().catch(() => false);
  if (!valid) return;

  const directory = queryDirs();
  if (!directory) {
    showToastFail("请先选择分组");
    return;
  }
  const singleFile = uploadFileList.value.length === 1;
  const files = uploadFileList.value.map((item) => {
    const file = item.file;
    const isVideo = file.type.startsWith("video/");
    const isImage = file.type.startsWith("image/") && !isIcoFile(file);
    return {
      file,
      params: {
        file_name: singleFile
          ? uploadForm.file_name.trim() || file.name
          : file.name,
        directory,
        content_type: isIcoFile(file) ? "image/x-icon" : file.type,
        acl: uploadForm.acl,
        name_mode: uploadForm.name_mode,
        cover_enabled:
          singleFile && isVideo ? uploadForm.cover_enabled : undefined,
        cover_quality:
          singleFile && isVideo ? uploadForm.cover_quality : undefined,
        cover_file:
          singleFile && isVideo && uploadForm.cover_enabled && coverFile.value
            ? coverFile.value
            : undefined,
        cover_to_webp:
          singleFile && isVideo ? uploadForm.cover_to_webp : undefined,
        image_to_webp: isImage ? uploadForm.image_to_webp : undefined,
      },
    };
  });

  showLoading(`正在上传 ${files.length} 个文件...`);
  let result: Awaited<ReturnType<typeof createUploadTasks>> | undefined;
  let submitError = "";
  try {
    result = await createUploadTasks(files, uploadToStorage, saveFileRecord);
    if (result.succeeded.length > 0) {
      await Promise.all([queryData(), loadUserCloudSpace()]);
    }
    showUploadDialog.value = false;
  } catch (error: any) {
    submitError = error?.err_msg || error?.message || "批量上传失败";
  } finally {
    hideLoading();
  }

  if (submitError) {
    showToastFail(submitError);
    return;
  }
  if (!result) return;
  if (result.failed.length === 0) {
    showToastOk(`${result.succeeded.length} 个文件上传成功`);
  } else if (result.succeeded.length > 0) {
    showToastFail(
      `上传完成：${result.succeeded.length} 个成功，${result.failed.length} 个失败`,
    );
  } else {
    showToastFail(`${result.failed.length} 个文件上传失败，请查看任务详情`);
  }
};

const findNodeById = (
  list: DirectoryNode[],
  targetId: number | string,
): DirectoryNode | null => {
  for (let i = 0; i < list.length; i++) {
    const item = list[i];
    if (item.id === targetId) return item;
    if (item.children && item.children.length > 0) {
      const child = findNodeById(item.children, targetId);
      if (child) return child;
    }
  }
  return null;
};

const removeNodeFromTree = (
  list: DirectoryNode[],
  targetId: number | string,
): boolean => {
  for (let i = list.length - 1; i >= 0; i--) {
    if (list[i].id === targetId) {
      list.splice(i, 1);
      return true;
    }
    if (
      list[i].children &&
      removeNodeFromTree(list[i].children || [], targetId)
    ) {
      return true;
    }
  }
  return false;
};

const handlerQueryDirKey = (
  list: DirectoryNode[],
  targetId: number | string,
): string[] => {
  for (let i = 0; i < list.length; i++) {
    const item = list[i];
    if (item.id === targetId) {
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

const joinKey = (keys: string[]): string => {
  const tab = currentTabItem.value;
  if (!tab) return "";
  const pathKeys = [tab.key, ...keys.filter((key) => key !== allGroupKey)];
  return pathKeys.join("/");
};

const queryDirs = (): string => {
  const keys = handlerQueryDirKey(asideList.value, asideActive.value);
  return joinKey(keys);
};

async function queryData() {
  const directory = queryDirs();
  if (!directory) {
    contents.value = [];
    isContentEmpty.value = true;
    loadErrorInfo.value = "";
    return;
  }
  await queryFileList(directory, "", true);
}

async function loadUserAccountInfo() {
  try {
    const { data: response } = await getAccountInfo();
    const account = (response?.result || response || {}) as UserAccountData;
    computePowerBalance.value = account.balance || 0;
  } catch {
    computePowerBalance.value = 0;
  }
}

async function loadCloudStorageExpansionPackage() {
  try {
    const { data: response } = await getUserCloudStorageExpansionPackage();
    const data = (response.result ||
      response ||
      {}) as CloudStorageExpansionPackageData;
    const originalCapacity = data.original_capacity;
    const giftedCapacity = data.gifted_capacity;
    const totalCapacity = data.total_capacity;
    const originalCostPower = data.price?.original;
    const costPower = data.price?.actual;
    if (
      ![
        originalCapacity,
        giftedCapacity,
        totalCapacity,
        originalCostPower,
        costPower,
      ].every((value) => Number.isFinite(value) && value > 0)
    ) {
      firstExpansionOffer.value = undefined;
      return;
    }
    firstExpansionOffer.value = {
      costPower,
      originalCostPower,
      baseCapacity: formatBytes(originalCapacity),
      expansionCapacity: formatBytes(giftedCapacity),
      totalCapacity: formatBytes(totalCapacity),
    };
  } catch {
    firstExpansionOffer.value = undefined;
  }
}

async function loadUserCloudSpace() {
  try {
    const { data: response } = await getUserCloudSpace();
    const space = (response.result || response || {}) as UserCloudSpaceData;
    userSpaceUsed.value = space.used && space.used > 0 ? space.used : 0;
    userSpaceQuota.value = space.quota && space.quota > 0 ? space.quota : 0;
    const usedText = formatBytes(space.used);
    const quotaText = formatBytes(space.quota);
    userSpaceText.value =
      usedText === "-" && quotaText === "-"
        ? "暂无容量数据"
        : `已用 ${usedText} / 总量 ${quotaText}`;
  } catch {
    userSpaceUsed.value = 0;
    userSpaceQuota.value = 0;
    userSpaceText.value = "容量获取失败";
  }
}

async function loadDirectoryTree() {
  const startTime = Date.now();
  try {
    const { data: response } = await getUserCloudFolderTree();
    const list = response.result || [];
    console.log(list);
    if (list.length > 0) {
      const arr = [
        {
          created_at: new Date().toISOString(),
          dir_path: "auraAI",
          id: -1,
          key: "auraAI",
          label: "意境AI",
          parent_id: 0,
          sort: 0,
        },
        {
          created_at: new Date().toISOString(),
          dir_path: "auraAI/suite",
          id: -2,
          key: "suite",
          label: "电商专区",
          parent_id: -1,
          sort: 0,
        },
      ];
      list.unshift(...arr);
    }
    tabs.value = buildTabsTree(list);
    isEmptyTab.value = tabs.value.length === 0;
    if (isEmptyTab.value) {
      asideList.value = [];
      asideActive.value = "";
      oldGroupItem.value = null;
      contents.value = [];
      isContentEmpty.value = true;
      return;
    }
    await initFileManage();
    tabActive.value = 0;
    lastActive = -1;
    await handleTabClick();
  } catch (error: any) {
    showToastFail(error.err_msg || error.msg || "获取图库目录失败");
    isEmptyTab.value = true;
    tabs.value = [];
    asideList.value = [];
    asideActive.value = "";
    oldGroupItem.value = null;
  } finally {
    const elapsed = Date.now() - startTime;
    const remaining = Math.max(0, 800 - elapsed);
    await new Promise<void>((resolve) => setTimeout(resolve, remaining));
    loadAnimationClass.value = "gallery-loading-box-shrink";
    setTimeout(() => {
      isLoad.value = true;
    }, 300);
  }
}

onMounted(() => {
  loadDirectoryTree();
  loadUserCloudSpace();
});

onBeforeUnmount(() => {
  clearCover();
});
</script>

<style lang="scss" scoped>
.page {
  height: 100%;
  padding: 10px;
}

.gallery-container {
  width: 100%;
  height: 100%;
  position: relative;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: 8px;
  background-color: #fff;

  .gallery-empty {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 240px;
  }

  .gallery-icon-button {
    width: 28px;
    height: 28px;
    padding: 0;
    border: none;
    border-radius: 6px;
    background-color: transparent;
    color: #666;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
      background-color 0.2s,
      color 0.2s,
      opacity 0.2s;

    &:hover {
      background-color: var(--el-fill-color-light);
      color: var(--el-color-primary);
    }

    &:active {
      opacity: 0.72;
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
    }
  }

  .gallery-tabs {
    padding: 5px 20px 0;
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

    .gallery-tab-box {
      flex: 1;

      :deep(.el-tabs__header) {
        margin: 0;
      }

      :deep(.el-tabs__nav-wrap::after) {
        height: 0;
      }
    }

    .gallery-tab-item {
      position: relative;
    }

    .gallery-tab-actions {
      flex-shrink: 0;
      margin-left: 12px;
      display: flex;
      align-items: center;

      .gallery-tab-add {
        cursor: pointer;
        transition: opacity 0.2s;

        &:hover {
          opacity: 0.8;
        }

        &:active {
          opacity: 0.6;
        }
      }
    }
  }

  .gallery-content {
    min-height: 0;
    flex: 1;
    display: flex;
  }

  .gallery-aside {
    min-width: 240px;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--el-border-color-light);

    .gallery-capacity-footer {
      height: 60px;
      padding: 0 14px;
      display: flex;
      align-items: center;
      gap: 10px;
      border-top: 1px solid var(--el-border-color-light);

      .gallery-capacity-icon {
        flex-shrink: 0;
        width: 30px;
        height: 30px;
        display: flex;
        align-items: center;
        justify-content: center;
        border-radius: 8px;
        background-color: var(--el-color-primary-light-9);
      }

      .gallery-capacity-info {
        min-width: 0;
        flex: 1;
        display: flex;
        flex-direction: column;
        gap: 4px;
      }

      .gallery-capacity-title-row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 8px;

        .gallery-capacity-label {
          color: var(--el-text-color-primary);
          font-size: 13px;
          font-weight: 600;
          line-height: 18px;
        }

        .gallery-capacity-expand {
          height: 16px;
          padding: 0;
          color: #9b7416;
          --el-button-active-text-color: #9b7416;
          --el-button-hover-text-color: #9b7416;
          --el-button-text-color: #9b7416;
          font-size: 12px;
          font-weight: 600;
          letter-spacing: 0;

          .gallery-capacity-expand-icon {
            margin-left: 2px;
            font-size: 12px;
          }

          &:hover,
          &:focus {
            opacity: 0.86;
          }

          &:active {
            opacity: 0.72;
          }
        }
      }

      .gallery-capacity-progress {
        width: 100%;
        display: flex;
        flex-direction: column;
        gap: 4px;

        :deep(.el-progress) {
          line-height: 1;
        }

        .gallery-capacity-value {
          overflow: hidden;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          line-height: 16px;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }
    }
  }

  .gallery-group-list-container {
    min-height: 0;
    flex: 1;
    position: relative;
  }

  .gallery-group-list {
    position: absolute;
    inset: 0;
    padding-top: 10px;
  }

  .gallery-group-item {
    display: flex;
    align-items: center;
    height: 38px;
    padding-right: 10px;
    cursor: pointer;
    user-select: none;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--el-fill-color-light);
    }

    &:active {
      opacity: 0.75;
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: -2px;
      background-color: var(--el-color-primary-light-9);
    }

    &.is-active {
      background-color: var(--el-color-primary-light-9);
    }

    .gallery-group-caret {
      margin-right: 5px;
      color: #666;
      transition: transform 0.2s;

      &.is-open {
        transform: rotate(90deg);
      }

      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: 2px;
      }
    }

    .gallery-group-caret-placeholder {
      width: 19px;
      height: 2px;
      margin-right: 5px;
    }

    .gallery-group-label {
      flex: 1;
      min-width: 0;
      margin-left: 10px;
      padding-right: 8px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      font-size: 14px;
      color: #606266;
    }

    .gallery-group-icon-button {
      flex-shrink: 0;
      width: 24px;
      height: 24px;
      padding: 0;
      border: none;
      border-radius: 5px;
      background-color: transparent;
      color: #666;
      font-size: 16px;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      cursor: pointer;
      transition:
        background-color 0.2s,
        color 0.2s;

      &:hover {
        background-color: var(--el-fill-color-light);
        color: var(--el-color-primary);
      }

      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: 2px;
      }
    }

    .gallery-group-more {
      flex-shrink: 0;
    }
  }

  .gallery-main {
    min-width: 0;
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .gallery-head {
    height: 55px;
    padding: 5px 15px 0;
    display: flex;
    align-items: center;

    .gallery-head-left,
    .gallery-head-right {
      display: flex;
      align-items: center;
    }

    .gallery-head-right {
      gap: 15px;

      .gallery-upload-task-badge {
        :deep(.el-badge__content) {
          top: -4px;
        }
      }
    }

    .gallery-head-spacer {
      flex: 1;
    }

    .gallery-select-switch {
      margin-left: 15px;
    }

    .gallery-head-icon {
      cursor: pointer;
      transition: opacity 0.2s;

      &:hover {
        opacity: 0.8;
      }

      &:active {
        opacity: 0.6;
      }
    }
  }

  .gallery-file-area {
    min-height: 0;
    flex: 1;
    display: flex;
    flex-direction: column;

    .gallery-list-container {
      min-height: 0;
      flex: 1;
      position: relative;
    }

    .gallery-list {
      position: absolute;
      inset: 0;
      bottom: 10px;

      .gallery-list-inner {
        padding: 10px 15px;
        display: flex;
        flex-wrap: wrap;
        align-content: flex-start;
        gap: 14px 12px;
      }

      .gallery-file-item {
        width: 128px;
        display: flex;
        flex-direction: column;

        &:hover {
          .gallery-file-card {
            transform: scale(1.05);
          }

          .gallery-file-actions {
            animation: gallery-item-hover-show 0.5s;
            animation-fill-mode: forwards;
          }
        }

        &:focus-within {
          .gallery-file-actions {
            animation: gallery-item-hover-show 0.5s;
            animation-fill-mode: forwards;
          }
        }

        .gallery-file-card {
          height: 128px;
          position: relative;
          overflow: hidden;
          border-radius: 8px;
          background-color: var(--el-fill-color-light);
          transition: transform 0.3s;

          .gallery-preview-button {
            width: 100%;
            height: 128px;
            padding: 0;
            border: none;
            background-color: transparent;
            display: block;
            cursor: pointer;

            &:focus-visible {
              outline: 2px solid var(--el-color-primary);
              outline-offset: -2px;
            }
          }

          .gallery-file-img {
            width: 100%;
            height: 128px;
            object-fit: cover;
            user-select: none;
          }

          .gallery-video-type {
            width: 100%;
            height: 128px;
            position: relative;
            cursor: pointer;

            .gallery-video-no-cover {
              width: 100%;
              height: 100%;
              background-color: #1a1a2e;
            }

            .gallery-video-play-mask {
              position: absolute;
              inset: 0;
              background-color: rgba(0, 0, 0, 0.3);
            }

            .gallery-video-play-icon {
              position: absolute;
              top: 50%;
              left: 50%;
              width: 36px;
              height: 36px;
              display: flex;
              align-items: center;
              justify-content: center;
              border-radius: 50%;
              background-color: rgba(255, 255, 255, 0.35);
              transform: translate(-50%, -50%);
              transition: background-color 0.2s;

              &:hover {
                background-color: rgba(255, 255, 255, 0.55);
              }
            }
          }

          .gallery-file-icon-type,
          .gallery-other-type {
            height: 128px;
            display: flex;
            align-items: center;
            justify-content: center;
            background-color: var(--el-fill-color-light);
          }

          .gallery-file-icon-type {
            cursor: pointer;
            transition: transform 0.3s;

            &:hover {
              transform: scale(1.05);
            }

            .gallery-file-icon-img {
              width: 72px;
              height: 72px;
              object-fit: contain;
            }
          }

          .gallery-other-type {
            flex-direction: column;
            gap: 5px;

            .gallery-other-label {
              font-size: 12px;
              color: var(--el-text-color-secondary);
            }
          }

          .gallery-select-mask {
            position: absolute;
            inset: 0;
            z-index: 2;
            display: flex;
            justify-content: flex-end;
            padding: 0 8px;
            background-color: rgba(0, 0, 0, 0.1);

            &.is-active {
              background-color: rgba(0, 0, 0, 0.65);
            }

            &:focus-visible {
              outline: 2px solid var(--el-color-primary);
              outline-offset: -2px;
            }

            .gallery-select-checkbox {
              margin-top: 4px;
            }

            .gallery-select-icon {
              position: absolute;
              left: 50%;
              top: 50%;
              color: #fff;
              font-size: 30px;
              transform: translate(-50%, -50%);
            }
          }

          .gallery-size-mask {
            position: absolute;
            left: 6px;
            top: 6px;
            z-index: 1;
            padding: 6px;
            border-radius: 99px;
            background-color: rgba(0, 0, 0, 0.42);
            backdrop-filter: blur(4px);
            line-height: 1;
            display: flex;
            align-items: center;

            &.is-dark {
              background-color: rgba(255, 255, 255, 0.76);

              .gallery-size-text {
                color: var(--el-text-color-primary);
              }
            }

            .gallery-size-text {
              font-size: 11px;
              font-weight: 500;
              color: #fff;
              user-select: none;
            }
          }

          .gallery-private-badge {
            position: absolute;
            top: 6px;
            right: 6px;
            z-index: 3;
            width: 24px;
            height: 24px;
            border-radius: 50%;
            background-color: rgba(0, 0, 0, 0.42);
            backdrop-filter: blur(4px);
            display: flex;
            align-items: center;
            justify-content: center;
            color: #fff;
            font-size: 13px;
            line-height: 1;

            &.is-selecting {
              pointer-events: none;
            }
          }

          .gallery-file-actions {
            position: absolute;
            left: 0;
            right: 0;
            bottom: 0;
            height: 0;
            opacity: 0;
            overflow: hidden;
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 10px;
            background-color: var(--el-color-primary);
            transition:
              opacity 0.2s,
              height 0.2s;

            .gallery-file-action {
              width: 14px;
              height: 22px;
              padding: 0;
              border: none;
              background-color: transparent;
              display: flex;
              align-items: center;
              justify-content: center;
              color: var(--el-color-white);
              cursor: pointer;
              transition:
                opacity 0.2s,
                transform 0.2s;

              &:hover {
                opacity: 0.8;
              }

              &:active {
                opacity: 0.6;
                transform: scale(0.95);
              }

              &:focus-visible {
                outline: 2px solid var(--el-color-white);
                outline-offset: -2px;
              }
            }
          }
        }

        .gallery-file-name {
          margin-top: 6px;
          color: var(--el-text-color-regular);
          font-size: 13px;
          line-height: 18px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
          text-align: center;
        }
      }
    }

    .gallery-empty-category {
      .gallery-unopened-empty {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 16px;
      }

      .gallery-unopened-title {
        color: var(--el-text-color-primary);
        font-size: 16px;
        font-weight: 500;
        line-height: 22px;
      }
    }
  }

  .gallery-video-preview-overlay,
  .gallery-cover-preview-overlay {
    position: fixed;
    inset: 0;
    z-index: 9999;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: rgba(0, 0, 0, 0.6);
  }

  .gallery-video-preview-content,
  .gallery-cover-preview-content {
    position: relative;
  }

  .gallery-video-preview-close,
  .gallery-cover-preview-close {
    position: absolute;
    top: -30px;
    right: 0;
    width: 28px;
    height: 28px;
    padding: 0;
    border: none;
    border-radius: 50%;
    background-color: rgba(255, 255, 255, 0.12);
    color: var(--el-color-white);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 22px;
    cursor: pointer;
    transition:
      background-color 0.2s,
      opacity 0.2s;

    &:hover {
      background-color: rgba(255, 255, 255, 0.2);
      opacity: 0.8;
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-white);
      outline-offset: 2px;
    }
  }

  .gallery-video-preview-player {
    max-width: 90vw;
    max-height: 85vh;
    border-radius: 4px;
  }

  .gallery-cover-preview-img {
    max-width: 90vw;
    max-height: 85vh;
    object-fit: contain;
    border-radius: 4px;
  }

  .gallery-loading-box {
    position: absolute;
    inset: 0;
    z-index: 2;
    display: flex;
    justify-content: center;
    align-items: center;
    background-color: var(--el-bg-color);

    .gallery-loading-box-inner {
      display: flex;
      flex-direction: column;
      justify-content: center;
      align-items: center;
      transition:
        opacity 0.2s ease-in-out,
        transform 0.2s ease-in-out;

      &.gallery-loading-box-shrink {
        opacity: 0;
        transform: scale(0.8);
      }
    }

    .gallery-loading-container {
      width: 100%;
      display: flex;
      justify-content: center;
      align-items: center;
    }

    .gallery-loading-tree {
      position: relative;
      width: 50px;
      height: 50px;
      transform-style: preserve-3d;
      transform: rotateX(-20deg) rotateY(30deg);
      animation: gallery-tree-animate 1.5s linear infinite;

      .gallery-loading-branch,
      .gallery-loading-stem {
        position: absolute;
        top: -50px;
        left: 0;
        width: 100%;
        height: 100%;
        transform-style: preserve-3d;
        transform: translateY(calc(25px * var(--x))) translateZ(0);
      }

      .gallery-loading-branch {
        span {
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
      }

      .gallery-loading-stem {
        span {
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
      }

      .gallery-loading-shadow {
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

    .gallery-loading-text {
      margin-top: 60px;
      color: var(--el-text-color-secondary);
      font-size: 14px;
    }
  }
}

.gallery-file-detail {
  display: flex;
  flex-direction: column;
  gap: 10px;

  .gallery-file-detail-item {
    .gallery-file-detail-label {
      margin: 0;
      font-size: 12px;
      font-weight: 500;
    }

    .gallery-file-detail-value {
      margin: 5px 0 0;
      color: var(--el-color-info);
      font-size: 12px;
      word-break: break-all;
    }
  }
}

.gallery-upload-form {
  margin-top: 10px;

  .gallery-acl-warning {
    margin-bottom: 16px;
  }

  .gallery-upload-batch-tip {
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.4;
  }

  .gallery-cover-tip {
    margin-left: 10px;
    color: var(--el-color-warning);
    font-size: 11px;
    line-height: 1.4;
  }

  .gallery-cover-picker {
    display: flex;
    align-items: center;

    .gallery-cover-picker-selected {
      display: flex;
      align-items: center;
      gap: 4px;
    }

    .gallery-cover-input {
      display: none;
    }
  }
}

.gallery-upload-task-list {
  max-height: 360px;
  overflow-y: auto;
  margin: -12px;

  .gallery-upload-task-item {
    padding: 10px 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:last-child {
      border-bottom: none;
    }

    .gallery-upload-task-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;

      .gallery-upload-task-title {
        min-width: 0;
        flex: 1;
        display: flex;
        align-items: center;
        gap: 8px;

        .gallery-upload-task-status-dot {
          width: 8px;
          height: 8px;
          border-radius: 50%;
          flex-shrink: 0;

          &.pending {
            background-color: var(--el-text-color-placeholder);
          }

          &.uploading {
            background-color: var(--el-color-primary);
            animation: gallery-dot-pulse 1.5s ease-in-out infinite;
          }

          &.success {
            background-color: var(--el-color-success);
          }

          &.error {
            background-color: var(--el-color-danger);
          }
        }

        .gallery-upload-task-name {
          min-width: 0;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
          color: var(--el-text-color-primary);
          font-size: 13px;
        }
      }

      .gallery-upload-task-extra {
        flex-shrink: 0;
        display: flex;
        align-items: center;
        gap: 4px;
        color: var(--el-text-color-secondary);
        font-size: 11px;

        .gallery-upload-task-speed {
          min-width: 55px;
          color: var(--el-color-primary);
          text-align: right;
        }

        .gallery-upload-task-cancel {
          flex-shrink: 0;
          width: 24px;
          height: 24px;
          padding: 0;
          border: none;
          border-radius: 4px;
          background-color: transparent;
          margin-left: 4px;
          color: var(--el-text-color-placeholder);
          display: inline-flex;
          align-items: center;
          justify-content: center;
          cursor: pointer;
          transition:
            background-color 0.2s,
            color 0.2s;

          &:hover {
            background-color: var(--el-color-danger-light-9);
            color: var(--el-color-danger);
          }

          &:focus-visible {
            outline: 2px solid var(--el-color-primary);
            outline-offset: 2px;
          }
        }
      }
    }

    .gallery-upload-task-body {
      margin-top: 6px;
      padding-left: 16px;

      .gallery-upload-task-done {
        color: var(--el-color-success);
        font-size: 12px;
      }

      .gallery-upload-task-pending {
        color: var(--el-text-color-secondary);
        font-size: 12px;
      }

      .gallery-upload-task-error {
        color: var(--el-color-danger);
        font-size: 12px;
      }
    }
  }
}

@keyframes gallery-tree-animate {
  0% {
    transform: rotateX(-20deg) rotateY(360deg);
  }

  100% {
    transform: rotateX(-20deg) rotateY(0deg);
  }
}

@keyframes gallery-item-hover-show {
  0% {
    opacity: 0;
    height: 0;
  }

  100% {
    opacity: 1;
    height: 22px;
  }
}

@keyframes gallery-dot-pulse {
  0%,
  100% {
    opacity: 1;
  }

  50% {
    opacity: 0.4;
  }
}
</style>
