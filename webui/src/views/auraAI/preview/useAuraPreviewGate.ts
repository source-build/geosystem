import { ElMessageBox } from "element-plus";
import { AURA_PREVIEW_CONFIG } from "./config";

type AuraAction = keyof typeof AURA_PREVIEW_CONFIG.actions;

export function useAuraPreviewGate() {
  // 这里只说明限制，不提供可以触发真实操作的继续分支。
  const requireFullEdition = async (
    capability: string,
    action: AuraAction = "generate",
    description?: string,
  ): Promise<void> => {
    try {
      await ElMessageBox.alert(
        description || AURA_PREVIEW_CONFIG.actions[action],
        `${capability} · 完整版能力`,
        {
          confirmButtonText: "继续浏览",
          type: "info",
          customStyle: { maxWidth: "460px" },
        },
      );
    } catch {
      // 关闭提示后留在预览页。
    }
  };

  return { requireFullEdition };
}
