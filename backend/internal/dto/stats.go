package dto

type ProjectStats struct {
	ByStatus   map[string]int64 `json:"by_status"`
	ByAssignee map[string]int64 `json:"by_assignee"`
}
