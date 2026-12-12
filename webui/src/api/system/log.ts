import Request from "@/utils/request";

export interface SystemLogHit {
  _index: string;
  _id: string;
  _score?: number | null;
  sort?: string[];
  _source: {
    "@timestamp": string;
    service?: {
      name?: string;
      role?: string;
    };
    log?: {
      source?: string;
      content?: string;
      offset?: number;
      file?: {
        name?: string;
        path?: string;
      };
    };
    host?: {
      name?: string;
    };
  };
}

export interface SystemLogPageResult {
  rows: SystemLogHit[];
  total: number;
}

export function querySystemLogList(params: any) {
  return Request.GET("/system/logs/list", params);
}
