package tenantlogic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4/json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/bizrole"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type DeptMemberLogic struct {
	DB       *gorm.DB
	Ctx      context.Context
	TenantId string
	Svc      *svc.ServiceContext
}

// CreateDeptMember 创建部门成员
func (l *DeptMemberLogic) CreateDeptMember(req tenantreq.CommonDeptMemberRequest) (any, error) {
	var dept models.Dept
	deptTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&dept, "tenant_id = ? AND id = ?", l.TenantId, req.DeptId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if deptTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "所选部门不存在")
	}

	count, err := sqlutil.Count(l.DB.Model(&models.DeptMember{}).Where("tenant_id = ? AND name = ?", l.TenantId, req.Name), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("租户中姓名 %s 已存在", req.Name))
	}

	count, err = sqlutil.Count(l.DB.Model(&models.DeptMember{}).Where("tenant_id = ? AND phone = ?", l.TenantId, req.LoginPhone), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("租户中手机号 %s 已存在", req.LoginPhone))
	}

	var bindUser *models.User
	if req.UserId > 0 {
		var user models.User
		userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,status,tenant_id").Take(&user, "id = ? AND tenant_id = ?", req.UserId, l.TenantId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if userTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "用户不存在或不属于当前租户")
		}
		if user.Status != 4 {
			return fres.ClientErrResp(fres.StatusClientErr, "该用户不是未绑定状态，无法复用")
		}
		bindUser = &user
	}

	roleName := req.DefaultRoleName
	if roleName == "" {
		roleName = bizrole.AdminUser
	} else {
		systemConn, err := frpc.NewClient("system")
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		defer systemConn.Close()

		resp, err := systempb.NewRoleManageClient(systemConn).CheckRoleExist(l.Ctx, &systempb.CheckRoleExistRequest{
			Role: roleName,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if !resp.Exist {
			return fres.ClientErrResp(fres.StatusClientErr, "所选角色不存在，请联系管理员处理")
		}
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		member := models.DeptMember{
			TenantId: l.TenantId,
			DeptId:   req.DeptId,
			Name:     req.Name,
			Number:   req.Number,
			Phone:    req.LoginPhone,
			IdCard:   req.IdCard,
		}
		err = tx.Create(&member).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		var userId uint

		if bindUser != nil {
			userId = bindUser.ID
			up := map[string]any{
				"nick_name": req.Name,
				"status":    0,
			}

			roles := []string{roleName}
			up["roles"] = strings.Join(roles, ",")

			err = tx.Model(&models.User{}).Where("id = ?", userId).Updates(up).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			pass, _ := fit.PasswordHash(req.InitPassword)
			err = tx.Create(&models.UserAuth{
				Credential:   pass,
				Identifier:   req.LoginPhone,
				UserID:       userId,
				TenantId:     l.TenantId,
				IdentityType: biztype.UserIdentityTypeTenant,
			}).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		} else {
			pass, _ := fit.PasswordHash(req.InitPassword)

			user := models.User{
				NickName:   req.Name,
				PlatformID: idgen.GenerateAdminUserPlatformID(),
				Roles:      roleName,
				TenantId:   l.TenantId,
				Status:     0,
			}
			err = tx.Create(&user).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = tx.Create(&models.UserAuth{
				Credential:   pass,
				Identifier:   req.LoginPhone,
				UserID:       user.ID,
				TenantId:     l.TenantId,
				IdentityType: biztype.UserIdentityTypeTenant,
			}).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			if err = tx.Create(&models.UserAccount{UserId: user.ID, TenantId: l.TenantId, MinWithdrawAmount: 100}).Error; err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			if err = tx.Create(&models.UserSetting{UserId: user.ID, TenantId: l.TenantId, AIDiagnoseMaxConcurrent: 5}).Error; err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			userId = user.ID
		}

		err = tx.Model(&member).Updates(map[string]any{"user_id": userId}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		authConn, err := frpc.NewClient("authentication")
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}
		defer authConn.Close()

		authRoles := []string{roleName}
		marshal, _ := json.Marshal(&authRoles)
		_, err = authenticationpb.NewPolicyGroupClient(authConn).AddGroupingPolicies(l.Ctx, &authenticationpb.AddGroupingPoliciesRequest{
			Id:    uint64(userId),
			Roles: marshal,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditDeptMember 编辑部门成员
func (l *DeptMemberLogic) EditDeptMember(id string, req tenantreq.CommonDeptMemberRequest) (any, error) {
	var member models.DeptMember
	memberTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,phone,dept_id,user_id").Take(&member, "tenant_id = ? AND id = ?", l.TenantId, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if memberTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "部门成员不存在")
	}

	var dept models.Dept

	if req.DeptId > 0 && req.DeptId != member.DeptId {
		deptTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&dept, "tenant_id = ? AND id = ? AND status = 1", l.TenantId, req.DeptId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if deptTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "所选部门不存在或未启用")
		}
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		sourcePhone := member.Phone
		memberDoc := map[string]any{
			"name":    req.Name,
			"id_card": req.IdCard,
			"number":  req.Number,
			"phone":   req.LoginPhone,
		}
		if req.DeptId > 0 && req.DeptId != member.DeptId {
			memberDoc["dept_id"] = req.DeptId
		}

		err = tx.Model(&member).Updates(memberDoc).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		doc := map[string]any{}
		if req.LoginPhone != sourcePhone {
			doc["identifier"] = req.LoginPhone
		}

		if req.InitPassword != "" {
			pass, _ := fit.PasswordHash(req.InitPassword)
			if pass != "" {
				doc["credential"] = pass
			}
		}

		if len(doc) > 0 {
			err = tx.Model(&models.UserAuth{}).Where("user_id = ? AND identity_type = ?", member.UserId, biztype.UserIdentityTypeTenant).Updates(doc).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		err = tx.Model(&models.User{}).Where("id = ?", member.UserId).Update("nick_name", req.Name).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelDeptMember 删除部门成员
func (l *DeptMemberLogic) DelDeptMember(id string) (any, error) {
	var member models.DeptMember
	memberTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id,phone").Take(&member, "tenant_id = ? AND id = ?", l.TenantId, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if memberTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "部门成员不存在")
	}

	var user models.User
	if _, err = fit.HandleGormQueryErrorFromTx(l.DB.Select("id,roles").Take(&user, "id = ?", member.UserId)); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	roles := user.GetRoles()

	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer authConn.Close()

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Unscoped().Delete(&member).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Model(&models.User{}).Where("id = ?", member.UserId).Updates(map[string]any{
			"status": 4,
			"roles":  "",
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Unscoped().Where("user_id = ? AND identity_type = ? AND identifier = ?", member.UserId, biztype.UserIdentityTypeTenant, member.Phone).Delete(&models.UserAuth{}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if len(roles) > 0 {
			marshal, _ := json.Marshal(&roles)
			_, err = authenticationpb.NewPolicyGroupClient(authConn).RemoveGroupingPoliciesForUser(l.Ctx, &authenticationpb.RemoveGroupingPoliciesForUserRequest{
				Id:    uint64(member.UserId),
				Roles: marshal,
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeptMemberList 部门成员列表
func (l *DeptMemberLogic) DeptMemberList(req tenantreq.QueryDeptMemberListRequest) (any, error) {
	var rows []map[string]any

	if req.DeptId > 0 {
		var whereSQL string
		var args []any

		if l.TenantId != "" {
			whereSQL += "AND dept.tenant_id = ? "
			args = append(args, l.TenantId)
		}

		if req.Name != "" {
			whereSQL += "AND dept_member.name LIKE ? "
			args = append(args, "%"+req.Name+"%")
		}

		if req.Phone != "" {
			whereSQL += "AND dept_member.phone LIKE ? "
			args = append(args, "%"+req.Phone+"%")
		}

		var total int64

		sql := fmt.Sprintf(`
			WITH RECURSIVE dept_tree AS (
				SELECT id FROM %s WHERE id = ?
				UNION ALL
				SELECT d.id FROM %s d
				INNER JOIN dept_tree dt ON d.parent_id = dt.id
			)
			SELECT dept_member.*, dept.dept_name, dept.id as dept_id,
			       user.nick_name, user.avatar,user.last_login, user.roles, user.status, user.platform_id
			FROM %s AS dept_member
			LEFT JOIN %s AS dept ON dept_member.dept_id = dept.id
			LEFT JOIN %s AS user ON dept_member.user_id = user.id
			WHERE dept_member.dept_id IN (SELECT id FROM dept_tree)
			%s
			ORDER BY dept_member.created_at DESC
		`, dbtable.MySQL(models.Dept{}.TableName()), dbtable.MySQL(models.Dept{}.TableName()), dbtable.MySQL(models.DeptMember{}.TableName()), dbtable.MySQL(models.Dept{}.TableName()), dbtable.MySQL(new(models.User).TableName()), whereSQL)

		countSQL := fmt.Sprintf(`
			WITH RECURSIVE dept_tree AS (
				SELECT id FROM %s WHERE id = ?
				UNION ALL
				SELECT d.id FROM %s d
				INNER JOIN dept_tree dt ON d.parent_id = dt.id
			)
			SELECT COUNT(*)
			FROM %s AS dept_member
			LEFT JOIN %s AS dept ON dept_member.dept_id = dept.id
			WHERE dept_member.dept_id IN (SELECT id FROM dept_tree)
			%s
		`, dbtable.MySQL(models.Dept{}.TableName()), dbtable.MySQL(models.Dept{}.TableName()), dbtable.MySQL(models.DeptMember{}.TableName()), dbtable.MySQL(models.Dept{}.TableName()), whereSQL)

		countArgs := append([]any{req.DeptId}, args...)
		err := l.DB.Raw(countSQL, countArgs...).Scan(&total).Error
		if err != nil {
			flog.Error("查询部门成员总数失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		queryArgs := append([]any{req.DeptId}, args...)
		err = l.DB.Raw(sql+" LIMIT ? OFFSET ?", append(queryArgs, req.PageSize, req.Offset())...).Scan(&rows).Error
		if err != nil {
			flog.Error("查询部门成员列表失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
			Result: fit.H{
				"rows":  rows,
				"total": total,
			},
		}, nil
	}

	tx := l.DB.
		Select("dept_member.*,dept.dept_name,dept.id as dept_id,user.nick_name,user.avatar,user.last_login,user.roles,user.status,user.platform_id").
		Table(fmt.Sprintf("%s AS dept_member", dbtable.MySQL(models.DeptMember{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dept ON dept_member.dept_id = dept.id", dbtable.MySQL(models.Dept{}.TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS user ON dept_member.user_id = user.id", dbtable.MySQL(new(models.User).TableName())))

	if l.TenantId != "" {
		tx = tx.Where("dept.tenant_id = ?", l.TenantId)
	}

	if req.Name != "" {
		tx = tx.Where("dept_member.name LIKE ?", "%"+req.Name+"%")
	}

	if req.Phone != "" {
		tx = tx.Where("dept_member.phone LIKE ?", "%"+req.Phone+"%")
	}

	tx = tx.Order("dept_member.created_at DESC")

	var total int64
	err := fit.HandleGormQueryError(tx.Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Limit(-1).Offset(-1).Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// GrantUserRole 授权用户角色
func (l *DeptMemberLogic) GrantUserRole(request tenantreq.GrantUserRoleRequest) (any, error) {
	invalidRoles := []string{bizrole.TenantAdmin, bizrole.SuperAdmin, bizrole.User}
	for _, role := range invalidRoles {
		if role == request.RoleName {
			return fres.ClientErrResp(fres.StatusClientErr, "不能设置授权为系统固有角色")
		}
	}

	var user models.User
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,roles,platform_id").Take(&user, "id = ? AND tenant_id = ?", request.UserId, l.TenantId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if !user.IsAdminUser() {
		return fres.ClientErrResp(fres.StatusClientErr, "当前用户不能进行授权角色操作，用户所属不同域")
	}

	if user.HasRole(request.RoleName) {
		return fres.ClientErrResp(fres.StatusClientErr, "用户已拥有该角色")
	}

	systemConn, err := frpc.NewClient("system")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer systemConn.Close()

	resp, err := systempb.NewRoleManageClient(systemConn).CheckRoleExist(l.Ctx, &systempb.CheckRoleExistRequest{
		Role: request.RoleName,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if !resp.Exist {
		return fres.ClientErrResp(fres.StatusClientErr, "角色不存在")
	}

	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer authConn.Close()

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		roles := user.GetRoles()
		roles = append(roles, request.RoleName)

		err = tx.Model(&user).Update("roles", strings.Join(roles, ",")).Error
		if err != nil {
			flog.Error("更新用户角色失败", zap.Error(err))
			return err
		}

		authRoles := []string{request.RoleName}
		marshal, _ := json.Marshal(&authRoles)
		_, err = authenticationpb.NewPolicyGroupClient(authConn).AddGroupingPolicies(l.Ctx, &authenticationpb.AddGroupingPoliciesRequest{
			Id:    uint64(user.ID),
			Roles: marshal,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "授权成功",
	}, nil
}

// RevokeUserRole 取消授权用户角色
func (l *DeptMemberLogic) RevokeUserRole(request tenantreq.RevokeUserRoleRequest) (any, error) {
	var user models.User
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,roles,platform_id").Take(&user, "id = ? AND tenant_id = ?", request.UserId, l.TenantId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if !user.IsAdminUser() {
		return fres.ClientErrResp(fres.StatusClientErr, "操作失败，权限不足，用户所属不同域")
	}

	if !user.HasRole(request.RoleName) {
		return fres.ClientErrResp(fres.StatusClientErr, "用户未拥有该角色")
	}

	systemConn, err := frpc.NewClient("system")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer systemConn.Close()

	resp, err := systempb.NewRoleManageClient(systemConn).CheckRoleExist(l.Ctx, &systempb.CheckRoleExistRequest{
		Role: request.RoleName,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if !resp.Exist {
		return fres.ClientErrResp(fres.StatusClientErr, "角色不存在")
	}

	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer authConn.Close()

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		roles := user.GetRoles()
		for i, role := range roles {
			if role == request.RoleName {
				roles = append(roles[:i], roles[i+1:]...)
				break
			}
		}

		if err = tx.Model(&user).Update("roles", strings.Join(roles, ",")).Error; err != nil {
			flog.Error("更新用户角色失败", zap.Error(err))
			return err
		}

		authRoles := []string{request.RoleName}
		marshal, _ := json.Marshal(&authRoles)
		_, err = authenticationpb.NewPolicyGroupClient(authConn).RemoveGroupingPoliciesForUser(l.Ctx, &authenticationpb.RemoveGroupingPoliciesForUserRequest{
			Id:    uint64(user.ID),
			Roles: marshal,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "取消授权成功",
	}, nil
}

// BanAccount 封禁账号
func (l *DeptMemberLogic) BanAccount(req tenantreq.BanAccountRequest) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,status").Take(&user, "id = ? AND tenant_id = ?", req.UserId, l.TenantId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if user.Status != 0 {
		switch user.Status {
		case 1:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已被封禁")
		case 2:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已注销，无法封禁")
		case 3:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已被锁定")
		case 4:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户未绑定部门成员，无法封禁")
		}
		return fres.ClientErrResp(fres.StatusClientErr, "当前用户状态无法执行封禁操作")
	}

	disableCount, err := sqlutil.Count(l.DB.Model(&models.AccountDisable{}).Where("user_id = ? AND status = 1", user.ID), 1)
	if err != nil {
		flog.Error("查询封禁记录失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if disableCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "该用户已有进行中的封禁记录")
	}

	disable := models.AccountDisable{
		UserID: user.ID,
		Grade:  req.Grade,
		Status: 1,
	}

	switch req.Grade {
	case "TEMP":
		if req.ReleaseTime == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "临时封禁必须指定解封时间")
		}
		releaseTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.ReleaseTime, time.Local)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, "解封时间格式错误，正确格式：2006-01-02 15:04:05")
		}
		if !releaseTime.After(time.Now()) {
			return fres.ClientErrResp(fres.StatusClientErr, "解封时间必须晚于当前时间")
		}
		disable.ReleaseTime = releaseTime
		disable.Describe = req.Describe
	case "FOREVER":
		if req.Describe == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "永久封禁必须填写封禁原因")
		}
		disable.Describe = req.Describe
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Model(&user).Update("status", 1).Error; err != nil {
			flog.Error("更新用户状态失败", zap.Error(err))
			return err
		}

		if err = tx.Create(&disable).Error; err != nil {
			flog.Error("创建封禁记录失败", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("封禁事务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	loginlogic.ClearAllDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "封禁成功",
	}, nil
}

// UnbanAccount 解封账号
func (l *DeptMemberLogic) UnbanAccount(req tenantreq.UnbanAccountRequest) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,status").Take(&user, "id = ? AND tenant_id = ?", req.UserId, l.TenantId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if user.Status != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "该用户未被封禁，无需解封")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Model(&user).Update("status", 0).Error; err != nil {
			flog.Error("恢复用户状态失败", zap.Error(err))
			return err
		}

		if err = tx.Model(&models.AccountDisable{}).Where("user_id = ? AND status = 1", user.ID).Update("status", 2).Error; err != nil {
			flog.Error("更新封禁记录失败", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("解封事务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "解封成功",
	}, nil
}
