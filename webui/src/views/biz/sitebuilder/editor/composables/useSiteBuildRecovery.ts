import { computed, onBeforeUnmount, ref, watch, type Ref } from "vue";
import { v4 as uuidv4 } from "uuid";
import { ElMessageBox } from "element-plus";
import {
  retrySiteBuild,
  settleSiteBuild,
  type SiteBuildHistoryItem,
} from "@/api/biz/siteBuilder";

export function useSiteBuildRecovery(
  projectId: Ref<number>,
  options: {
    blocked: () => boolean;
    track: (id: number) => void;
    refresh: () => Promise<void>;
  },
) {
  const retryingId = ref<number>();
  const settlingId = ref<number>();
  const busy = computed(() => !!retryingId.value || !!settlingId.value);
  const keys = new Map<string, string>();
  let generation = 0;

  function retryKey(id: number) {
    const key = `sitebuilder:retry:${projectId.value}:${id}`;
    let value = keys.get(key);
    try {
      value ||= sessionStorage.getItem(key) || undefined;
    } catch {}
    value ||= uuidv4();
    keys.set(key, value);
    try {
      sessionStorage.setItem(key, value);
    } catch {}
    return value;
  }

  async function handleRetry(item: SiteBuildHistoryItem) {
    if (
      options.blocked() ||
      busy.value ||
      item.status !== "failed" ||
      !item.can_resume ||
      !["free", "refunded"].includes(item.billing_status)
    )
      return;
    const current = generation;
    retryingId.value = item.id;
    try {
      await ElMessageBox.confirm(
        `将创建新任务，沿用本次构建冻结的原始快照，不使用当前编辑器草稿。${(item.saved_pages || 0) > 0 ? `已保存 ${item.saved_pages} 页，兼容页面可复用。` : "将基于原快照重新生成页面。"}${item.deduct_amount > 0 ? `原任务费用已退回，新任务将重新预扣 ${item.deduct_amount} 算力，按原金额结算。` : "本次任务免费。"}内部自动重试不另收重试费。确认继续？`,
        "确认续建",
        {
          type: "warning",
          confirmButtonText: "创建续建任务",
          cancelButtonText: "取消",
        },
      );
    } catch {
      if (current === generation) retryingId.value = undefined;
      return;
    }
    try {
      if (current !== generation || options.blocked()) return;
      const { data } = await retrySiteBuild(item.id, retryKey(item.id));
      if (current !== generation) return;
      if (data.code !== 0 || !Number(data.result?.id)) throw data;
      options.track(Number(data.result.id));
      showToastSuccess("续建任务已提交，正在跟踪新任务");
      await options.refresh();
    } catch (error: any) {
      if (current === generation) {
        showToastFail(
          error?.err_msg ||
            "续建提交未确认，可重新点击续建查询同一任务，请勿另建任务",
        );
        await options.refresh();
      }
    } finally {
      if (current === generation) retryingId.value = undefined;
    }
  }

  async function handleSettle(item: SiteBuildHistoryItem) {
    if (options.blocked() || busy.value) return;
    const current = generation;
    settlingId.value = item.id;
    try {
      await ElMessageBox.confirm(
        "仅重试本任务待处理的结算或退款，不重新构建页面，也不创建新的预扣任务。确认继续？",
        "恢复账务",
        {
          type: "warning",
          confirmButtonText: "恢复账务",
          cancelButtonText: "取消",
        },
      );
    } catch {
      if (current === generation) settlingId.value = undefined;
      return;
    }
    try {
      if (current !== generation || options.blocked()) return;
      const { data } = await settleSiteBuild(item.id);
      if (current !== generation) return;
      if (data.code !== 0) throw data;
      options.track(item.id);
      showToastSuccess("已请求恢复账务，状态将持续更新");
      await options.refresh();
    } catch (error: any) {
      if (current === generation) {
        options.track(item.id);
        showToastFail(
          error?.err_msg || "账务恢复请求未确认，请稍后查看任务状态",
        );
        await options.refresh();
      }
    } finally {
      if (current === generation) settlingId.value = undefined;
    }
  }

  watch(projectId, () => {
    generation++;
    retryingId.value = undefined;
    settlingId.value = undefined;
  });
  onBeforeUnmount(() => {
    generation++;
  });
  return {
    retryingId,
    settlingId,
    recoveryBusy: busy,
    handleRetry,
    handleSettle,
  };
}
