package consumer

import (
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sync"
)

var once sync.Once

func Run() func() {
	var closeFn func()
	once.Do(func() {
		c, err := newSiteBuildConsumer()
		if err != nil {
			panic(err)
		}
		refinementConsumer, err := newRefinementConsumer()
		if err != nil {
			flog.Error("[mq] refinement queue unavailable; build database recovery remains active", zap.Error(err))
			c.Run()
			closeFn = c.Close
			return
		}
		c.Run()
		refinementConsumer.Run()
		closeFn = func() {
			refinementConsumer.Close()
			c.Close()
		}
	})
	return closeFn
}
