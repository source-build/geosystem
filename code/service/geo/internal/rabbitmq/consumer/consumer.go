package consumer

import (
	"sync"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/internal/seodiagnose"
)

var once sync.Once

func Run() func() {
	var closeFn func()
	once.Do(func() {
		r, err := NewAIDiagnosisConsumer()
		if err != nil {
			panic(err)
		}
		r.Run()

		cb, err := NewAIDiagnosisCallbackConsumer()
		if err != nil {
			panic(err)
		}
		cb.Run()

		optimizeReport, err := NewAIDiagnoseOptimizeReportConsumer()
		if err != nil {
			panic(err)
		}
		optimizeReport.Run()

		ac, err := NewAICreationConsumer()
		if err != nil {
			panic(err)
		}
		ac.Run()

		seo := seodiagnose.NewWorker(fit.PG)
		seo.Run()

		closeFn = func() {
			seo.Close()
			ac.Close()
			optimizeReport.Close()
			cb.Close()
			r.Close()
		}
	})

	return closeFn
}
