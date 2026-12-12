package bizstatus

type CreationTaskStatus int

const (
	CreationTaskStatusCreated CreationTaskStatus = iota + 1

	CreationTaskStatusProcessing

	CreationTaskStatusDone

	CreationTaskStatusFailed
)
