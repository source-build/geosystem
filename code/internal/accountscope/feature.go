package accountscope

import (
	"context"

	"google.golang.org/grpc/metadata"
)

const featureBalanceKey = "geo-feature-balance"

// FeatureBalance 标记共享功能的余额查询。
func FeatureBalance(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, featureBalanceKey, "1")
}

// IsFeatureBalance 判断请求是否来自共享功能余额查询。
func IsFeatureBalance(ctx context.Context) bool {
	for _, value := range metadata.ValueFromIncomingContext(ctx, featureBalanceKey) {
		if value == "1" {
			return true
		}
	}
	return false
}

const featureReservationKey = "geo-feature-reservation"

// FeatureReservation 关联按明细结算的租户预扣记录。
func FeatureReservation(ctx context.Context, id string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, featureReservationKey, id)
}

// ReservationID 读取租户预扣记录关联编号。
func ReservationID(ctx context.Context) string {
	values := metadata.ValueFromIncomingContext(ctx, featureReservationKey)
	if len(values) == 1 {
		return values[0]
	}
	return ""
}
