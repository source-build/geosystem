import { ElMessageBox } from "element-plus";
import { getArticleDetail } from "@/api/biz/article";
import { getTopicDetail } from "@/api/biz/topic";
import Request from "@/utils/request";

const endpoint = "/geo/media-release/media-resources";
const catalog = endpoint + "/catalog";

type MediaType = "normal" | "short_video" | "xiaohongshu";
type Submission = {
  media_id: string | number;
  article_id?: string | number;
  topic_id?: string | number;
  media_types?: string;
  content?: string;
  title?: string;
  reprint_url?: string;
  images?: string[];
  video?: string;
  remark?: string;
};

export type CemaMarketingMediaSubmissionPayload = Submission;
export type CemaMarketingWechatMediaSubmissionPayload = Submission;
export type CemaMarketingWeiboMediaSubmissionPayload = Submission;
export type CemaMarketingXiaohongshuMediaSubmissionPayload = Submission;
export type CemaMarketingShortVideoMediaSubmissionPayload = Submission;

export const queryCatalogFacets = (category_id: number) => Request.GET(catalog + "/facets", { category_id });
export const queryCemaMarketingMediaList = (params: any) => Request.GET(catalog + "/media", params);
export const queryCemaMarketingShortVideoList = (params: any) => Request.GET(catalog + "/short-video", params);
export const queryCemaMarketingXiaohongshuList = (params: any) => Request.GET(catalog + "/xhs", params);
export const queryCemaMarketingCategoryList = (params?: any) => Request.GET(catalog + "/categories", params);
export const queryCemaMarketingPropertyList = (params?: any) => Request.GET(catalog + "/properties", params);
export const queryCemaMarketingXiaohongshuCategoryList = () => Request.GET(catalog + "/xhs/categories");
export const queryCemaMarketingFavoriteGroupList = () => Request.GET(catalog + "/favorite/group/list");
export const queryCemaMarketingFavoriteIds = (media_type: MediaType) =>
  Request.GET(catalog + "/favorite/ids", { media_type });
export const createCemaMarketingFavoriteGroup = (data: { name: string }) =>
  Request.POST(catalog + "/favorite/group", data);
export const createCemaMarketingFavorite = (data: {
  group_id: number | string;
  media_type: MediaType;
  provider_media_id: number | string;
}) => Request.POST(catalog + "/favorite", data);
export const deleteCemaMarketingFavoriteByMedia = (type: MediaType, id: number | string) =>
  Request.DELETE(catalog + "/favorite/media/" + type + "/" + encodeURIComponent(String(id)));

let balanceRequest: Promise<any> | undefined;
let balanceUntil = 0;

export function queryCemaMarketingSubmissionAccount() {
  if (balanceRequest && Date.now() < balanceUntil) return balanceRequest;
  balanceUntil = Date.now() + 30_000;
  balanceRequest = Request.GET(endpoint + "/balance").then(({ data }) => ({
    data: { result: { balance: data.result.balance_fen } },
  })).catch((error) => {
    balanceRequest = undefined;
    throw error;
  });
  return balanceRequest;
}

const pendingQuotes = new Map<string, string>();

type SubmissionDisplay = { category: number; mediaName: string };

async function submit(data: Submission, expectedAmount: number | null, display: SubmissionDisplay) {
  const categoryID = display.category;
  const article = data.article_id ? (await getArticleDetail(data.article_id)).data.result : undefined;
  const topic = data.topic_id ? (await getTopicDetail(data.topic_id)).data.result : undefined;
  const title = data.title ?? article?.title ?? topic?.title ?? topic?.content ?? topic?.name;
  const content = data.content ?? article?.content ?? title;
  if (!title || !content) throw { err_msg: "无法读取投稿标题或正文" };
  const order = {
    title,
    content,
    format: "markdown",
    reprint_url: data.reprint_url,
    video: data.video,
    images: data.images,
    remark: data.remark,
  };
  const key = JSON.stringify([categoryID, String(data.media_id), data.media_types, order]);
  let quoteID = pendingQuotes.get(key);
  if (!quoteID) {
    const { data: quote } = await Request.POST(endpoint + "/quotes", {
      media_id: String(data.media_id),
      category_id: categoryID,
      media_type: data.media_types ?? "",
    });
    quoteID = String(quote.result.id);
    if (expectedAmount !== quote.result.amount_fen) {
      try {
        await ElMessageBox.confirm(
          `实时报价为 ${quote.result.amount_fen} 算力（¥${(quote.result.amount_fen / 100).toFixed(2)}），请确认。`,
          "确认实时报价",
          { confirmButtonText: "确认扣款", cancelButtonText: "取消" },
        );
      } catch {
        throw { err_msg: "已取消投稿" };
      }
    }
    pendingQuotes.set(key, quoteID);
  }

  try {
    const result = await Request.request({
      url: endpoint + "/orders",
      method: "POST",
      params: {
        ...order,
        quote_id: quoteID,
        display_media_name: display.mediaName,
        display_category_id: categoryID,
        display_media_type: data.media_types,
        display_submission_mode: data.reprint_url ? 2 : 1,
      },
      headers: { "Idempotency-Key": quoteID },
      timeout: 65_000,
    });
    pendingQuotes.delete(key);
    balanceRequest = undefined;
    if (result.data.result.status === "rejected") {
      throw { err_msg: "渠道未受理投稿，款项已退回" };
    }
    sessionStorage.setItem("media-resource-last-order", result.data.result.id);
    return result;
  } catch (error) {
    const status = (error as { http_status?: number })?.http_status;
    if (status && status < 500) pendingQuotes.delete(key);
    throw error;
  }
}

export const submitCemaMarketingMedia = submit;
export const submitCemaMarketingWeiboMedia = submit;
export const submitCemaMarketingXiaohongshuMedia = submit;
export const submitCemaMarketingShortVideoMedia = submit;

export const queryCemaMarketingSubmissionOrderList = (params: Record<string, unknown>) =>
  Request.GET(endpoint + "/orders", params);

export const queryCemaMarketingSubmissionOrderDetail = (id: string | number) =>
  Request.GET(endpoint + "/orders/" + encodeURIComponent(String(id)) + "/detail");

export type MediaResourceOrderAction = "withdraw" | "urge" | "refund";

export const applyMediaResourceOrderAction = (id: string | number, action: MediaResourceOrderAction, reason = "") =>
  Request.POST(endpoint + "/orders/" + encodeURIComponent(String(id)) + "/" + action, { reason });
