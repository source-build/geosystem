package idgen

import "sourcebuild.cn/code/microservices/internal/gen"

func GenerateSubmissionSingleMediaOrderNo() uint64 {
	return gen.NewID(100)
}

func GenerateSubmissionProviderOrderNo() uint64 {
	return gen.NewID(101)
}
