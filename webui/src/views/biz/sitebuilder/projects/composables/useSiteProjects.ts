import { ref } from "vue";
import {
  querySiteArtifactList,
  querySiteProjectList,
  type SiteArtifact,
  type SiteProject,
} from "@/api/biz/siteBuilder";

export function useSiteProjects() {
  const loading = ref(false);
  const loadingMore = ref(false);
  const projectList = ref<SiteProject[]>([]);
  const total = ref(0);
  const keyword = ref("");
  const page = ref(1);
  const pageSize = ref(12);
  const hasMore = ref(true);
  const loadMoreError = ref("");
  let requestVersion = 0;

  const uniqueProjects = (projects: SiteProject[]) => {
    const ids = new Set<number>();
    return projects.filter((project) => {
      if (ids.has(project.id)) return false;
      ids.add(project.id);
      return true;
    });
  };

  async function requestProjects(
    targetPage: number,
    append: boolean,
    version: number,
  ) {
    if (append) loadingMore.value = true;
    else loading.value = true;

    try {
      const { data: response } = await querySiteProjectList({
        name: keyword.value || undefined,
        page: targetPage,
        page_size: pageSize.value,
      });
      if (response.code !== 0) throw response;
      if (version !== requestVersion) return;

      const rows = response.result?.rows || [];
      const nextProjects = append
        ? uniqueProjects([...projectList.value, ...rows])
        : uniqueProjects(rows);
      const appendedCount = nextProjects.length - projectList.value.length;

      projectList.value = nextProjects;
      total.value = Number(response.result?.total || 0);
      page.value = targetPage + 1;
      hasMore.value =
        nextProjects.length < total.value &&
        rows.length > 0 &&
        (!append || appendedCount > 0);
      loadMoreError.value = "";
    } catch (error: any) {
      if (version !== requestVersion) return;
      const message = error?.err_msg || "加载站点项目失败";
      if (append) loadMoreError.value = message;
      showToastFail(message);
    } finally {
      if (version === requestVersion) {
        if (append) loadingMore.value = false;
        else loading.value = false;
      }
    }
  }

  async function resetProjects() {
    const version = ++requestVersion;
    page.value = 1;
    total.value = 0;
    hasMore.value = true;
    loadMoreError.value = "";
    projectList.value = [];
    await requestProjects(1, false, version);
  }

  const loadMoreProjects = async () => {
    if (loading.value || loadingMore.value || !hasMore.value) return;
    await requestProjects(page.value, true, requestVersion);
  };

  const handleSearch = () => {
    resetProjects();
  };

  const refreshProjects = () => {
    resetProjects();
  };

  async function loadArtifacts(projectId: number): Promise<SiteArtifact[]> {
    try {
      const { data: response } = await querySiteArtifactList(projectId);
      if (response.code !== 0) throw response;
      return response.result || [];
    } catch (error: any) {
      showToastFail(error?.err_msg || "加载构建产物失败");
      return [];
    }
  }

  return {
    loading,
    loadingMore,
    projectList,
    total,
    keyword,
    page,
    pageSize,
    hasMore,
    loadMoreError,
    resetProjects,
    loadMoreProjects,
    refreshProjects,
    handleSearch,
    loadArtifacts,
  };
}
