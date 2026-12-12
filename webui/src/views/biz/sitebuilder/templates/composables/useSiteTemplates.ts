import { onMounted, reactive, ref } from "vue";
import {
  querySiteTemplates,
  setSiteTemplateReaction,
  type SiteTemplate,
  type TemplateQuery,
  type TemplateScope,
} from "@/api/biz/siteTemplate";

export function useSiteTemplates() {
  const scope = ref<TemplateScope>("all");
  const query = reactive<TemplateQuery>({
    page: 1,
    page_size: 12,
    name: "",
    site_type: "",
  });
  const templateList = ref<SiteTemplate[]>([]);
  const total = ref(0);
  const loading = ref(false);
  const loadError = ref("");
  const reacting = reactive(new Set<string>());
  let loadVersion = 0;

  async function loadTemplates(reset = false) {
    if (reset) query.page = 1;
    const version = ++loadVersion;
    loading.value = true;
    loadError.value = "";
    try {
      const { data: response } = await querySiteTemplates(query, scope.value);
      if (version !== loadVersion) return;
      if (response.code !== 0) throw response;
      templateList.value = response.result?.rows || [];
      total.value = Number(response.result?.total || 0);
    } catch (error: any) {
      if (version !== loadVersion) return;
      templateList.value = [];
      total.value = 0;
      loadError.value = error?.err_msg || "加载模板失败，请重试";
    } finally {
      if (version === loadVersion) loading.value = false;
    }
  }

  async function reactToTemplate(
    item: SiteTemplate,
    kind: "like" | "favorite",
  ) {
    const key = `${item.id}:${kind}`;
    if (reacting.has(key)) return;
    const field = kind === "like" ? "liked" : "favorited";
    const count = kind === "like" ? "like_count" : "favorite_count";
    const enabled = !item[field];
    reacting.add(key);
    try {
      const { data: response } = await setSiteTemplateReaction(
        item.id,
        kind,
        enabled,
      );
      if (response.code !== 0) throw response;
      item[field] = enabled;
      item[count] = Math.max(0, Number(item[count] || 0) + (enabled ? 1 : -1));
      if (scope.value === "favorites" && kind === "favorite" && !enabled)
        await loadTemplates();
    } catch (error: any) {
      showToastFail(error?.err_msg || "操作失败，请重试");
    } finally {
      reacting.delete(key);
    }
  }

  onMounted(() => loadTemplates());
  return {
    scope,
    query,
    templateList,
    total,
    loading,
    loadError,
    reacting,
    loadTemplates,
    reactToTemplate,
  };
}
