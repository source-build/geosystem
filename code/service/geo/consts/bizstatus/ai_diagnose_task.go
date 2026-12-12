package bizstatus

type AIDiagnoseTaskStatus uint8

const (
	AIDiagnoseTaskSubmitted AIDiagnoseTaskStatus = 1

	AIDiagnoseTaskServerQueueing AIDiagnoseTaskStatus = 2

	AIDiagnoseTaskClientQueueing AIDiagnoseTaskStatus = 3

	AIDiagnoseTaskProcessing AIDiagnoseTaskStatus = 4

	AIDiagnoseTaskCancelled AIDiagnoseTaskStatus = 5

	AIDiagnoseTaskFailed AIDiagnoseTaskStatus = 6

	AIDiagnoseGenerateReportProcessing AIDiagnoseTaskStatus = 9

	AIDiagnoseTaskCompleted AIDiagnoseTaskStatus = 7
)
