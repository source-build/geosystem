import Request from "@/utils/request";

export function queryFavoriteGroupList() {
  return Request.GET("/geo/media-release/favorite/group/list");
}

export function createFavoriteGroup(data: { name: string }) {
  return Request.POST("/geo/media-release/favorite/group", data);
}

export function updateFavoriteGroup(
  id: number | string,
  data: { name: string },
) {
  return Request.PUT(`/geo/media-release/favorite/group/${id}`, data);
}

export function deleteFavoriteGroup(id: number | string) {
  return Request.DELETE(`/geo/media-release/favorite/group/${id}`);
}

export function createMediaFavorite(data: {
  media_id: number | string;
  group_id?: number;
  group_name?: string;
}) {
  return Request.POST("/geo/media-release/favorite", data);
}

export function deleteMediaFavorite(id: number | string) {
  return Request.DELETE(`/geo/media-release/favorite/item/${id}`);
}

export function deleteMediaFavoriteByMediaId(mediaId: number | string) {
  return Request.DELETE(`/geo/media-release/favorite/media/${mediaId}`);
}

export function queryMediaFavoriteList(params: any) {
  return Request.GET("/geo/media-release/favorite/list", params);
}

export function queryMediaFavoriteIds() {
  return Request.GET("/geo/media-release/favorite/ids");
}
