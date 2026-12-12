package logic

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/system/api/internal/publisher"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

var errReleasePublished = errors.New("通知已发布，不能重复发布或修改")
var errInvalidTargets = errors.New("目标客户不存在、已停用或API接口地址无效")
var errReleaseMissing = errors.New("通知不存在")
var errVersionCodeNotIncreasing = errors.New("版本号必须大于现有最大版本号")
var errVersionExists = errors.New("展示版本已存在")

type CustomerNotificationLogic struct {
	PG        *gorm.DB
	Ctx       context.Context
	Publisher *publisher.Client
}

// CreateCustomerNotification 创建通知草稿
func (l *CustomerNotificationLogic) CreateCustomerNotification(req types.CreateCustomerNotificationRequest, operatorID uint) (any, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || strings.TrimSpace(req.Content) == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "通知标题和内容不能为空")
	}
	if req.NotificationType != "version" && req.NotificationType != "announcement" && req.NotificationType != "todo" {
		return fres.ClientErrResp(fres.StatusClientErr, "通知类型无效")
	}
	if req.NotificationType == "version" {
		if req.VersionCode == nil || *req.VersionCode <= 0 || *req.VersionCode > 9007199254740991 || req.Version == nil || strings.TrimSpace(*req.Version) == "" || len(strings.TrimSpace(*req.Version)) > 128 {
			return fres.ClientErrResp(fres.StatusClientErr, "版本号或展示版本无效")
		}
		version := strings.TrimSpace(*req.Version)
		req.Version = &version
	} else if req.VersionCode != nil || req.Version != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "非版本通知不能填写版本信息")
	}
	req.BannerColor = strings.TrimSpace(req.BannerColor)
	if err := publisher.ValidateBannerColor(req.BannerEnabled, req.BannerColor); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if err := publisher.ValidateBannerExpiry(req.BannerEnabled, req.BannerExpireAt); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	var notification models.CustomerNotification
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if req.NotificationType == "version" {
			if err := tx.Exec("LOCK TABLE " + dbtable.Postgres(notification.TableName()) + " IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
				return err
			}
			var latest models.CustomerNotification
			if err := fit.HandleGormQueryError(tx.Model(&models.CustomerNotification{}).Select("version_code").Where("notification_type = ?", "version").Order("version_code DESC").Limit(1).Find(&latest).Error); err != nil {
				return err
			}
			if latest.VersionCode != nil && *req.VersionCode <= *latest.VersionCode {
				return errVersionCodeNotIncreasing
			}
			var count int64
			if err := fit.HandleGormQueryError(tx.Model(&models.CustomerNotification{}).Where("notification_type = ? AND version = ?", "version", *req.Version).Count(&count).Error); err != nil {
				return err
			}
			if count > 0 {
				return errVersionExists
			}
		}
		notification = models.CustomerNotification{
			NotificationType: req.NotificationType, VersionCode: req.VersionCode, Version: req.Version,
			Title: req.Title, Content: req.Content, BannerEnabled: req.BannerEnabled, BannerColor: req.BannerColor,
			BannerExpireAt: req.BannerExpireAt, Status: "draft", CreatedBy: operatorID,
		}
		return tx.Create(&notification).Error
	})
	if err != nil {
		if errors.Is(err, errVersionCodeNotIncreasing) || errors.Is(err, errVersionExists) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建通知失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": notification.ID}}, nil
}

// EditCustomerNotification 编辑通知草稿
func (l *CustomerNotificationLogic) EditCustomerNotification(id uint, req types.EditCustomerNotificationRequest) (any, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || strings.TrimSpace(req.Content) == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "通知标题或内容不能为空")
	}
	req.BannerColor = strings.TrimSpace(req.BannerColor)
	if err := publisher.ValidateBannerColor(req.BannerEnabled, req.BannerColor); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if err := publisher.ValidateBannerExpiry(req.BannerEnabled, req.BannerExpireAt); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	tx := l.PG.Model(&models.CustomerNotification{}).Where("id = ? AND status = ?", id, "draft").Updates(map[string]interface{}{
		"title": req.Title, "content": req.Content,
		"banner_enabled": req.BannerEnabled, "banner_color": req.BannerColor, "banner_expire_at": req.BannerExpireAt,
	})
	if tx.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "修改通知失败", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "草稿不存在或已发布")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "修改成功"}, nil
}

// CustomerNotificationList 查询通知列表
func (l *CustomerNotificationLogic) CustomerNotificationList(req types.CustomerNotificationListRequest) (any, error) {
	query := l.PG.Model(&models.CustomerNotification{})
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.NotificationType != "" {
		query = query.Where("notification_type = ?", req.NotificationType)
	}
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(query.Select("id, notification_type, version_code, version, title, banner_enabled, banner_color, status, created_by, published_at, created_at, updated_at").Order("id DESC").Limit(req.PageSize).Offset(req.Offset()).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
	}
	var total int64
	if !req.NoTotal {
		query = l.PG.Model(&models.CustomerNotification{})
		if req.Status != "" {
			query = query.Where("status = ?", req.Status)
		}
		if req.NotificationType != "" {
			query = query.Where("notification_type = ?", req.NotificationType)
		}
		if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// GetCustomerNotification 查询通知详情
func (l *CustomerNotificationLogic) GetCustomerNotification(id uint) (any, error) {
	var notification models.CustomerNotification
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, notification_type, version_code, version, title, content, banner_enabled, banner_color, status, created_by, published_at, created_at, updated_at").Where("id = ?", id).First(&notification))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "通知不存在")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: notification}, nil
}

// PublishCustomerNotification 发布通知并向目标客户投递
func (l *CustomerNotificationLogic) PublishCustomerNotification(id uint, req types.PublishCustomerNotificationRequest) (any, error) {
	if len(req.CustomerIDs) == 0 || len(req.CustomerIDs) > 100 {
		return fres.ClientErrResp(fres.StatusClientErr, "请选择1至100个客户")
	}
	unique := make(map[string]struct{}, len(req.CustomerIDs))
	for _, customerID := range req.CustomerIDs {
		if !customerIDPattern.MatchString(customerID) {
			return fres.ClientErrResp(fres.StatusClientErr, "客户编号无效")
		}
		if _, ok := unique[customerID]; ok {
			return fres.ClientErrResp(fres.StatusClientErr, "目标客户不能重复")
		}
		unique[customerID] = struct{}{}
	}

	var deliveries []models.CustomerNotificationDelivery
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var notification models.CustomerNotification
		query, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&notification))
		if queryErr != nil {
			return queryErr
		}
		if query.RowsAffected == 0 {
			return errReleaseMissing
		}
		if notification.Status != "draft" {
			return errReleasePublished
		}
		var customers []models.Customer
		if queryErr = fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("customer_id IN ? AND enabled = ?", req.CustomerIDs, true).Find(&customers).Error); queryErr != nil {
			return queryErr
		}
		if len(customers) != len(unique) {
			return errInvalidTargets
		}
		now := time.Now().UTC()
		deliveries = make([]models.CustomerNotificationDelivery, 0, len(customers))
		for _, customer := range customers {
			if publisher.ValidateAPIEndpoint(customer.APIEndpoint) != nil {
				return errInvalidTargets
			}
			idBytes := make([]byte, 16)
			if _, queryErr = rand.Read(idBytes); queryErr != nil {
				return queryErr
			}
			deliveries = append(deliveries, models.CustomerNotificationDelivery{
				NotificationID: notification.ID, CustomerID: customer.CustomerID, DeliveryID: hex.EncodeToString(idBytes),
				TargetURL: strings.TrimRight(customer.APIEndpoint, "/") + publisher.ReceivePath, KeyID: customer.KeyID, EncryptedPrivateKey: customer.EncryptedPrivateKey,
				NotificationType: notification.NotificationType, VersionCode: notification.VersionCode, Version: notification.Version,
				Title: notification.Title, Content: notification.Content,
				BannerEnabled: notification.BannerEnabled, BannerColor: notification.BannerColor,
				BannerExpireAt: notification.BannerExpireAt, PublishedAt: now, Status: "pending",
			})
		}
		if queryErr = tx.Create(&deliveries).Error; queryErr != nil {
			return queryErr
		}
		return tx.Model(&models.CustomerNotification{}).Where("id = ? AND status = ?", id, "draft").Updates(map[string]interface{}{
			"status": "published", "published_at": now,
		}).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, errReleaseMissing), errors.Is(err, errReleasePublished), errors.Is(err, errInvalidTargets):
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		default:
			return fres.InternalErrResp(fres.StatusInternalErr, "发布通知失败", err)
		}
	}

	var sent, failed int
	for _, delivery := range deliveries {
		if l.Ctx.Err() != nil {
			break
		}
		if _, sendErr := l.sendCustomerNotificationDelivery(delivery.ID); sendErr != nil {
			failed++
		} else {
			sent++
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "通知已发布", Result: fit.H{
		"notification_id": id, "targets": len(deliveries), "success": sent, "failed": failed, "pending": len(deliveries) - sent - failed,
	}}, nil
}

// CustomerNotificationDeliveryList 查询通知投递记录
func (l *CustomerNotificationLogic) CustomerNotificationDeliveryList(notificationID uint, req types.CustomerNotificationDeliveryListRequest) (any, error) {
	deliveryTable := dbtable.Postgres((models.CustomerNotificationDelivery{}).TableName())
	readTable := dbtable.Postgres((models.CustomerNotificationRead{}).TableName())
	customerTable := dbtable.Postgres((models.Customer{}).TableName())
	readJoin := "LEFT JOIN " + readTable + " AS notification_read ON notification_read.delivery_record_id = " + deliveryTable + ".id"
	query := l.PG.Model(&models.CustomerNotificationDelivery{}).Joins(readJoin).Joins("LEFT JOIN "+customerTable+" AS target_customer ON target_customer.customer_id = "+deliveryTable+".customer_id").Where(deliveryTable+".notification_id = ?", notificationID)
	if req.Status != "" {
		query = query.Where(deliveryTable+".status = ?", req.Status)
	}
	if req.ReadStatus == "read" {
		query = query.Where("notification_read.read_at IS NOT NULL")
	} else if req.ReadStatus == "unread" {
		query = query.Where("notification_read.read_at IS NULL")
	}
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(query.Select(deliveryTable + ".id, " + deliveryTable + ".notification_id, " + deliveryTable + ".customer_id, target_customer.name AS customer_name, target_customer.city_name AS customer_city_name, " + deliveryTable + ".delivery_id, " + deliveryTable + ".target_url, " + deliveryTable + ".key_id, " + deliveryTable + ".notification_type, " + deliveryTable + ".version_code, " + deliveryTable + ".version, " + deliveryTable + ".title, " + deliveryTable + ".published_at, " + deliveryTable + ".status, " + deliveryTable + ".attempts, " + deliveryTable + ".http_status, " + deliveryTable + ".last_error, " + deliveryTable + ".last_attempt_at, " + deliveryTable + ".acknowledged_at, notification_read.read_at AS read_at").Order(deliveryTable + ".id DESC").Limit(req.PageSize).Offset(req.Offset()).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询投递记录失败", err)
	}
	var total int64
	if !req.NoTotal {
		countQuery := l.PG.Model(&models.CustomerNotificationDelivery{}).Joins(readJoin).Where(deliveryTable+".notification_id = ?", notificationID)
		if req.Status != "" {
			countQuery = countQuery.Where(deliveryTable+".status = ?", req.Status)
		}
		if req.ReadStatus == "read" {
			countQuery = countQuery.Where("notification_read.read_at IS NOT NULL")
		} else if req.ReadStatus == "unread" {
			countQuery = countQuery.Where("notification_read.read_at IS NULL")
		}
		if err := fit.HandleGormQueryError(countQuery.Count(&total).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询投递记录失败", err)
		}
	}
	var summary []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.CustomerNotificationDelivery{}).Joins(readJoin).Where(deliveryTable+".notification_id = ?", notificationID).Select("COUNT(*) AS total, COUNT(*) FILTER (WHERE " + deliveryTable + ".status = 'success') AS success, COUNT(*) FILTER (WHERE " + deliveryTable + ".status = 'failed') AS failed, COUNT(*) FILTER (WHERE " + deliveryTable + ".status IN ('pending', 'sending')) AS waiting, COUNT(notification_read.read_at) AS read, COUNT(*) FILTER (WHERE " + deliveryTable + ".status = 'success' AND notification_read.read_at IS NULL) AS delivered_unread").Find(&summary).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询投递统计失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows, "summary": summary[0]}}, nil
}

// RetryCustomerNotificationDelivery 重试通知投递
func (l *CustomerNotificationLogic) RetryCustomerNotificationDelivery(id uint) (any, error) {
	status, err := l.sendCustomerNotificationDelivery(id)
	if errors.Is(err, errDeliveryBusy) {
		return fres.ClientErrResp(fres.StatusClientErr, "投递已成功、正在发送或客户已停用")
	}
	if errors.Is(err, errDeliveryMissing) {
		return fres.ClientErrResp(fres.StatusClientErr, "投递记录不存在")
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("投递失败，HTTP状态：%d，请在记录中查看原因", status))
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "投递成功", Result: fit.H{"http_status": status}}, nil
}

var assistWritingTones = map[string]string{
	"professional": "专业稳重",
	"friendly":     "亲和自然",
	"urgent":       "紧急明确",
	"concise":      "简洁直接",
}

const assistWritingTaskTTL = 30 * time.Minute

var assistWritingTaskPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

type assistWritingTask struct {
	Status    string `json:"status"`
	Title     string `json:"title,omitempty"`
	Content   string `json:"content,omitempty"`
	Error     string `json:"error,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

func saveAssistWritingTask(taskID string, task *assistWritingTask) error {
	payload, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return fit.RDB.Set(context.Background(), rediskeys.NotificationAssistTaskKey(taskID), payload, assistWritingTaskTTL).Err()
}

// AssistCustomerNotificationWriting 创建AI帮写任务
func (l *CustomerNotificationLogic) AssistCustomerNotificationWriting(req types.AssistCustomerNotificationWritingRequest) (any, error) {
	req.Purpose = strings.TrimSpace(req.Purpose)
	taskIDBytes := make([]byte, 16)
	if _, err := rand.Read(taskIDBytes); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "创建AI帮写任务失败", err)
	}
	taskID := hex.EncodeToString(taskIDBytes)
	task := &assistWritingTask{Status: "pending", CreatedAt: time.Now().Unix()}
	if err := saveAssistWritingTask(taskID, task); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "创建AI帮写任务失败", err)
	}
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				task.Status = "failed"
				task.Error = "AI生成异常，请重试"
				_ = saveAssistWritingTask(taskID, task)
			}
		}()
		title, content, generateErr := generateAssistWriting(req)
		if generateErr != nil {
			task.Status = "failed"
			task.Error = "AI生成失败，请稍后重试"
		} else {
			task.Status = "success"
			task.Title = title
			task.Content = content
		}
		_ = saveAssistWritingTask(taskID, task)
	}()
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "任务已创建", Result: fit.H{"task_id": taskID}}, nil
}

// AssistCustomerNotificationTask 查询AI帮写任务结果
func (l *CustomerNotificationLogic) AssistCustomerNotificationTask(taskID string) (any, error) {
	if !assistWritingTaskPattern.MatchString(taskID) {
		return fres.ClientErrResp(fres.StatusClientErr, "任务编号无效")
	}
	raw, err := fit.RDB.Get(l.Ctx, rediskeys.NotificationAssistTaskKey(taskID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return fres.ClientErrResp(fres.StatusClientErr, "任务不存在或已过期")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询AI帮写任务失败", err)
	}
	var task assistWritingTask
	if err := json.Unmarshal([]byte(raw), &task); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询AI帮写任务失败", err)
	}
	if task.Status == "pending" && time.Now().Unix()-task.CreatedAt > 150 {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"status": "failed", "error": "生成超时，请重试"}}, nil
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"status": task.Status, "title": task.Title, "content": task.Content, "error": task.Error,
	}}, nil
}

func generateAssistWriting(req types.AssistCustomerNotificationWritingRequest) (string, string, error) {
	typeBrief := map[string]string{
		"version":      "这是版本更新通知，正文应包含本次更新的亮点、影响范围以及客户是否需要执行升级或兼容操作",
		"announcement": "这是产品公告，面向全部客户说明事项背景、具体内容与时间安排",
		"todo":         "这是待办提醒，必须明确客户需要完成的操作、具体步骤与截止时间",
	}[req.NotificationType]
	tone := assistWritingTones[req.Tone]
	if tone == "" {
		tone = assistWritingTones["professional"]
	}
	lengthRule := "正文为 Markdown，300至1200字"
	if req.Words != nil {
		lengthRule = fmt.Sprintf("正文为 Markdown，约%d字左右，允许上下浮动15%%", *req.Words)
	}
	systemPrompt := "你是产品通知文案专家，为 SaaS 平台的客户撰写系统通知。只输出 JSON，不要输出任何解释文字，格式：{\"title\":\"标题\",\"content\":\"正文\"}。\n" +
		"写作要求：标题不超过30字并概括核心信息；" + lengthRule + "，开头一句话概述，随后分点说明，需要客户行动时给出明确指引；语气" + tone + "；不编造具体数据、人名、链接与精确日期，涉及时间用相对描述；content 中的换行使用 \\n 转义。\n" + typeBrief + "。"
	ml, err := model.GetMasterModelWithoutThinking()
	if err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	resp, err := ml.Generate(ctx, []*schema.Message{schema.SystemMessage(systemPrompt), schema.UserMessage("本次发布目的：" + req.Purpose)})
	if err != nil {
		return "", "", err
	}
	var result struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := parseAssistWriting(resp.Content, &result); err != nil || result.Title == "" || result.Content == "" {
		if err == nil {
			err = errors.New("empty assist writing result")
		}
		return "", "", err
	}
	if len([]rune(result.Title)) > 256 {
		result.Title = string([]rune(result.Title)[:256])
	}
	return result.Title, result.Content, nil
}

func parseAssistWriting(content string, out any) error {
	s := strings.TrimSpace(content)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return fmt.Errorf("no json object found")
	}
	return json.Unmarshal([]byte(s[start:end+1]), out)
}
