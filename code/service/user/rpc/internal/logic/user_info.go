package logic

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type UserInfoLogic struct {
	userpb.UnimplementedUserInfoServer
	svcCtx *svc.ServiceContext
}

func NewUserInfoLogic(svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{svcCtx: svcCtx}
}

func (u UserInfoLogic) GetUserInfo(ctx context.Context, request *userpb.GetUserInfoRequest) (*userpb.UserInfoByteResponse, error) {
	if request.UserIdOpt.Id <= 0 && request.UserIdOpt.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}

	tx := u.svcCtx.DB.WithContext(ctx).Order("created_at DESC")
	if request.Fields != "" {
		tx = tx.Select(request.Fields)
	}

	if request.UserIdOpt.Id > 0 {
		tx = tx.Where("id = ?", request.UserIdOpt.Id)
	} else if request.UserIdOpt.PlatformId != "" {
		tx = tx.Where("platform_id = ?", request.UserIdOpt.PlatformId)
	}

	var userInfo models.User
	tx, err := fit.HandleGormQueryErrorFromTx(tx.Take(&userInfo))
	if err != nil {
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("用户不存在")
	}

	resultJson, err := json.Marshal(&userInfo)
	if err != nil {
		return nil, err
	}

	return &userpb.UserInfoByteResponse{Result: resultJson}, nil
}

func (u UserInfoLogic) BatchGetUserInfo(ctx context.Context, request *userpb.BatchGetUserInfoRequest) (*userpb.UserInfoByteResponse, error) {
	if len(request.Ids) == 0 {
		return nil, errors.New("用户id列表不能为空")
	}

	tx := u.svcCtx.DB.WithContext(ctx)
	if request.Fields != "" {
		tx = tx.Select(request.Fields)
	}

	var users []models.User
	if err := fit.HandleGormQueryError(tx.Where("id IN ?", request.Ids).Find(&users).Error); err != nil {
		flog.Error("batch query users failed", zap.Error(err))
		return nil, err
	}

	resultJson, err := json.Marshal(&users)
	if err != nil {
		return nil, err
	}

	return &userpb.UserInfoByteResponse{Result: resultJson}, nil
}

func (u UserInfoLogic) GetUserPlatformId(ctx context.Context, request *userpb.GetUserPlatformIdRequest) (*userpb.GetUserPlatformIdResponse, error) {
	if request.UserId <= 0 {
		return nil, errors.New("请传入用户id")
	}

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("platform_id").Take(&user, request.UserId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if userTx.RowsAffected == 0 {
		return nil, errors.New("用户不存在")
	}

	return &userpb.GetUserPlatformIdResponse{PlatformId: user.PlatformID}, nil
}

func (u UserInfoLogic) IsIdentification(ctx context.Context, request *userpb.UserInfoIdRequest) (*userpb.UserInfoSuccessResponse, error) {
	var user models.User
	tx := u.svcCtx.DB.WithContext(ctx).Select("identification")
	if request.Id > 0 {
		tx = tx.Where("id = ?", request.Id)
	} else if request.PlatformId != "" {
		tx = tx.Where("platform_id = ?", request.PlatformId)
	}

	userTx, err := fit.HandleGormQueryErrorFromTx(tx.Take(&user))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if userTx.RowsAffected == 0 {
		return nil, errors.New("用户不存在")
	}

	return &userpb.UserInfoSuccessResponse{Success: user.Identification == 1}, nil
}

func (u UserInfoLogic) GetWechatJsOpenid(ctx context.Context, request *userpb.GetWechatJsOpenidRequest) (*userpb.GetUserWechatJsOpenidResponse, error) {
	if request.UserIdOpt.Id <= 0 && request.UserIdOpt.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}
	if request.UserType == "" {
		return &userpb.GetUserWechatJsOpenidResponse{Code: 1}, nil
	}

	userId := request.UserIdOpt.Id
	if userId <= 0 && request.UserIdOpt.PlatformId != "" {
		var user models.User
		tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("id").Take(&user, "platform_id = ?", request.UserIdOpt.PlatformId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}

		if tx.RowsAffected == 0 {
			return &userpb.GetUserWechatJsOpenidResponse{Code: 1}, nil
		}

		userId = uint64(user.ID)
	}

	var identityType biztype.UserIdentityType
	if request.UserType == "U" {
		identityType = biztype.UserIdentityTypeUserWeChatH5
	}
	if request.UserType == "M" {
		identityType = biztype.UserIdentityTypeOfficialAccount
	}

	var userAuth models.UserAuth
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("identifier").Where("user_id = ? AND identity_type = ?", userId, identityType).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if tx.RowsAffected == 0 || userAuth.Identifier == "" {
		return &userpb.GetUserWechatJsOpenidResponse{Code: 1}, nil
	}

	return &userpb.GetUserWechatJsOpenidResponse{Code: fres.StatusOK, Openid: userAuth.Identifier}, nil
}

func (u UserInfoLogic) GetUserWechatMpOpenid(ctx context.Context, request *userpb.UserInfoIdRequest) (*userpb.GetUserWechatJsOpenidResponse, error) {
	if request.Id <= 0 && request.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}

	userId := request.Id
	if userId <= 0 && request.PlatformId != "" {
		var user models.User
		tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("id").Take(&user, "platform_id = ?", request.PlatformId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}

		if tx.RowsAffected == 0 {
			return &userpb.GetUserWechatJsOpenidResponse{Code: 1}, nil
		}

		userId = uint64(user.ID)
	}

	var userAuth models.UserAuth
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("identifier").Where("user_id = ? AND identity_type = ?", userId, biztype.UserIdentityTypeUserWeChatMp).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if tx.RowsAffected == 0 || userAuth.Identifier == "" {
		return &userpb.GetUserWechatJsOpenidResponse{Code: 1}, nil
	}

	return &userpb.GetUserWechatJsOpenidResponse{Code: fres.StatusOK, Openid: userAuth.Identifier}, nil
}

func (u UserInfoLogic) GetUserAlipayMpOpenid(ctx context.Context, request *userpb.UserInfoIdRequest) (*userpb.GetUserAlipayMpOpenidResponse, error) {
	if request.Id <= 0 && request.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}

	userId := request.Id
	if userId <= 0 && request.PlatformId != "" {
		var user models.User
		tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("id").Take(&user, "platform_id = ?", request.PlatformId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}

		if tx.RowsAffected == 0 {
			return &userpb.GetUserAlipayMpOpenidResponse{Code: 1}, nil
		}

		userId = uint64(user.ID)
	}

	var userAuth models.UserAuth
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("identifier").Where("user_id = ? AND identity_type = ?", userId, biztype.UserIdentityTypeUserAlipayMp).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if tx.RowsAffected == 0 || userAuth.Identifier == "" {
		return &userpb.GetUserAlipayMpOpenidResponse{Code: 1}, nil
	}

	return &userpb.GetUserAlipayMpOpenidResponse{Code: fres.StatusOK, Openid: userAuth.Identifier}, nil
}

func (u UserInfoLogic) GetMerchantWechatMpOpenid(ctx context.Context, request *userpb.UserInfoIdRequest) (*userpb.GetMerchantWechatMPOpenidResponse, error) {
	if request.Id <= 0 && request.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}

	userId := request.Id
	if userId <= 0 && request.PlatformId != "" {
		var user models.User
		tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("id").Take(&user, "platform_id = ?", request.PlatformId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}
		if tx.RowsAffected == 0 {
			return &userpb.GetMerchantWechatMPOpenidResponse{Code: 1}, nil
		}

		userId = uint64(user.ID)
	}

	var userAuth models.UserAuth
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("identifier").Where("user_id = ? AND identity_type = ?", userId, biztype.UserIdentityTypeMerchantWeChatMp).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if tx.RowsAffected == 0 || userAuth.Identifier == "" {
		return &userpb.GetMerchantWechatMPOpenidResponse{Code: 1}, nil
	}

	return &userpb.GetMerchantWechatMPOpenidResponse{Code: fres.StatusOK, Openid: userAuth.Identifier}, nil
}

func (u UserInfoLogic) GetUserPhone(ctx context.Context, request *userpb.UserInfoIdRequest) (*userpb.GetUserPhoneResponse, error) {
	if request.Id <= 0 && request.PlatformId == "" {
		return nil, errors.New("请传入用户id或平台id")
	}

	userId := request.Id
	if userId <= 0 && request.PlatformId != "" {
		var user models.User
		tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("id").Take(&user, "platform_id = ?", request.PlatformId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}

		if tx.RowsAffected == 0 {
			return &userpb.GetUserPhoneResponse{Code: 1}, nil
		}

		userId = uint64(user.ID)
	}

	var userAuth models.UserAuth
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("identifier").Where("user_id = ? AND identity_type = ?", userId, biztype.UserIdentityTypeUserPhone).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if tx.RowsAffected == 0 || userAuth.Identifier == "" {
		return &userpb.GetUserPhoneResponse{Code: 1}, nil
	}

	return &userpb.GetUserPhoneResponse{Code: fres.StatusOK, Phone: userAuth.Identifier}, nil
}

func (u UserInfoLogic) IsRoleUsed(ctx context.Context, request *userpb.IsRoleUsedRequest) (*userpb.IsRoleUsedResponse, error) {
	if request.RoleName == "" {
		return nil, errors.New("角色名不能为空")
	}

	count, err := sqlutil.Count(u.svcCtx.DB.WithContext(ctx).Model(&models.User{}).Where("roles LIKE ?", "%"+request.RoleName+"%"), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &userpb.IsRoleUsedResponse{Used: count > 0}, nil
}

func (u UserInfoLogic) SyncUserRoles(ctx context.Context, request *userpb.SyncUserRolesRequest) (*userpb.SyncUserRolesResponse, error) {
	if request.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}

	if err := u.svcCtx.DB.WithContext(ctx).Model(&models.User{}).Where("id = ?", request.UserId).Update("roles", request.Roles).Error; err != nil {
		flog.Error("同步用户角色失败", zap.Error(err))
		return nil, err
	}

	return &userpb.SyncUserRolesResponse{Success: true}, nil
}
