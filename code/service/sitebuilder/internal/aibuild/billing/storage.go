package billing

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const MinSiteBuildStorageBytes int64 = 10 * 1024

func EnsureSiteBuildStorage(ctx context.Context, tenantId string, userId uint) error {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewCloudFolderClient(conn).CheckCloudStorage(ctx, &userpb.CheckCloudStorageRequest{
		UserId: uint64(userId), TenantId: tenantId,
	})
	if err != nil {
		return err
	}
	if resp.Quota-resp.Used < MinSiteBuildStorageBytes {
		return fmt.Errorf("云空间剩余不足10KB，请清理或扩容")
	}
	return nil
}

func ChargeSiteBuildStorage(ctx context.Context, tenantId string, userId, buildId uint, storageKey string, sizeBytes int64, operationId string) error {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewCloudFolderClient(conn).ChargeSiteBuildStorage(ctx, &userpb.ChargeSiteBuildStorageRequest{
		UserId: uint64(userId), TenantId: tenantId, BuildId: uint64(buildId), StorageKey: storageKey,
		SizeBytes: sizeBytes, OperationId: operationId,
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("记录站点产物容量失败 code=%d", resp.Code)
	}
	return nil
}

func ReleaseSiteBuildStorage(ctx context.Context, tenantId string, userId uint, operationId string) error {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	resp, err := userpb.NewCloudFolderClient(conn).ReleaseSiteBuildStorage(ctx, &userpb.ReleaseSiteBuildStorageRequest{
		UserId: uint64(userId), TenantId: tenantId, OperationId: operationId,
	})
	if err != nil {
		return err
	}
	if resp.Code != fres.StatusOK {
		return fmt.Errorf("释放站点产物容量失败 code=%d", resp.Code)
	}
	return nil
}
