package job

import "sourcebuild.cn/code/microservices/internal/cache/rediskeys"

var jobKey = rediskeys.NewJob()

func StartAll() {
}
