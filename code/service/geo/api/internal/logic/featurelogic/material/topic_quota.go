package material

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	geoRediskeys "sourcebuild.cn/code/microservices/geo/internal/cache/rediskeys"
)

const (
	topicMaxPerKeyword = 5000
	topicMaxPerUserDay = 30000
)

const topicDailyQuotaLua = `
local current = tonumber(redis.call('GET', KEYS[1]) or '0')
if current + tonumber(ARGV[1]) > tonumber(ARGV[2]) then
	return -1
end
local n = redis.call('INCRBY', KEYS[1], ARGV[1])
if current == 0 then
	redis.call('EXPIRE', KEYS[1], ARGV[3])
end
return n
`

func tryIncrTopicDailyCount(rdb redis.UniversalClient, ctx context.Context, userId uint, add int) (bool, error) {
	n, err := rdb.Eval(ctx, topicDailyQuotaLua,
		[]string{geoRediskeys.TopicDailyCountKey(userId)},
		add, topicMaxPerUserDay, secondsUntilEndOfDay()).Int64()
	if err != nil {
		return false, err
	}
	return n >= 0, nil
}

func rollbackTopicDailyCount(rdb redis.UniversalClient, ctx context.Context, userId uint, add int) {
	rdb.DecrBy(ctx, geoRediskeys.TopicDailyCountKey(userId), int64(add))
}

func secondsUntilEndOfDay() int {
	now := time.Now()
	end := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	return int(end.Sub(now).Seconds()) + 1
}
