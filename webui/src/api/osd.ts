import Request from "@/utils/request";

export function queryCosBucketAuth(params: any) {
  return Request.GET("/system/document-center/cos-bucket-auth", params);
}

export function queryOssBucketAuth() {
  return Request.GET("/system/document-center/oss-bucket-auth");
}

export function queryStaticAccessKey(isDir: string, key: string) {
  return Request.GET("/system/resource-dir/static-access-key", { isDir, key });
}

export function queryOsdDomain() {
  return Request.GET("/system/common/settings/osd-domain");
}
