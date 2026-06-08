package workflows

import (
	"database/sql"
)

type CompactBucket struct {
	Color             string `json:"color"`
	BucketNameCurrent string `json:"bucket_name_current"`
}

type CompactNote struct {
	Text        string `json:"text"`
	Type        string `json:"type"`
	NoteOwner   string `json:"noteOwner"`
	CreatedDate string `json:"createdDate"`
}

type WorkFlow struct {
	GroupID string `json:"group_id"`

	WorkFlowDueDate     sql.NullTime `json:"detail"`
	WorkflowID          string       `json:"workflow_id"`
	WorkflowName        string       `json:"workflow_name"`
	WorkflowTemplateID  string       `json:"workflow_template_id"`
	WorkflowDescription string       `json:"workflow_description"`
	WorkflowColor       string       `json:"workflow_color"`
	WorkflowBucketID    string       `json:"workflow_bucket_id"`
	WorkflowBalanceID   string       `json:"workflow_balance_id"`

	FacilityID   string `json:"facility_id"`
	FacilityName string `json:"facility_name"`

	Patient      string `json:"patient"`
	BalanceTotal string `json:"balance_total"`

	ResidentID       string `json:"resident_id"`
	ResidentName     string `json:"resident_last_name"`
	ResidentImportID string `json:"resident_import_id"`

	ResidentTasksIds string `json:"resident_tasks_ids"`
	TaskIds          string `json:"task_ids"`

	WorkFlowBucketNameCurrent string `json:"bucket_name_current,omitempty"`
	WorkFlowBucketPeriod      string `json:"bucket_period,omitempty"`
	WorkFlowBucketTotal       string `json:"balance_total,omitempty"`
	WorkFlowBucketDate        string `json:"bucket_date,omitempty"`

	PayerDesc     sql.NullString `json:"payer_desc,omitempty"`
	PayerCode     interface{}    `json:"payer_code,omitempty"`
	PayerCode2    interface{}    `json:"payer_code2,omitempty"`
	PayerTypeID   interface{}    `json:"payer_type_id,omitempty"`
	PayerTypeName sql.NullString `json:"payer_type_name,omitempty"`

	BalanceID            string         `json:"balance_id,omitempty"`
	BalanceInsuranceCo   sql.NullString `json:"balance_insurance_co,omitempty"`
	BalancePolicyNumber  sql.NullString `json:"balance_policy_number,omitempty"`
	BalanceCountEmrNotes interface{}    `json:"balance_count_emr_notes,omitempty"`
	OtherBalanceTotal    string         `json:"balance_total,omitempty"`

	StaffFirstName string `json:"employee_first_name,omitempty"`
	StaffLastName  string `json:"employee_last_name,omitempty"`
	StaffID        string `json:"employee_id,omitempty"`

	WorkflowAssociation string `json:"workflow_association,omitempty"`
}

type WorkFlowTemplate struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	AttachedTo string `json:"attached_to"`
	Color      string `json:"color"`
}
