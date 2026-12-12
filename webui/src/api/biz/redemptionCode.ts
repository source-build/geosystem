import Request from "@/utils/request";

export function createRedemptionCode(data: {
  amount: number;
  quantity: number;
  remark?: string;
}) {
  return Request.POST("/user/tenant/redemption-code", data);
}

export function queryRedemptionCodeList(params: any) {
  return Request.GET("/user/tenant/redemption-code/list", params);
}

export function voidRedemptionCode(id: string | number) {
  return Request.DELETE(`/user/tenant/redemption-code/${id}`);
}
