import { ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { deleteSiteProject, type SiteProject } from "@/api/biz/siteBuilder";

export function useProjectDeletion() {
  const deletingId = ref<number | null>(null);

  async function removeProject(
    project: Pick<SiteProject, "id" | "name">,
  ): Promise<boolean> {
    if (deletingId.value !== null) return false;
    const { id, name } = project;
    deletingId.value = id;
    try {
      try {
        await ElMessageBox.confirm(
          `确定删除“${name}”吗？项目将从列表移除，若为分站将同时解除归属。历史记录与云文件保留，删除后不能在页面恢复。`,
          "删除站点项目",
          {
            type: "warning",
            confirmButtonText: "删除",
            cancelButtonText: "取消",
            closeOnClickModal: false,
          },
        );
      } catch {
        return false;
      }
      const { data: response } = await deleteSiteProject(id);
      if (response.code !== 0) throw response;
      ElMessage.success("项目已删除");
      return true;
    } catch (error: any) {
      ElMessage.error(error?.err_msg || "删除项目失败");
      return false;
    } finally {
      deletingId.value = null;
    }
  }

  return { deletingId, removeProject };
}
