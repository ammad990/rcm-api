package workflows_templates

import (
	"database/sql"
)

type TaskTemplate struct {
	ID           int            `json:"id"`
	WorkFlowName string         `json:"workflow_name"`
	AttachedTo   sql.NullString `json:"attached_to,omitempty"`
	WorkflowType sql.NullString `json:"workflow_type,omitempty"`
	FirstName    sql.NullString `json:"first_name,omitempty"`
	LastName     sql.NullString `json:"last_name,omitempty"`
	TaskId       sql.NullInt64  `json:"task_id,omitempty"`
	TaskName     sql.NullString `json:"task_name,omitempty"`
	DueDate      sql.NullInt64  `json:"due_date,omitempty"`
	DueDateType  sql.NullString `json:"due_date_type,omitempty"`
	Order        sql.NullInt64  `json:"task_order,omitempty"`
	TaskTriggers []TaskTrigger  `json:"task_triggers,omitempty"`
	TaskOwner    sql.NullString `json:"task_owner,omitempty"`
	TaskDesc     sql.NullString `json:"task_desc,omitempty"`
}

type TaskTrigger struct {
	ID           string `json:"id"`
	TypeSelected int    `json:"typeSelected"`
	TriggerDays  int    `json:"triggerDays"`
	Type         string `json:"type"`
	TaskItem     int    `json:"taskItem"`
	Status       int    `json:"status"`
	Color        string `json:"color"`
	StatusName   string `json:"statusName"`
}
