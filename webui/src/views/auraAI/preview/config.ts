// 意境 AI 只读预览配置；不影响系统其他模块。
export const AURA_PREVIEW_CONFIG = {
  demoUser: {
    name: "体验用户",
    plan: "公开体验版",
    balance: 12680,
  },
  actions: {
    generate: "模型调用与套图生成属于完整版能力，体验版不会创建真实任务或消耗算力。",
    upload: "素材上传、云文件管理与对象存储能力仅在完整版开放。",
    share: "作品分享与公开案例管理属于完整版协作能力。",
    delete: "体验版数据为固定演示快照，不会执行删除操作。",
    recharge: "真实算力账户、套餐和充值能力仅在完整版开放。",
    useTemplate: "使用同款会回填配置并发起模型任务，该流程仅在完整版开放。",
    download: "原图与整套素材下载仅在完整版开放。",
  },
  publicGallery: {
    worksNotice: "我的作品为本地演示快照，不会读取正式账户数据",
  },
} as const;
