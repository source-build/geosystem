package rediskeys

import (
	"strings"

	"github.com/spf13/viper"
)

type JobOptions struct {
	namespace string
	root      string
	dir       string
}

func NewJob() *JobOptions {
	return &JobOptions{namespace: Namespace, root: strings.ToUpper(viper.GetString("service.name")), dir: "JOB"}
}

func (p JobOptions) join(parts ...string) string {
	var b strings.Builder
	b.Grow(64)
	b.WriteString(p.namespace)
	b.WriteByte(':')
	b.WriteString(p.root)
	b.WriteByte(':')
	b.WriteString(p.dir)
	for _, part := range parts {
		b.WriteByte(':')
		b.WriteString(part)
	}
	return b.String()
}

func (p JobOptions) JobListKey() string {
	return p.join("LS")
}
