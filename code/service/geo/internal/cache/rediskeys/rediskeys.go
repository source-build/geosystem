package rediskeys

import (
	"fmt"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

func buildKey(parts ...string) string {
	all := make([]string, 0, len(parts)+2)
	all = append(all, rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")))
	all = append(all, parts...)
	return fit.StringSpliceTag(":", all...)
}

func AIDiagnosisPromptsKey(taskID interface{}) string {
	return buildKey("AI_DIAGNOSIS_PROMPTS", fmt.Sprint(taskID))
}

func AIDistillationResultKey(taskID interface{}) string {
	return buildKey("AI_DISTILLATION_RESULT", fmt.Sprint(taskID))
}

func TopicDailyCountKey(userId uint) string {
	return buildKey("TOPIC_DAILY_COUNT", fmt.Sprint(userId), time.Now().Format("20060102"))
}
