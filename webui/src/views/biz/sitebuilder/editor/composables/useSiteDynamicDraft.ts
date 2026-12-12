import { computed, ref, watch, type Ref } from "vue";
import { v4 as uuidv4 } from "uuid";
import type {
  SiteDynamicData,
  SiteDynamicModule,
  SiteDynamicModuleType,
  SiteSpec,
} from "@/api/biz/siteBuilder";

export function useSiteDynamicDraft(
  siteSpec: Ref<SiteSpec>,
  activePageId: Ref<string>,
) {
  const dynamicData = ref<SiteDynamicData>({ schema_version: 1, pages: [] });
  const selectedDynamicId = ref("");
  const dynamicModules = computed(() => modulesForPage(activePageId.value));
  const selectedDynamicModule = computed(() =>
    dynamicModules.value.find((item) => item.id === selectedDynamicId.value),
  );

  function modulesForPage(pageId: string) {
    return (
      dynamicData.value.pages.find((page) => page.page_id === pageId)
        ?.modules || []
    );
  }

  function setDynamicData(value?: string | SiteDynamicData) {
    const parsed =
      typeof value === "string" && value
        ? JSON.parse(value)
        : value || undefined;
    if (parsed === null)
      throw new Error("动态数据模块配置为空值，请勿覆盖保存");
    const legacyEmpty =
      parsed && typeof parsed === "object" && !Object.keys(parsed).length;
    if (
      parsed &&
      !legacyEmpty &&
      (parsed.schema_version !== 1 || !Array.isArray(parsed.pages))
    ) {
      throw new Error("动态数据模块配置版本不支持，请勿覆盖保存");
    }
    if (
      parsed &&
      !legacyEmpty &&
      parsed.pages.some(
        (page: any) =>
          !page ||
          typeof page.page_id !== "string" ||
          !Array.isArray(page.modules) ||
          page.modules.some(
            (module: any) =>
              !module ||
              typeof module.id !== "string" ||
              !module.placement ||
              !module.config,
          ),
      )
    ) {
      throw new Error("动态数据模块配置结构无效，请勿覆盖保存");
    }
    dynamicData.value =
      parsed && !legacyEmpty
        ? JSON.parse(JSON.stringify(parsed))
        : { schema_version: 1, pages: [] };
    for (const page of dynamicData.value.pages) {
      for (const module of page.modules) {
        module.prompt ||= "";
        if (module.type === "carousel") delete module.config.page_size;
        if (module.type === "article_list" && !module.config.page_size)
          module.config.page_size = 6;
      }
    }
    selectedDynamicId.value = "";
  }

  function addDynamicModule(type: SiteDynamicModuleType) {
    if (!activePageId.value) return;
    let page = dynamicData.value.pages.find(
      (item) => item.page_id === activePageId.value,
    );
    if (!page) {
      page = { page_id: activePageId.value, modules: [] };
      dynamicData.value.pages.push(page);
    }
    if (page.modules.length >= 20) {
      showToastFail("每个页面最多添加20个动态数据模块");
      return;
    }
    const module: SiteDynamicModule = {
      id: `dynamic-${uuidv4()}`,
      type,
      visible: true,
      prompt: "",
      placement: { type: "page_end" },
      config: type === "carousel" ? {} : { page_size: 6, pagination: false },
    };
    page.modules.push(module);
    selectedDynamicId.value = module.id;
  }

  function removeDynamicPage(pageId: string) {
    dynamicData.value.pages = dynamicData.value.pages.filter(
      (page) => page.page_id !== pageId,
    );
  }

  function removeDynamicModule(id: string) {
    const page = dynamicData.value.pages.find(
      (item) => item.page_id === activePageId.value,
    );
    if (!page) return;
    page.modules = page.modules.filter((item) => item.id !== id);
    if (selectedDynamicId.value === id)
      selectedDynamicId.value = page.modules[0]?.id || "";
    if (!page.modules.length) removeDynamicPage(page.page_id);
  }

  function moveDynamicModule(id: string, direction: -1 | 1) {
    const modules = modulesForPage(activePageId.value);
    const index = modules.findIndex((item) => item.id === id);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= modules.length) return;
    [modules[index], modules[target]] = [modules[target], modules[index]];
  }

  function guardAnchorChange(pageId: string, blockId: string) {
    const dependent = modulesForPage(pageId).find(
      (item) =>
        item.placement.block_id === blockId &&
        ["before_block", "after_block"].includes(item.placement.type),
    );
    if (!dependent) return true;
    selectedDynamicId.value = dependent.id;
    showToastFail(
      "该静态模块被动态数据模块定位引用，请先在动态数据模块配置中调整位置",
    );
    return false;
  }

  function validateDynamicData() {
    const ids = new Set(
      siteSpec.value.pages.flatMap((page) =>
        page.blocks.map((block) => block.id),
      ),
    );
    const pages = new Set<string>();
    for (const dynamicPage of dynamicData.value.pages) {
      const page = siteSpec.value.pages.find(
        (item) => item.id === dynamicPage.page_id,
      );
      if (!page) return "动态数据模块配置引用的页面已不存在";
      if (pages.has(page.id)) return "同一页面的动态数据模块配置重复";
      pages.add(page.id);
      for (const module of dynamicPage.modules) {
        if (!module.id || ids.has(module.id))
          return "动态数据模块ID重复，请重新添加该模块";
        ids.add(module.id);
        if (!["carousel", "article_list"].includes(module.type))
          return "存在不支持的动态数据模块类型";
        if (module.prompt.length > 2000)
          return "动态数据模块设计要求最多2000字";
        if (module.type === "carousel" && !module.config.carousel_group_id)
          return `「${page.name}」的轮播模块尚未选择分组`;
        if (module.type === "article_list" && !module.config.category_id)
          return `「${page.name}」的文章模块尚未选择分类`;
        if (
          module.type === "article_list" &&
          (!module.config.page_size ||
            module.config.page_size < 1 ||
            module.config.page_size > 50 ||
            !Number.isInteger(module.config.page_size))
        ) {
          return "文章模块每页数量需为1至50";
        }
        if (["before_block", "after_block"].includes(module.placement.type)) {
          if (
            !page.blocks.some(
              (block) =>
                block.id === module.placement.block_id && block.visible,
            )
          ) {
            return `「${page.name}」的动态数据模块定位无效，请重新选择可见静态模块`;
          }
        } else if (
          !["page_start", "page_end"].includes(module.placement.type)
        ) {
          return "动态数据模块位置不支持";
        }
      }
    }
    return "";
  }

  function snapshotDynamicData(): SiteDynamicData {
    return JSON.parse(
      JSON.stringify({
        schema_version: 1,
        pages: dynamicData.value.pages.filter((page) => page.modules.length),
      }),
    );
  }

  watch(activePageId, () => {
    selectedDynamicId.value = "";
  });
  return {
    dynamicData,
    dynamicModules,
    selectedDynamicId,
    selectedDynamicModule,
    modulesForPage,
    setDynamicData,
    addDynamicModule,
    removeDynamicPage,
    removeDynamicModule,
    moveDynamicModule,
    guardAnchorChange,
    validateDynamicData,
    snapshotDynamicData,
  };
}
