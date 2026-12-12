package billing

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const (
	KeyBasePrice      = "site_build_base_price"
	KeyExtraPagePrice = "site_build_extra_page_price"
	KeyFreePages      = "site_build_free_pages"
)

const BizType = "site_build"

type Pricing struct {
	BasePrice      float64
	ExtraPagePrice float64
	FreePages      int
}

func CalcAmount(ctx context.Context, tenantId string, pageCount int) (*Pricing, float64, error) {
	pricing := &Pricing{}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[billing] connect user rpc failed, fallback to system pricing", zap.Error(err))
	} else {
		client := userpb.NewTenantPricingClient(conn)
		pricing.BasePrice = tenantPricingValue(ctx, client, tenantId, KeyBasePrice)
		pricing.ExtraPagePrice = tenantPricingValue(ctx, client, tenantId, KeyExtraPagePrice)
		pricing.FreePages = int(tenantPricingValue(ctx, client, tenantId, KeyFreePages))
	}

	if pricing.BasePrice <= 0 {
		pricing.BasePrice = viper.GetFloat64("pricing.site_build_base_price")
	}
	if pricing.ExtraPagePrice <= 0 {
		pricing.ExtraPagePrice = viper.GetFloat64("pricing.site_build_extra_page_price")
	}
	if pricing.FreePages <= 0 {
		if sys := viper.GetFloat64("pricing.site_build_free_pages"); sys > 0 {
			pricing.FreePages = int(sys)
		} else {
			pricing.FreePages = 5
		}
	}

	extraPages := pageCount - pricing.FreePages
	if extraPages < 0 {
		extraPages = 0
	}
	amount := pricing.BasePrice + float64(extraPages)*pricing.ExtraPagePrice
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 || amount > 99999999.99 {
		return nil, 0, fmt.Errorf("构建价格配置无效")
	}
	return pricing, math.Round(amount*100) / 100, nil
}

func tenantPricingValue(ctx context.Context, client userpb.TenantPricingClient, tenantId, key string) float64 {
	resp, err := client.GetTenantPricing(ctx, &userpb.GetTenantPricingRequest{TenantId: tenantId, Key: key})
	if err != nil {
		flog.Error("[billing] get tenant pricing failed", zap.String("key", key), zap.Error(err))
		return 0
	}
	if !resp.Exists {
		return 0
	}
	return resp.Value
}

func EnsureBalance(ctx context.Context, userId uint, amount float64) error {
	if amount <= 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewUserAccountClient(conn).CheckBalance(ctx, &userpb.CheckBalanceRequest{
		UserId: uint64(userId),
		Amount: amount,
	})
	if err != nil {
		return err
	}
	if !resp.Sufficient {
		return fmt.Errorf("可用算力不足")
	}
	return nil
}

func PreDeduct(ctx context.Context, userId, buildID uint, siteName string, amount float64) error {
	if amount <= 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewUserAccountClient(conn).PreDeduct(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(userId),
		Amount:  amount,
		Subject: fmt.Sprintf("AI建站构建-%s", siteName),
		BizType: BizType,
		BizId:   strconv.FormatUint(uint64(buildID), 10),
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("预扣算力失败 code=%d", resp.Code)
	}
	return nil
}

func DeductFrozen(ctx context.Context, userId, buildID uint, siteName string, amount float64) error {
	if amount <= 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewUserAccountClient(conn).DeductFrozen(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(userId),
		Amount:  amount,
		Subject: fmt.Sprintf("AI建站构建-%s", siteName),
		BizType: BizType,
		BizId:   strconv.FormatUint(uint64(buildID), 10),
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("结算构建算力失败 code=%d", resp.Code)
	}
	return nil
}

func ReturnDeduct(ctx context.Context, userId, buildID uint, siteName string, amount float64) error {
	if amount <= 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewUserAccountClient(conn).ReturnPreDeduct(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(userId),
		Amount:  amount,
		Subject: fmt.Sprintf("AI建站构建退回-%s", siteName),
		BizType: BizType,
		BizId:   strconv.FormatUint(uint64(buildID), 10),
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("退回算力失败 code=%d", resp.Code)
	}
	return nil
}
