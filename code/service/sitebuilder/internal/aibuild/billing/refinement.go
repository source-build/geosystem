package billing

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const RefinementPriceKey = "site_refinement_page_price"
const RefinementBizType = "site_refinement_agent"

func RefinementPrice(ctx context.Context, tenantID string) (float64, error) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return 0, err
	}
	resp, err := userpb.NewTenantPricingClient(conn).GetTenantPricing(ctx, &userpb.GetTenantPricingRequest{
		TenantId: tenantID, Key: RefinementPriceKey,
	})
	if err != nil {
		return 0, err
	}
	if resp.Exists && resp.Value > 0 {
		return resp.Value, nil
	}
	price := viper.GetFloat64("pricing." + RefinementPriceKey)
	if price < 0 {
		return 0, fmt.Errorf("站点优化定价无效")
	}
	return price, nil
}

func RefinementAmount(tokens int64, price float64) float64 {
	if tokens <= 0 || price <= 0 {
		return 0
	}
	return math.Ceil((float64(tokens)*price/1000000)*100-1e-8) / 100
}

func RefinementPreDeduct(ctx context.Context, userID, callID uint, amount float64) error {
	return refinementOperation(ctx, userID, callID, amount, "pre")
}

func RefinementDeductFrozen(ctx context.Context, userID, callID uint, amount float64) error {
	return refinementOperation(ctx, userID, callID, amount, "consume")
}

func RefinementReturnDeduct(ctx context.Context, userID, callID uint, amount float64) error {
	return refinementOperation(ctx, userID, callID, amount, "return")
}

func refinementOperation(ctx context.Context, userID, callID uint, amount float64, operation string) error {
	if amount <= 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	req := &userpb.PreDeductRequest{
		UserId: uint64(userID), Amount: amount,
		Subject: "AI站点优化Token消耗", BizType: RefinementBizType,
		BizId: strconv.FormatUint(uint64(callID), 10),
	}
	client := userpb.NewUserAccountClient(conn)
	var resp *userpb.PreDeductResponse
	switch operation {
	case "pre":
		resp, err = client.PreDeduct(ctx, req)
	case "consume":
		resp, err = client.DeductFrozen(ctx, req)
	case "return":
		resp, err = client.ReturnPreDeduct(ctx, req)
	default:
		return fmt.Errorf("未知的优化账务操作")
	}
	if err != nil {
		return err
	}
	if resp == nil || resp.Code != fres.StatusOK {
		return fmt.Errorf("站点优化账务操作失败: %s", operation)
	}
	return nil
}
