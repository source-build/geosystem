<template>
  <div class="registry-center-page vertical-layout">
    <div class="registry-header">
      <div class="system-warning"
        >非专业人员禁止修改任何数据，否则造成系统运行异常，这很重要！！！</div
      >
      <div class="registry-toolbar">
        <div class="toolbar-title">
          <div class="toolbar-title-line">
            <h5 class="container-label !mb-0">注册中心</h5>
            <span>键值查看与编辑</span>
          </div>
          <div v-if="registryStatus" class="registry-status">
            <span>版本：{{ getStatusVersion() }}</span>
            <span
              >成员：{{ registryStatus.member_count || 0 }}/{{
                registryStatus.configured_endpoint_count || 0
              }}</span
            >
            <span>修订：{{ registryStatus.cluster_revision || 0 }}</span>
            <span>存储：{{ getStorageSummary() }}</span>
            <span
              >使用率：{{
                formatStoragePercent(registryStatus.physical_db_used_percent)
              }}</span
            >
            <span v-if="registryStatus.partial" class="status-warning"
              >部分节点不可用</span
            >
          </div>
        </div>
        <div class="toolbar-form">
          <span class="toolbar-field-label">键前缀</span>
          <el-input
            v-model="queryParams.prefix"
            placeholder="如 /default/config/"
            clearable
            size="small"
            style="width: 220px"
            @keyup.enter="queryKeyList"
          />
          <span class="toolbar-field-label is-required">二级密码</span>
          <el-input
            v-model="queryParams.secondary_password"
            type="password"
            placeholder="请先填写二级密码"
            size="small"
            style="width: 200px"
            @keyup.enter="queryKeyList"
          />
          <el-button
            type="primary"
            icon="Search"
            :disabled="!queryParams.secondary_password"
            :loading="listLoading"
            @click="queryKeyList"
          >
            查询键值
          </el-button>
        </div>
        <div
          v-if="!queryParams.secondary_password"
          class="password-required-tip"
        >
          键值查询、查看与保存均需要二级密码，请先填写后再操作。
        </div>
      </div>
    </div>

    <div class="registry-workspace">
      <el-splitter class="registry-splitter">
        <el-splitter-panel size="360px" min="260px" max="55%">
          <aside class="key-list-panel">
            <div class="panel-header">
              <div>
                <div class="panel-title">键列表</div>
                <div class="panel-subtitle">
                  {{
                    keyList.length
                      ? normalizedKeySearchKeyword
                        ? `匹配 ${filteredKeyList.length}/${keyList.length} 个键`
                        : `已加载 ${keyList.length} 个键`
                      : "请先输入前缀和二级密码"
                  }}
                </div>
              </div>
              <div class="panel-actions">
                <el-input
                  v-model="keySearchKeyword"
                  clearable
                  size="small"
                  class="key-search"
                  placeholder="搜索键"
                  prefix-icon="Search"
                />
                <el-tooltip
                  :content="isTreeView ? '切换为列表展示' : '切换为树形展示'"
                  placement="top"
                >
                  <button
                    type="button"
                    class="panel-icon-action"
                    :class="{ 'is-active': isTreeView }"
                    :aria-label="
                      isTreeView ? '切换为列表展示' : '切换为树形展示'
                    "
                    @click="isTreeView = !isTreeView"
                  >
                    <f-svg-icon
                      v-if="!isTreeView"
                      name="tree"
                      class="panel-tree-icon"
                    />
                    <f-svg-icon v-else name="list" class="panel-tree-icon" />
                  </button>
                </el-tooltip>
                <el-tooltip content="刷新键列表" placement="top">
                  <button
                    type="button"
                    class="panel-icon-action"
                    aria-label="刷新键列表"
                    :disabled="listLoading"
                    @click="queryKeyList"
                  >
                    <el-icon :class="{ 'is-loading': listLoading }"
                      ><Refresh
                    /></el-icon>
                  </button>
                </el-tooltip>
              </div>
            </div>

            <el-scrollbar v-loading="listLoading" class="key-list-scrollbar">
              <template v-if="filteredKeyList.length">
                <div v-if="!isTreeView" class="key-list">
                  <button
                    v-for="item in filteredKeyList"
                    :key="item.key"
                    type="button"
                    class="key-list-item"
                    :class="{ 'is-active': selectedKey === item.key }"
                    @click="handleSelectKey(item)"
                  >
                    <span class="key-icon"
                      ><el-icon><Document /></el-icon
                    ></span>
                    <span class="key-item-main">
                      <span class="key-name">
                        <template
                          v-for="(segment, index) in getKeySegments(item.key)"
                          :key="`${item.key}-${index}`"
                        >
                          <mark v-if="segment.isMatched" class="key-match">{{
                            segment.text
                          }}</mark>
                          <span v-else>{{ segment.text }}</span>
                        </template>
                      </span>
                    </span>
                  </button>
                </div>
                <el-tree
                  v-else
                  :key="treeViewKey"
                  class="key-tree"
                  :data="keyTree"
                  node-key="id"
                  :default-expanded-keys="treeExpandedKeys"
                  :expand-on-click-node="true"
                  @node-click="handleTreeNodeClick"
                >
                  <template #default="{ data }">
                    <span
                      class="tree-node"
                      :class="{
                        'is-key': data.type === 'key',
                        'is-active': data.item?.key === selectedKey,
                      }"
                    >
                      <el-icon class="tree-node-icon">
                        <Document v-if="data.type === 'key'" />
                        <FolderOpened v-else />
                      </el-icon>
                      <span class="tree-node-name">
                        <template
                          v-for="(segment, index) in getTreeNodeSegments(
                            data.label,
                          )"
                          :key="`${data.id}-${index}`"
                        >
                          <mark v-if="segment.isMatched" class="key-match">{{
                            segment.text
                          }}</mark>
                          <span v-else>{{ segment.text }}</span>
                        </template>
                      </span>
                    </span>
                  </template>
                </el-tree>
              </template>
              <el-empty
                v-else
                :image-size="76"
                :description="
                  keyList.length && normalizedKeySearchKeyword
                    ? '未找到匹配的键'
                    : '暂无键值数据'
                "
              />
            </el-scrollbar>

            <div v-if="hasMore" class="key-list-footer">
              <el-button
                link
                type="primary"
                :loading="moreLoading"
                @click="loadMoreKeys"
                >加载更多</el-button
              >
            </div>
          </aside>
        </el-splitter-panel>
        <el-splitter-panel min="360px">
          <section class="detail-panel">
            <template v-if="selectedKey">
              <div class="detail-header">
                <div class="detail-key">
                  <strong>{{ selectedKey }}</strong>
                </div>
                <div class="editor-actions">
                  <el-button
                    link
                    type="success"
                    class="save-action"
                    :loading="saveLoading"
                    @click="handleSave"
                  >
                    保存更改
                  </el-button>
                  <el-dropdown trigger="click" @command="handleFormatChange">
                    <span class="format-trigger">
                      格式：{{ selectedFormat.toUpperCase() }}
                      <el-icon><ArrowDown /></el-icon>
                    </span>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item
                          v-for="item in formatOptions"
                          :key="item.value"
                          :command="item.value"
                        >
                          <span class="format-option">{{ item.label }}</span>
                        </el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
              </div>

              <div class="detail-meta">
                <span>ModRevision：{{ getCurrentRevision() || "-" }}</span>
                <span
                  >CreateRevision：{{
                    currentDetail?.create_revision || "-"
                  }}</span
                >
                <span>版本次数：{{ currentDetail?.version || "-" }}</span>
                <span>TTL：{{ getCurrentTtl() }}</span>
              </div>

              <div v-loading="detailLoading" class="editor-wrapper">
                <div ref="editorRef" class="content-editor" />
              </div>
            </template>
            <el-empty
              v-else
              class="detail-empty"
              :image-size="104"
              description="从左侧选择一个键以查看详情"
            />
          </section>
        </el-splitter-panel>
      </el-splitter>
    </div>
  </div>
</template>

<script setup lang="ts" name="registryCenter">
import {
  history,
  historyKeymap,
  indentWithTab,
  defaultKeymap,
} from "@codemirror/commands";
import { javascript } from "@codemirror/lang-javascript";
import { json } from "@codemirror/lang-json";
import { xml } from "@codemirror/lang-xml";
import { yaml } from "@codemirror/lang-yaml";
import {
  bracketMatching,
  defaultHighlightStyle,
  foldGutter,
  foldKeymap,
  indentOnInput,
  StreamLanguage,
  syntaxHighlighting,
} from "@codemirror/language";
import { lua } from "@codemirror/legacy-modes/mode/lua";
import { properties } from "@codemirror/legacy-modes/mode/properties";
import { toml } from "@codemirror/legacy-modes/mode/toml";
import { EditorState } from "@codemirror/state";
import {
  EditorView,
  drawSelection,
  highlightActiveLine,
  keymap,
  lineNumbers,
} from "@codemirror/view";
import { ElMessageBox } from "element-plus";
import {
  getEtcdKeyDetail,
  queryEtcdKeyList,
  queryEtcdStatus,
  updateEtcdKey,
} from "@/api/system/etcd";

type ContentFormat =
  "text" | "toml" | "ini" | "yaml" | "xml" | "lua" | "javascript" | "json";

interface EtcdKeyItem {
  key: string;
  create_revision?: number;
  mod_revision?: number;
  version?: number;
  lease_ttl?: number;
}

interface EtcdKeyDetail extends EtcdKeyItem {
  value?: string;
  modRevision?: number;
  createRevision?: number;
}

interface KeyTreeNode {
  id: string;
  label: string;
  type: "folder" | "key";
  children?: KeyTreeNode[];
  item?: EtcdKeyItem;
}

const formatOptions: { label: string; value: ContentFormat }[] = [
  { label: "TEXT", value: "text" },
  { label: "TOML", value: "toml" },
  { label: "INI", value: "ini" },
  { label: "YAML", value: "yaml" },
  { label: "XML", value: "xml" },
  { label: "LUA", value: "lua" },
  { label: "JAVASCRIPT", value: "javascript" },
  { label: "JSON", value: "json" },
];

const queryParams = reactive({
  prefix: "/",
  secondary_password: "",
});
const keyList = ref<EtcdKeyItem[]>([]);
const keySearchKeyword = ref("");
const isTreeView = ref(false);
const selectedKey = ref("");
const currentDetail = ref<EtcdKeyDetail>();
const editorContent = ref("");
const originalContent = ref("");
const selectedFormat = ref<ContentFormat>("text");
const listLoading = ref(false);
const moreLoading = ref(false);
const detailLoading = ref(false);
const saveLoading = ref(false);
const registryStatus = ref<any>();
const nextKey = ref("");
const hasMore = ref(false);
const editorRef = ref<HTMLDivElement>();
let editorView: EditorView | undefined;

const isContentChanged = computed(
  () => editorContent.value !== originalContent.value,
);
const normalizedKeySearchKeyword = computed(() =>
  keySearchKeyword.value.trim().toLowerCase(),
);
const filteredKeyList = computed(() => {
  const keyword = normalizedKeySearchKeyword.value;
  if (!keyword) return keyList.value;
  return keyList.value.filter((item) =>
    item.key.toLowerCase().includes(keyword),
  );
});

const keyTree = computed<KeyTreeNode[]>(() => {
  const tree: KeyTreeNode[] = [];
  const folders = new Map<string, KeyTreeNode>();

  filteredKeyList.value.forEach((item) => {
    const parts = item.key.split("/").filter(Boolean);
    let children = tree;
    let parentPath = "";

    parts.forEach((part, index) => {
      const path = `${parentPath}/${part}`;
      const isLeaf = index === parts.length - 1;
      if (isLeaf) {
        children.push({
          id: `key:${item.key}`,
          label: part,
          type: "key",
          item,
        });
        return;
      }

      let folder = folders.get(path);
      if (!folder) {
        folder = {
          id: `folder:${path}`,
          label: part,
          type: "folder",
          children: [],
        };
        folders.set(path, folder);
        children.push(folder);
      }
      children = folder.children || [];
      parentPath = path;
    });
  });

  return tree;
});

const treeExpandedKeys = computed(() => {
  if (!normalizedKeySearchKeyword.value) return [];

  const keys = new Set<string>();
  filteredKeyList.value.forEach((item) => {
    const parts = item.key.split("/").filter(Boolean);
    let path = "";
    parts.slice(0, -1).forEach((part) => {
      path += `/${part}`;
      keys.add(`folder:${path}`);
    });
  });
  return [...keys];
});

const treeViewKey = computed(
  () =>
    `${normalizedKeySearchKeyword.value}:${keyList.value.map((item) => item.key).join("|")}`,
);

const handleTreeNodeClick = (node: KeyTreeNode) => {
  if (node.type === "key" && node.item) handleSelectKey(node.item);
};

const getKeySegments = (key: string) => {
  const keyword = keySearchKeyword.value.trim();
  if (!keyword) return [{ text: key, isMatched: false }];

  const escapeRegExp = (value: string) =>
    value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const matcher = new RegExp(`(${escapeRegExp(keyword)})`, "ig");
  const normalizedKeyword = keyword.toLowerCase();
  return key
    .split(matcher)
    .filter(Boolean)
    .map((text) => ({
      text,
      isMatched: text.toLowerCase() === normalizedKeyword,
    }));
};

const getTreeNodeSegments = (label: string) => {
  const keyword = normalizedKeySearchKeyword.value;
  if (keyword && keyword.includes(label.toLowerCase())) {
    return [{ text: label, isMatched: true }];
  }
  return getKeySegments(label);
};

const getLanguageExtension = (format: ContentFormat) => {
  switch (format) {
    case "json":
      return json();
    case "javascript":
      return javascript();
    case "xml":
      return xml();
    case "yaml":
      return yaml();
    case "toml":
      return StreamLanguage.define(toml);
    case "ini":
      return StreamLanguage.define(properties);
    case "lua":
      return StreamLanguage.define(lua);
    default:
      return [];
  }
};

const createEditor = () => {
  if (!editorRef.value) return;

  editorView?.destroy();
  editorView = new EditorView({
    state: EditorState.create({
      doc: editorContent.value,
      extensions: [
        lineNumbers(),
        history(),
        foldGutter(),
        drawSelection(),
        indentOnInput(),
        bracketMatching(),
        syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
        highlightActiveLine(),
        EditorView.lineWrapping,
        getLanguageExtension(selectedFormat.value),
        keymap.of([
          indentWithTab,
          ...defaultKeymap,
          ...historyKeymap,
          ...foldKeymap,
        ]),
        EditorView.updateListener.of((update) => {
          if (update.docChanged)
            editorContent.value = update.state.doc.toString();
        }),
      ],
    }),
    parent: editorRef.value,
  });
};

const syncEditorContent = (content: string) => {
  if (!editorView || editorView.state.doc.toString() === content) return;

  editorView.dispatch({
    changes: {
      from: 0,
      to: editorView.state.doc.length,
      insert: content,
    },
  });
};

const normalizeKeyList = (result: any): EtcdKeyItem[] => {
  const rows =
    result?.items ||
    result?.rows ||
    result?.keys ||
    (Array.isArray(result) ? result : []);
  if (!Array.isArray(rows)) return [];

  return rows
    .map((item) => (typeof item === "string" ? { key: item } : item))
    .filter(
      (item): item is EtcdKeyItem =>
        typeof item?.key === "string" && Boolean(item.key),
    );
};

const validateSecondaryPassword = () => {
  if (queryParams.secondary_password) return true;
  showToastFail("请输入 二级密码");
  return false;
};

const formatJson = (content: string) => {
  try {
    return JSON.stringify(JSON.parse(content), null, 2);
  } catch {
    return content;
  }
};

const formatXml = (content: string) => {
  const source = content.trim();
  if (!source) return source;

  try {
    const tokens = source.replace(/>\s*</g, "><").match(/<[^>]+>|[^<]+/g) || [];
    let depth = 0;
    const lines = tokens.reduce<string[]>((result, token) => {
      const current = token.trim();
      if (!current) return result;
      if (/^<\//.test(current)) depth = Math.max(depth - 1, 0);
      result.push(`${"  ".repeat(depth)}${current}`);
      if (/^<[^!?/][^>]*[^/]?>$/.test(current) && !/^<.*<\//.test(current))
        depth += 1;
      return result;
    }, []);
    return lines.join("\n");
  } catch {
    return content;
  }
};

const formatLineBasedContent = (content: string) =>
  content
    .split("\n")
    .map((line) => line.trimEnd())
    .join("\n")
    .replace(/\n{3,}/g, "\n\n");

const formatContent = (content: string, format: ContentFormat) => {
  if (format === "json") return formatJson(content);
  if (format === "xml") return formatXml(content);
  if (format === "text") return content;
  return formatLineBasedContent(content);
};

const isContentFormatValid = (content: string, format: ContentFormat) => {
  if (format === "text" || !content.trim()) return true;

  if (format === "json") {
    try {
      JSON.parse(content);
      return true;
    } catch {
      return false;
    }
  }

  if (format === "xml") {
    const document = new DOMParser().parseFromString(
      content,
      "application/xml",
    );
    return !document.querySelector("parsererror");
  }

  const language =
    format === "javascript"
      ? javascript().language
      : format === "yaml"
        ? yaml().language
        : format === "toml"
          ? StreamLanguage.define(toml)
          : format === "ini"
            ? StreamLanguage.define(properties)
            : StreamLanguage.define(lua);
  let hasError = false;
  language.parser.parse(content).iterate({
    enter: (node) => {
      if (node.type.isError) hasError = true;
    },
  });
  return !hasError;
};

const detectContentFormat = (content: string): ContentFormat => {
  try {
    JSON.parse(content);
    return "json";
  } catch {
    return "text";
  }
};

const getCurrentRevision = () =>
  Number(
    currentDetail.value?.mod_revision || currentDetail.value?.modRevision || 0,
  );

const getCurrentTtl = () => {
  const ttl = currentDetail.value?.lease_ttl as unknown;
  return ttl === undefined || ttl === null || ttl === "" ? 0 : ttl;
};

const formatStorageSize = (value?: number) => {
  const bytes = Number(value || 0);
  if (!bytes) return "0 B";

  const units = ["B", "KB", "MB", "GB", "TB"];
  const index = Math.min(
    Math.floor(Math.log(bytes) / Math.log(1024)),
    units.length - 1,
  );
  return `${(bytes / 1024 ** index).toFixed(index ? 1 : 0)} ${units[index]}`;
};

const getStorageSummary = () => {
  const quota = Number(registryStatus.value?.physical_db_size_quota || 0);
  if (quota) {
    return `${formatStorageSize(registryStatus.value?.physical_db_size_in_use)}/${formatStorageSize(quota)}`;
  }
  return formatStorageSize(
    registryStatus.value?.cluster_db_size_in_use ||
      registryStatus.value?.physical_db_size_in_use,
  );
};

const formatStoragePercent = (value?: number) =>
  `${Number(value || 0).toFixed(2)}%`;

const getStatusVersion = () =>
  registryStatus.value?.version ||
  registryStatus.value?.versions?.join("/") ||
  "-";

const queryRegistryStatus = async () => {
  if (!validateSecondaryPassword()) return;

  try {
    const { data: response } = await queryEtcdStatus({
      secondary_password: queryParams.secondary_password,
    });
    registryStatus.value = response?.result;
  } catch {
    registryStatus.value = undefined;
  }
};

const queryKeyList = async () => {
  if (!validateSecondaryPassword()) return;

  void queryRegistryStatus();
  listLoading.value = true;
  selectedKey.value = "";
  currentDetail.value = undefined;
  editorContent.value = "";
  originalContent.value = "";
  nextKey.value = "";
  hasMore.value = false;
  try {
    const { data: response } = await queryEtcdKeyList({
      prefix: queryParams.prefix || "/",
      limit: 100,
      secondary_password: queryParams.secondary_password,
    });
    const result = response?.result || {};
    keyList.value = normalizeKeyList(result);
    nextKey.value = result.next_key || result.nextKey || "";
    hasMore.value = Boolean(result.has_more ?? result.more ?? nextKey.value);
  } catch (error: any) {
    keyList.value = [];
    showToastFail(error?.err_msg || "获取 键列表失败");
  } finally {
    listLoading.value = false;
  }
};

const loadMoreKeys = async () => {
  if (!validateSecondaryPassword() || !nextKey.value || moreLoading.value)
    return;

  moreLoading.value = true;
  try {
    const { data: response } = await queryEtcdKeyList({
      prefix: queryParams.prefix || "/",
      last_key: nextKey.value,
      limit: 100,
      secondary_password: queryParams.secondary_password,
    });
    const result = response?.result || {};
    const rows = normalizeKeyList(result);
    const existingKeys = new Set(keyList.value.map((item) => item.key));
    keyList.value.push(...rows.filter((item) => !existingKeys.has(item.key)));
    nextKey.value = result.next_key || result.nextKey || "";
    hasMore.value = Boolean(result.has_more ?? result.more ?? nextKey.value);
  } catch (error: any) {
    showToastFail(error?.err_msg || "加载更多键失败");
  } finally {
    moreLoading.value = false;
  }
};

const handleSelectKey = async (item: EtcdKeyItem) => {
  if (!validateSecondaryPassword() || detailLoading.value) return;

  selectedKey.value = item.key;
  detailLoading.value = true;
  try {
    const { data: response } = await getEtcdKeyDetail({
      key: item.key,
      secondary_password: queryParams.secondary_password,
    });
    const result = response?.result || {};
    const value = typeof result.value === "string" ? result.value : "";
    selectedFormat.value = detectContentFormat(value);
    editorContent.value = formatContent(value, selectedFormat.value);
    originalContent.value = editorContent.value;
    currentDetail.value = {
      ...item,
      ...result,
      key: result.key || item.key,
      create_revision:
        result.create_revision ?? result.createRevision ?? item.create_revision,
      mod_revision:
        result.mod_revision ?? result.modRevision ?? item.mod_revision,
    };
  } catch (error: any) {
    selectedKey.value = "";
    currentDetail.value = undefined;
    editorContent.value = "";
    originalContent.value = "";
    showToastFail(error?.err_msg || "获取 键详情失败");
  } finally {
    detailLoading.value = false;
  }
};

const handleFormatChange = (format: ContentFormat) => {
  if (!isContentFormatValid(editorContent.value, format)) {
    showToastFail(`当前内容不符合 ${format.toUpperCase()} 格式`);
    return;
  }

  selectedFormat.value = format;
  editorContent.value = formatContent(editorContent.value, format);
};

const getSaveValue = () => {
  if (selectedFormat.value !== "json") return editorContent.value;

  try {
    return JSON.stringify(JSON.parse(editorContent.value));
  } catch {
    return editorContent.value;
  }
};

const handleSave = async () => {
  if (!currentDetail.value || !validateSecondaryPassword()) return;
  if (!isContentChanged.value) {
    showToastFail("内容未修改，无需保存");
    return;
  }

  const modRevision = getCurrentRevision();
  if (!modRevision) {
    showToastFail("未获取到键的修订版本，请刷新详情后重试");
    return;
  }

  try {
    await ElMessageBox.confirm(
      `确定保存对键「${selectedKey.value}」的修改吗？`,
      "保存确认",
      {
        confirmButtonText: "保存",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  saveLoading.value = true;
  showLoading("保存 键值中...");
  try {
    await updateEtcdKey({
      key: selectedKey.value,
      value: getSaveValue(),
      mod_revision: modRevision,
      secondary_password: queryParams.secondary_password,
    });
    showToastOk("键值已保存");
    await handleSelectKey({ key: selectedKey.value });
  } catch (error: any) {
    showToastFail(error?.err_msg || "保存 键值失败");
  } finally {
    saveLoading.value = false;
    hideLoading();
  }
};

watch(editorContent, (content) => {
  syncEditorContent(content);
});

watch(selectedFormat, () => {
  nextTick(createEditor);
});

watch(selectedKey, (key) => {
  if (key) {
    nextTick(createEditor);
    return;
  }

  editorView?.destroy();
  editorView = undefined;
});

onBeforeUnmount(() => {
  editorView?.destroy();
});
</script>

<style lang="scss" scoped>
.registry-center-page {
  display: flex;
  min-height: 0;
  height: 100%;
  flex-direction: column;
  box-sizing: border-box;
  padding: 4px 0 20px;
  overflow: hidden;
  background: transparent;

  .registry-toolbar,
  .registry-workspace,
  .key-list-panel,
  .detail-panel {
    min-height: 0;
  }

  .registry-header {
    flex: 0 0 auto;
    margin-bottom: 10px;
    padding: 12px 14px;
    border-radius: 8px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 6px rgb(31 45 61 / 7%);
  }

  .system-warning {
    flex: 0 0 auto;
    padding: 0 2px 7px;
    color: var(--el-color-danger);
    font-size: 12px;
    font-weight: 600;
    line-height: 1.5;
  }

  .registry-toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 8px 16px;
    flex: 0 0 auto;
    padding: 2px 2px 0;

    .toolbar-title {
      display: flex;
      min-width: 0;
      flex: 1 1 auto;
      flex-direction: column;
      gap: 3px;

      .toolbar-title-line {
        display: flex;
        align-items: baseline;
        gap: 10px;

        span {
          color: var(--el-text-color-secondary);
          font-size: 12px;
        }
      }

      .registry-status {
        display: flex;
        flex-wrap: wrap;
        gap: 2px 12px;
        color: var(--el-text-color-secondary);
        font-family: "SFMono-Regular", Consolas, monospace;
        font-size: 11px;
        line-height: 1.4;

        .status-warning {
          color: var(--el-color-warning);
        }
      }
    }

    .toolbar-form {
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: 7px;
    }

    .toolbar-field-label {
      flex: 0 0 auto;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      white-space: nowrap;

      &.is-required::before {
        margin-right: 3px;
        color: var(--el-color-danger);
        content: "*";
      }
    }

    .password-required-tip {
      flex: 0 0 100%;
      padding: 6px 9px;
      border-radius: 6px;
      color: var(--el-color-warning-dark-2);
      background: var(--el-color-warning-light-9);
      font-size: 12px;
      line-height: 1.5;
    }
  }

  .registry-workspace {
    min-height: 0;
    flex: 1;
    overflow: hidden;
    border-radius: 8px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 6px rgb(31 45 61 / 7%);
  }

  .registry-splitter {
    height: 100%;
  }

  .key-list-panel,
  .detail-panel {
    display: flex;
    height: 100%;
    min-height: 0;
    flex-direction: column;
    overflow: hidden;
    background: transparent;
  }

  .panel-header,
  .detail-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex: 0 0 auto;
    padding: 11px 12px;
  }

  .panel-actions {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 6px;

    .key-search {
      width: 128px;
    }

    .panel-icon-action {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      padding: 2px;
      border: 0;
      color: var(--el-text-color-regular);
      background: transparent;
      cursor: pointer;
      transition: color 0.2s ease;

      &:hover,
      &.is-active {
        color: var(--el-color-primary);
      }

      &:focus-visible {
        outline: 2px solid var(--el-color-primary-light-5);
        outline-offset: 2px;
      }

      &:disabled {
        color: var(--el-text-color-disabled);
        cursor: not-allowed;
      }

      .el-icon,
      .panel-tree-icon {
        font-size: 15px;
      }
    }
  }

  .panel-title {
    color: var(--el-text-color-primary);
    font-size: 14px;
    font-weight: 600;
  }

  .panel-subtitle {
    margin-top: 1px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }

  .key-list-scrollbar {
    flex: 1;
    min-height: 0;
    padding: 0 6px 6px;

    :deep(.el-scrollbar__bar) {
      display: none;
    }
  }

  .key-list {
    display: flex;
    flex-direction: column;
  }

  .key-list-item {
    &:not(:first-child) {
      border-top: 1px solid var(--el-border-color-lighter);
    }

    &:hover + .key-list-item,
    &.is-active + .key-list-item {
      border-top-color: transparent;
    }

    display: flex;
    width: 100%;
    min-width: 0;
    padding: 6px 6px;
    border-right: 0;
    border-bottom: 0;
    border-left: 0;
    border-radius: 0;
    color: var(--el-text-color-primary);
    background: transparent;
    cursor: pointer;
    text-align: left;
    transition:
      background-color 0.25s ease,
      color 0.25s ease,
      box-shadow 0.25s ease;

    &:hover {
      background: var(--el-color-primary-light-9);
    }

    &.is-active {
      border-radius: 0;
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      box-shadow: inset 3px 0 0 var(--el-color-primary);
      animation: key-list-selected 0.25s ease-out;

      .key-icon {
        color: var(--el-color-primary);
      }
    }

    .key-icon {
      display: inline-flex;
      flex: 0 0 auto;
      align-items: center;
      justify-content: center;
      width: 20px;
      color: var(--el-text-color-secondary);
      font-size: 14px;
    }

    .key-item-main {
      display: flex;
      min-width: 0;
      flex: 1;
      flex-direction: column;
      gap: 1px;
      padding-left: 4px;
    }

    .key-name {
      overflow: hidden;
      font-family: "SFMono-Regular", Consolas, monospace;
      font-size: 11px;
      line-height: 1.45;
      text-overflow: ellipsis;
      white-space: nowrap;

      .key-match {
        padding: 0 1px;
        border-radius: 2px;
        color: var(--el-color-danger);
        background: var(--el-color-danger-light-9);
        font-weight: 600;
      }
    }
  }

  .key-tree {
    --el-tree-node-hover-bg-color: var(--el-color-primary-light-9);

    background: transparent;

    :deep(.el-tree-node__content) {
      min-width: 0;
      height: 28px;
      padding-right: 6px;
    }

    :deep(.el-tree-node__expand-icon) {
      color: var(--el-text-color-secondary);
      font-size: 13px;
    }

    :deep(.el-tree-node:focus > .el-tree-node__content) {
      background: transparent;
    }
  }

  .tree-node {
    display: inline-flex;
    min-width: 0;
    height: 100%;
    flex: 1;
    align-items: center;
    gap: 5px;
    padding: 0 4px;
    border-radius: 0;
    color: var(--el-text-color-regular);

    &.is-key {
      cursor: pointer;
    }

    &.is-active {
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      box-shadow: inset 3px 0 0 var(--el-color-primary);
    }

    .tree-node-icon {
      flex: 0 0 auto;
      color: var(--el-text-color-secondary);
      font-size: 14px;
    }

    .tree-node-name {
      overflow: hidden;
      min-width: 0;
      font-family: "SFMono-Regular", Consolas, monospace;
      font-size: 11px;
      line-height: 1.45;
      text-overflow: ellipsis;
      white-space: nowrap;

      .key-match {
        padding: 0 1px;
        border-radius: 2px;
        color: var(--el-color-danger);
        background: var(--el-color-danger-light-9);
        font-weight: 600;
      }
    }
  }

  @keyframes key-list-selected {
    from {
      background: transparent;
      box-shadow: inset 0 0 0 transparent;
    }

    to {
      background: var(--el-color-primary-light-9);
      box-shadow: inset 3px 0 0 var(--el-color-primary);
    }
  }

  .key-list-footer {
    flex: 0 0 auto;
    padding: 8px;
    text-align: center;
  }

  .detail-key {
    display: flex;
    min-width: 0;
    flex: 1;
    flex-direction: column;
    gap: 3px;

    .detail-key-label {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    strong {
      overflow: hidden;
      color: var(--el-text-color-primary);
      font-family: "SFMono-Regular", Consolas, monospace;
      font-size: 14px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .editor-actions {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 8px;
  }

  .save-action {
    font-size: 12px;
  }

  .format-trigger {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    color: var(--el-text-color-regular);
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
    font-weight: 500;
    line-height: 1;
    cursor: pointer;
    transition: color 0.2s ease;

    &:hover {
      color: var(--el-color-primary);
    }

    .el-icon {
      font-size: 12px;
    }
  }

  .detail-meta {
    display: flex;
    flex: 0 0 auto;
    flex-wrap: wrap;
    gap: 8px 20px;
    padding: 0 16px 12px;
    color: var(--el-text-color-secondary);
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
  }

  .editor-wrapper {
    display: flex;
    min-height: 0;
    flex: 1;
    margin: 0 16px 16px;
    padding: 1px;
    overflow: hidden;
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);

    .content-editor {
      width: 100%;
      min-height: 0;
      height: 100%;
      overflow: hidden;

      :deep(.cm-editor) {
        height: 100%;
        outline: 0;
        color: var(--el-text-color-primary);
        background: var(--el-fill-color-extra-light);
      }

      :deep(.cm-scroller) {
        overflow: auto;
        font-family: "SFMono-Regular", Consolas, monospace;
        font-size: 13px;
        line-height: 1.7;
      }

      :deep(.cm-content) {
        padding: 14px 12px 14px 4px;
        caret-color: var(--el-color-primary);
      }

      :deep(.cm-gutters) {
        min-height: 100%;
        border: 0;
        color: var(--el-text-color-secondary);
        background: transparent;
      }

      :deep(.cm-activeLine),
      :deep(.cm-activeLineGutter) {
        background: var(--el-color-primary-light-9);
      }

      :deep(.cm-foldGutter .cm-gutterElement) {
        cursor: pointer;
      }

      :deep(.cm-tooltip) {
        border-color: var(--el-border-color);
        color: var(--el-text-color-primary);
        background: var(--el-bg-color-overlay);
      }
    }
  }

  .detail-empty {
    flex: 1;
  }
}

.format-option {
  display: inline-flex;
  min-width: 92px;
  font-family: "SFMono-Regular", Consolas, monospace;
  font-size: 12px;
}
</style>
