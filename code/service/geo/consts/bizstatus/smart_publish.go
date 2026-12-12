package bizstatus

const BizTypeSmartPublishTask = "smart_publish_task"

type SmartPublishTaskStatus int8

const (
	SmartPublishTaskStatusActive SmartPublishTaskStatus = iota + 1

	SmartPublishTaskStatusClaimed

	SmartPublishTaskStatusCompleted

	SmartPublishTaskStatusTerminated
)

type SmartPublishTaskItemStatus int8

const (
	SmartPublishTaskItemStatusPublished SmartPublishTaskItemStatus = 1
)
