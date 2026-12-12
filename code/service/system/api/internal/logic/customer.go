package logic

import (
	"context"
	"regexp"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/system/api/internal/publisher"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

var customerIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

type CustomerLogic struct {
	PG  *gorm.DB
	Ctx context.Context
}

// CreateCustomer 创建客户
func (l *CustomerLogic) CreateCustomer(req types.CreateCustomerRequest) (any, error) {
	req.CustomerID = strings.TrimSpace(req.CustomerID)
	req.Name = strings.TrimSpace(req.Name)
	req.CityName = strings.TrimSpace(req.CityName)
	req.BaseURL = strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	req.APIEndpoint = strings.TrimSpace(req.APIEndpoint)
	if !customerIDPattern.MatchString(req.CustomerID) || req.Name == "" || req.CityName == "" || req.CityCode <= 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "客户编号、名称或城市无效")
	}
	if err := publisher.ValidateBaseURL(req.BaseURL); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if err := publisher.ValidateAPIEndpoint(req.APIEndpoint); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	var count int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.Customer{}).Where("customer_id = ?", req.CustomerID).Count(&count).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询客户失败", err)
	}
	if count != 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "客户编号已存在")
	}
	keyID, publicKey, privateKey, err := publisher.GenerateKeys()
	if err != nil {
		flog.Error("生成客户密钥失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "生成客户密钥失败")
	}
	customer := models.Customer{
		CustomerID: req.CustomerID, Name: req.Name, CityName: req.CityName, CityCode: req.CityCode,
		BaseURL: req.BaseURL, APIEndpoint: req.APIEndpoint, Enabled: true, KeyID: keyID, PublicKey: publicKey, EncryptedPrivateKey: privateKey,
	}
	if err := l.PG.Create(&customer).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "创建客户失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{
		"customer_id": customer.CustomerID, "key_id": customer.KeyID, "public_key": customer.PublicKey,
	}}, nil
}

// CustomerList 查询客户列表
func (l *CustomerLogic) CustomerList(req types.CustomerListRequest) (any, error) {
	query := l.PG.Model(&models.Customer{})
	if req.Keyword != "" {
		query = query.Where("customer_id ILIKE ? OR name ILIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(query.Select("id, customer_id, name, city_name, city_code, base_url, api_endpoint, enabled, key_id, public_key, created_at, updated_at").Order("id DESC").Limit(req.PageSize).Offset(req.Offset()).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询客户失败", err)
	}
	var total int64
	if !req.NoTotal {
		query = l.PG.Model(&models.Customer{})
		if req.Keyword != "" {
			query = query.Where("customer_id ILIKE ? OR name ILIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
		}
		if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询客户失败", err)
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// GetCustomer 查询客户
func (l *CustomerLogic) GetCustomer(customerID string) (any, error) {
	var customer models.Customer
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, customer_id, name, city_name, city_code, base_url, api_endpoint, enabled, key_id, public_key, created_at, updated_at").Where("customer_id = ?", customerID).First(&customer))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询客户失败", err)
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "客户不存在")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: customer}, nil
}

// EditCustomer 编辑客户
func (l *CustomerLogic) EditCustomer(customerID string, req types.EditCustomerRequest) (any, error) {
	req.BaseURL = strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	req.APIEndpoint = strings.TrimSpace(req.APIEndpoint)
	req.Name = strings.TrimSpace(req.Name)
	req.CityName = strings.TrimSpace(req.CityName)
	if req.Name == "" || req.CityName == "" || req.CityCode <= 0 || req.Enabled == nil {
		return fres.ClientErrResp(fres.StatusClientErr, "客户参数无效")
	}
	if err := publisher.ValidateBaseURL(req.BaseURL); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if err := publisher.ValidateAPIEndpoint(req.APIEndpoint); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	tx := l.PG.Model(&models.Customer{}).Where("customer_id = ?", customerID).Updates(map[string]interface{}{
		"name": req.Name, "city_name": req.CityName, "city_code": req.CityCode,
		"base_url": req.BaseURL, "api_endpoint": req.APIEndpoint, "enabled": *req.Enabled,
	})
	if tx.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "修改客户失败", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "客户不存在")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "修改成功"}, nil
}

// RotateCustomerKey 轮换客户签名密钥
func (l *CustomerLogic) RotateCustomerKey(customerID string) (any, error) {
	keyID, publicKey, privateKey, err := publisher.GenerateKeys()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "生成客户密钥失败", err)
	}
	var pending int64
	var missing bool
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		var customer models.Customer
		query, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("customer_id = ?", customerID).First(&customer))
		if queryErr != nil {
			return queryErr
		}
		if query.RowsAffected == 0 {
			missing = true
			return nil
		}
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.CustomerNotificationDelivery{}).Where("customer_id = ? AND status IN ?", customerID, []string{"pending", "sending", "failed"}).Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return nil
		}
		return tx.Model(&models.Customer{}).Where("id = ?", customer.ID).Updates(map[string]interface{}{
			"key_id": keyID, "public_key": publicKey, "encrypted_private_key": privateKey,
		}).Error
	})
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "轮换客户密钥失败", err)
	}
	if missing {
		return fres.ClientErrResp(fres.StatusClientErr, "客户不存在")
	}
	if pending > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "请先处理未完成的投递记录再轮换密钥")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "轮换成功", Result: fit.H{"key_id": keyID, "public_key": publicKey}}, nil
}
