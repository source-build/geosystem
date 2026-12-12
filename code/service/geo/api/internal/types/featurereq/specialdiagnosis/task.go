package specialdiagnosis

import "time"

type CreateTaskRequest struct {
	ReportAction        string   `form:"report_action" json:"report_action"`
	ReportTaskID        uint     `form:"report_task_id" json:"report_task_id"`
	SourceTaskID        uint     `form:"source_task_id" json:"source_task_id"`
	SourceWordIDs       []uint   `form:"source_word_ids" json:"source_word_ids"`
	RetryTaskID         uint     `form:"retry_task_id" json:"retry_task_id"`
	KeywordIDs          []uint   `form:"keyword_ids" json:"keyword_ids"`
	IncludeMemberTopics bool     `form:"include_member_topics" json:"include_member_topics"`
	TopicIDs            []uint   `form:"topic_ids" json:"topic_ids"`
	Platforms           []string `form:"platforms" json:"platforms"`
	ExpectedUnitPrice   *float64 `form:"expected_unit_price" json:"expected_unit_price"`
}

type TaskListRequest struct {
	Before        uint64
	OwnOnly       bool
	Search        string
	Status        string
	Platform      string
	CreatedFrom   time.Time
	CreatedBefore time.Time
}
