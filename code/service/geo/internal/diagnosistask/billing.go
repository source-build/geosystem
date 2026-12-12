package diagnosistask

import (
	"context"
	"fmt"
	"strings"

	"github.com/source-build/go-fit/fres"
	"google.golang.org/grpc"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const platformPrefixAdmin = "1"

type Payer struct {
	TenantId   string
	UserId     uint
	PlatformId string
}

func (p Payer) IsTenantPayer() bool {
	return strings.HasPrefix(p.PlatformId, platformPrefixAdmin)
}

func (p Payer) CheckBalance(ctx context.Context, conn grpc.ClientConnInterface, amount float64) (bool, error) {
	sufficient, _, err := p.checkBalance(ctx, conn, amount)
	return sufficient, err
}

func (p Payer) AvailableBalance(ctx context.Context, conn grpc.ClientConnInterface, amount float64) (float64, error) {
	_, balance, err := p.checkBalance(ctx, conn, amount)
	return balance, err
}

func (p Payer) checkBalance(ctx context.Context, conn grpc.ClientConnInterface, amount float64) (bool, float64, error) {
	if p.IsTenantPayer() {
		resp, err := userpb.NewTenantAccountClient(conn).CheckTenantBalance(ctx, &userpb.CheckTenantBalanceRequest{
			TenantId: p.TenantId,
			Amount:   amount,
		})
		if err != nil {
			return false, 0, err
		}
		if resp.Code != fres.StatusOK {
			return false, 0, fmt.Errorf("检查租户算力失败 code=%d", resp.Code)
		}
		return resp.Sufficient, resp.Balance, nil
	}

	resp, err := userpb.NewUserAccountClient(conn).CheckBalance(ctx, &userpb.CheckBalanceRequest{
		UserId: uint64(p.UserId),
		Amount: amount,
	})
	if err != nil {
		return false, 0, err
	}
	if resp.Code != fres.StatusOK {
		return false, 0, fmt.Errorf("检查算力失败 code=%d", resp.Code)
	}
	return resp.Sufficient, resp.Balance, nil
}

func (p Payer) PreDeduct(ctx context.Context, conn grpc.ClientConnInterface, amount float64, subject, bizType, bizId string) error {
	if p.IsTenantPayer() {
		resp, err := userpb.NewTenantAccountClient(conn).TenantPreDeduct(ctx, &userpb.TenantPowerRequest{
			TenantId:   p.TenantId,
			OperatorId: uint64(p.UserId),
			Amount:     amount,
			Subject:    subject,
			BizType:    bizType,
			BizId:      bizId,
		})
		if err != nil {
			return err
		}
		if resp.Code != fres.StatusOK {
			return fmt.Errorf("租户预扣款失败 code=%d", resp.Code)
		}
		return nil
	}

	resp, err := userpb.NewUserAccountClient(conn).PreDeduct(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(p.UserId),
		Amount:  amount,
		Subject: subject,
		BizType: bizType,
		BizId:   bizId,
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("预扣款失败 code=%d", resp.Code)
	}
	return nil
}

func (p Payer) ReturnPreDeduct(ctx context.Context, conn grpc.ClientConnInterface, amount float64, subject, bizType, bizId string) error {
	if p.IsTenantPayer() {
		resp, err := userpb.NewTenantAccountClient(conn).ReturnTenantPreDeduct(ctx, &userpb.TenantPowerRequest{
			TenantId:   p.TenantId,
			OperatorId: uint64(p.UserId),
			Amount:     amount,
			Subject:    subject,
			BizType:    bizType,
			BizId:      bizId,
		})
		if err != nil {
			return err
		}
		if resp.Code != fres.StatusOK {
			return fmt.Errorf("退回租户预扣款失败 code=%d", resp.Code)
		}
		return nil
	}

	resp, err := userpb.NewUserAccountClient(conn).ReturnPreDeduct(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(p.UserId),
		Amount:  amount,
		Subject: subject,
		BizType: bizType,
		BizId:   bizId,
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("退回预扣款失败 code=%d", resp.Code)
	}
	return nil
}

func (p Payer) DeductFrozen(ctx context.Context, conn grpc.ClientConnInterface, amount float64, subject, bizType, bizId string) error {
	if p.IsTenantPayer() {
		resp, err := userpb.NewTenantAccountClient(conn).DeductTenantFrozen(ctx, &userpb.TenantPowerRequest{
			TenantId:   p.TenantId,
			OperatorId: uint64(p.UserId),
			Amount:     amount,
			Subject:    subject,
			BizType:    bizType,
			BizId:      bizId,
		})
		if err != nil {
			return err
		}
		if resp.Code != fres.StatusOK {
			return fmt.Errorf("扣除租户冻结算力失败 code=%d", resp.Code)
		}
		return nil
	}

	resp, err := userpb.NewUserAccountClient(conn).DeductFrozen(ctx, &userpb.PreDeductRequest{
		UserId:  uint64(p.UserId),
		Amount:  amount,
		Subject: subject,
		BizType: bizType,
		BizId:   bizId,
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("扣除冻结算力失败 code=%d", resp.Code)
	}
	return nil
}
