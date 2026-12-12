package job

import (
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
)

var cronManager *CronManager

type CronManager struct {
	cron   *cron.Cron
	jobMap sync.Map
	mu     sync.Mutex
}

func InitCronManager() *CronManager {
	if cronManager != nil {
		return cronManager
	}

	cronManager = &CronManager{
		cron: cron.New(),
	}

	return cronManager
}

func Cron() *CronManager {
	if cronManager == nil {
		panic("cron manager not initialized")
	}

	return cronManager
}

func (c *CronManager) AddFunc(jobID string, spec string, cmd func()) error {
	entryID, err := c.cron.AddFunc(spec, cmd)
	if err != nil {
		return err
	}

	if _, ok := c.jobMap.Load(jobID); ok {
		c.Remove(jobID)
	}

	c.jobMap.Store(jobID, entryID)

	return nil
}

func (c *CronManager) Remove(jobID string) (ok bool) {
	entryID, ok := c.jobMap.Load(jobID)
	if !ok {
		return false
	}

	c.cron.Remove(entryID.(cron.EntryID))

	c.jobMap.Delete(jobID)

	return true
}

func (c *CronManager) Clear() *CronManager {
	c.cron.Stop()
	c.jobMap.Clear()

	fmt.Println("[CronManager] cron manager stopped")

	return c
}

func (c *CronManager) Start() *CronManager {
	c.cron.Start()

	return c
}
