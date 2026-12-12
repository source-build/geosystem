package analytics

import (
	"context"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/siteanalytics"
)

type bucket struct {
	minute int64
	count  int
}

type Collector struct {
	PG      *gorm.DB
	queue   chan siteanalytics.Request
	stop    chan struct{}
	done    chan struct{}
	mu      sync.Mutex
	closed  bool
	buckets map[string]bucket
	trusted []*net.IPNet
	dropped atomic.Uint64
}

func New(db *gorm.DB, trusted []string) *Collector {
	c := &Collector{PG: db, queue: make(chan siteanalytics.Request, 2048), stop: make(chan struct{}), done: make(chan struct{}), buckets: make(map[string]bucket)}
	for _, raw := range trusted {
		_, network, err := net.ParseCIDR(raw)
		if err == nil {
			c.trusted = append(c.trusted, network)
		} else {
			flog.Warn("sitehost analytics invalid trusted proxy CIDR")
		}
	}
	go c.run()
	return c
}

func (c *Collector) ClientIP(remote, realIP string) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return "unknown"
	}
	ip := net.ParseIP(host)
	for _, network := range c.trusted {
		if network.Contains(ip) {
			if forwarded := net.ParseIP(strings.TrimSpace(realIP)); forwarded != nil {
				return forwarded.String()
			}
			break
		}
	}
	return host
}

func (c *Collector) Allow(project, client string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	minute := time.Now().Unix() / 60
	if len(c.buckets) >= 10000 {
		for key, item := range c.buckets {
			if item.minute != minute {
				delete(c.buckets, key)
			}
		}
	}
	keys := []string{"project:" + project, "client:" + project + ":" + client}
	limits := []int{3000, 120}
	missing := 0
	for i, key := range keys {
		item, exists := c.buckets[key]
		if !exists {
			missing++
		}
		if item.minute == minute && item.count >= limits[i] {
			return false
		}
	}
	if len(c.buckets)+missing > 10000 {
		return false
	}
	for _, key := range keys {
		item := c.buckets[key]
		if item.minute != minute {
			item = bucket{minute: minute}
		}
		item.count++
		c.buckets[key] = item
	}
	return true
}

func (c *Collector) Record(row siteanalytics.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	select {
	case c.queue <- row:
	default:
		c.dropped.Add(1)
	}
}

func (c *Collector) Close() {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.stop)
	}
	c.mu.Unlock()
	<-c.done
}

func (c *Collector) run() {
	defer close(c.done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	batch := make([]siteanalytics.Request, 0, 100)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := siteanalytics.RecordRequests(ctx, c.PG, batch); err != nil {
			c.dropped.Add(uint64(len(batch)))
		}
		cancel()
		batch = batch[:0]
	}
	lastReport := time.Now()
	for {
		select {
		case row := <-c.queue:
			batch = append(batch, row)
			if len(batch) == cap(batch) {
				flush()
			}
		case <-ticker.C:
			flush()
			if time.Since(lastReport) >= time.Minute {
				if count := c.dropped.Swap(0); count > 0 {
					flog.Warn("sitehost analytics request samples dropped", zap.Uint64("count", count))
				}
				lastReport = time.Now()
			}
		case <-c.stop:
			deadline := time.Now().Add(4 * time.Second)
			for len(c.queue) > 0 && time.Now().Before(deadline) {
				batch = append(batch, <-c.queue)
				if len(batch) >= 100 {
					flush()
				}
			}
			flush()
			count := c.dropped.Swap(0) + uint64(len(c.queue))
			if count > 0 {
				flog.Warn("sitehost analytics shutdown samples dropped", zap.Uint64("count", count))
			}
			return
		}
	}
}
