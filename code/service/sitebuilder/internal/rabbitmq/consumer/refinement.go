package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/refinement"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type RefinementConsumer struct {
	cancel          context.CancelFunc
	done            chan struct{}
	maintenanceDone chan struct{}
}

func newRefinementConsumer() (*RefinementConsumer, error) {
	return &RefinementConsumer{done: make(chan struct{}), maintenanceDone: make(chan struct{})}, nil
}

func (c *RefinementConsumer) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	go c.consume(ctx)
	go c.reconcile(ctx)
}

func (c *RefinementConsumer) Close() {
	c.cancel()
	<-c.done
	<-c.maintenanceDone
}

func (c *RefinementConsumer) reconcile(ctx context.Context) {
	defer close(c.maintenanceDone)
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		if err := refinement.ReconcileAbandonedConfirmations(ctx, fit.PG); err != nil && ctx.Err() == nil {
			flog.Error("[refinement] reconcile abandoned confirmation failed", zap.Error(err))
		}
		if err := reconcileAbandonedTurns(ctx); err != nil && ctx.Err() == nil {
			flog.Error("[refinement] reconcile abandoned turns failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *RefinementConsumer) consume(ctx context.Context) {
	defer close(c.done)
	for {
		mq, err := rabbitmq.NewRabbitMQ()
		if err == nil {
			err = consumeRefinementConnection(ctx, mq)
			mq.Close()
		}
		if ctx.Err() != nil {
			return
		}
		flog.Error("[refinement] consumer disconnected, retrying", zap.Error(err))
		timer := time.NewTimer(3 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func consumeRefinementConnection(ctx context.Context, mq *rabbitmq.Option) error {
	ch := mq.Channel()
	if err := ch.ExchangeDeclare(define.SiteBuilderBusinessExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	queue, err := ch.QueueDeclare(define.RefinementTurnQueue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(queue.Name, define.RefinementTurnRoutingKey, define.SiteBuilderBusinessExchange, false, nil); err != nil {
		return err
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	messages, err := ch.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-messages:
			if !ok {
				return fmt.Errorf("优化轮次消息通道已关闭")
			}
			func() {
				defer func() {
					if value := recover(); value != nil {
						flog.Error("[refinement] panic", zap.Any("error", value))
						_ = delivery.Nack(false, true)
					}
				}()
				var message types.RefinementTurnMessage
				if err := json.Unmarshal(delivery.Body, &message); err != nil {
					flog.Error("[refinement] invalid message", zap.Error(err))
					_ = delivery.Ack(false)
					return
				}
				if err := runRefinementTurn(message); err != nil {
					flog.Error("[refinement] turn failed", zap.Uint("turn_id", message.TurnID), zap.Error(err))
				}
				_ = delivery.Ack(false)
			}()
		}
	}
}

func runRefinementTurn(message types.RefinementTurnMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 31*time.Minute)
	defer cancel()
	var session models.SiteRefinementSession
	var turn models.SiteRefinementTurn
	err := fit.PG.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", message.SessionID, message.TenantID, message.UserID).Take(&session).Error); err != nil {
			return err
		}
		if session.ID == 0 {
			return fmt.Errorf("优化会话不存在")
		}
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND session_id = ?", message.TurnID, session.ID).Take(&turn).Error); err != nil {
			return err
		}
		if turn.ID == 0 {
			return fmt.Errorf("优化轮次不存在")
		}
		if turn.Status == "running" {
			return nil
		}
		if turn.Status != "queued" {
			return nil
		}
		if session.Status != "running" {
			return fmt.Errorf("优化会话不能继续执行")
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementTurn{}).Where("id = ?", turn.ID).Update("status", "running").Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", session.ID).Update("status", "running").Error)
	})
	if err != nil {
		return err
	}
	if turn.ID == 0 || turn.Status != "queued" {
		return nil
	}
	runner := &refinement.Runner{DB: fit.PG, Session: session, Turn: turn}
	response, runErr := runner.Run(ctx)
	var pending int64
	if err := fit.HandleGormQueryError(fit.PG.WithContext(context.Background()).Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", session.ID, "settled").Count(&pending).Error); err != nil {
		return err
	}
	status := "active"
	turnStatus := "completed"
	errText := ""
	if runErr != nil {
		turnStatus = "failed"
		errText = runErr.Error()
	}
	if runes := []rune(errText); len(runes) > 800 {
		errText = string(runes[:800]) + "…"
	}
	if turnStatus == "failed" {
		response = "本轮优化未完成：" + errText
	}
	if trace := strings.Join(runner.Activity, "\n"); trace != "" {
		if runes := []rune(trace); len(runes) > 4000 {
			trace = string(runes[len(runes)-4000:])
		}
		if response != "" {
			response += "\n\n——操作记录——\n"
		}
		response += trace
	}
	if pending > 0 {
		status = "billing_pending"
	}
	return fit.PG.WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementTurn{}).Where("id = ? AND status = ?", turn.ID, "running").Updates(map[string]any{"status": turnStatus, "response": response, "error_message": errText}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", session.ID, "running").Updates(map[string]any{"status": status, "error_message": errText}).Error)
	})
}
