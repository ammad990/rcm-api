package taskInbox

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

type NullableFloat64Column struct {
	Values []float64 // actual values
	Mask   []uint64  // null flags: 1 = valid, 0 = null
}

type TaskInbox struct {
	TaskID               int          `json:"task_id"`
	TaskName             string       `json:"task_name"`
	TaskDescription      string       `json:"task_description"`
	TaskAssociation      string       `json:"task_association"`
	TaskAssociationLabel string       `json:"task_association_label"`
	TaskStatus           string       `json:"task_status"`
	TaskStatusName       string       `json:"task_status_name"`
	TaskStatusColor      string       `json:"task_status_color"`
	TaskDueDate          sql.NullTime `json:"task_due_date"`
	TaskCreateDate       sql.NullTime `json:"task_create_date"`

	OwnerID        int32  `json:"owner_id"`
	OwnerFirstName string `json:"owner_first_name"`
	OwnerLastName  string `json:"owner_last_name"`

	WorkflowName        string `json:"workflow_name"`
	WorkflowDescription string `json:"workflow_description"`

	ResidentID             int32        `json:"resident_id"`
	ResidentFirstName      string       `json:"resident_first_name"`
	ResidentLastName       string       `json:"resident_last_name"`
	ImportResidentID       string       `json:"import_resident_id"`
	ResidentBirthDate         sql.NullTime     `json:"resident_birth_date"`
	ResidentDischargedDate sql.NullTime `json:"resident_discharged_date"`
	ResidentAdmit          sql.NullTime `json:"resident_admit"`
	ResidentMedicaidID            string `json:"resident_medicaid_id"`
	ResidentMedicareBeneficiaryID string `json:"resident_medicare_beneficiary_id"`

	FacilityName string `json:"facility_name"`

	BalanceID        int32           `json:"balance_id"`
	BalanceTotal     sql.NullFloat64 `json:"balance_total"`
	BalanceCurrent   sql.NullFloat64 `json:"balance_current"`
	BalanceBucket30  sql.NullFloat64 `json:"balance_bucket_30"`
	BalanceBucket60  sql.NullFloat64 `json:"balance_bucket_60"`
	BalanceBucket90  sql.NullFloat64 `json:"balance_bucket_90"`
	BalanceBucket120 sql.NullFloat64 `json:"balance_bucket_120"`
	BalanceBucket150 sql.NullFloat64 `json:"balance_bucket_150"`
	BalanceBucket180 sql.NullFloat64 `json:"balance_bucket_180"`
	BalanceBucket210 sql.NullFloat64 `json:"balance_bucket_210"`
	BalanceBucket240 sql.NullFloat64 `json:"balance_bucket_240"`
	BalanceBucket270 sql.NullFloat64 `json:"balance_bucket_270"`
	BalanceBucket300 sql.NullFloat64 `json:"balance_bucket_300"`
	BalanceBucket330 sql.NullFloat64 `json:"balance_bucket_330"`
	BalanceBucket360 sql.NullFloat64 `json:"balance_bucket_360"`
	BalanceBucket390 sql.NullFloat64 `json:"balance_bucket_390"`
	BalanceBucket420 sql.NullFloat64 `json:"balance_bucket_420"`
	BalanceBucket450 sql.NullFloat64 `json:"balance_bucket_450"`
	BalanceBucket480 sql.NullFloat64 `json:"balance_bucket_480"`
	BalanceBucket510 sql.NullFloat64 `json:"balance_bucket_510"`
	BalanceBucket540 sql.NullFloat64 `json:"balance_bucket_540"`
	BalanceBucket570 sql.NullFloat64 `json:"balance_bucket_570"`
	BalanceBucket600 sql.NullFloat64 `json:"balance_bucket_600"`
	BalanceBucket630 sql.NullFloat64 `json:"balance_bucket_630"`
	BalanceBucket660 sql.NullFloat64 `json:"balance_bucket_660"`
	BalanceBucket690 sql.NullFloat64 `json:"balance_bucket_690"`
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

	ResidentID       int32  `json:"resident_id"`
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
