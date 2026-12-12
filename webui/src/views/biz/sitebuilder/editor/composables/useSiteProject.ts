import { onBeforeUnmount, ref } from "vue";
import {
  getSiteProjectDetail,
  getSiteRevisionDetail,
  querySiteRevisionList,
  updateSiteProject,
  type SiteProject,
  type SiteRevision,
  type SiteRevisionSummary,
  type UpdateSiteProjectPayload,
} from "@/api/biz/siteBuilder";

export function useSiteProject() {
  const loading = ref(false);
  const project = ref<SiteProject>();
  const revision = ref<SiteRevision>();
  const revisionList = ref<SiteRevisionSummary[]>([]);
  let generation = 0;
  onBeforeUnmount(() => {
    generation++;
  });

  async function loadProject(projectId: number) {
    const current = ++generation;
    loading.value = true;
    project.value = undefined;
    revision.value = undefined;
    revisionList.value = [];
    try {
      const { data: projectResponse } = await getSiteProjectDetail(projectId);
      if (current !== generation) return;
      if (projectResponse.code !== 0) throw projectResponse;
      project.value = projectResponse.result;
      await loadRevisionList(projectId, current);
      if (current === generation && project.value?.current_revision_id)
        await loadRevision(project.value.current_revision_id, current);
    } catch (error: any) {
      if (current === generation)
        showToastFail(error?.err_msg || "加载站点项目失败");
    } finally {
      if (current === generation) loading.value = false;
    }
  }

  async function loadRevisionList(projectId: number, current = generation) {
    const { data: response } = await querySiteRevisionList(projectId);
    if (current !== generation) return;
    if (response.code !== 0) throw response;
    revisionList.value = response.result || [];
  }

  async function loadRevision(revisionId: number, current = generation) {
    const { data: response } = await getSiteRevisionDetail(revisionId);
    if (current !== generation) return;
    if (response.code !== 0) throw response;
    revision.value = response.result;
    return revision.value;
  }

  async function saveProject(
    projectId: number,
    data: UpdateSiteProjectPayload,
  ) {
    const { data: response } = await updateSiteProject(projectId, data);
    if (response.code !== 0) throw response;
    if (project.value?.id === projectId)
      project.value = { ...project.value, ...data };
  }

  return {
    loading,
    project,
    revision,
    revisionList,
    loadProject,
    loadRevisionList,
    loadRevision,
    saveProject,
  };
}
