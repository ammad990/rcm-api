package handlers

import (
	"database/sql"
)

type CompactBucket struct {
	Color             string `json:"color"`
	BucketNameCurrent string `json:"bucket_name_current"`
}

type Balance struct {
	BalanceID                 int             `json:"balance_id"`
	BalanceTotal              float64         `json:"balance_total"`
	BucketSubTotal            float64         `json:"bucket_subTotal"`
	BalanceCurrent            float64         `json:"balance_current"`
	BalanceBucket30           float64         `json:"balance_bucket_30"`
	BalanceBucket60           float64         `json:"balance_bucket_60"`
	BalanceBucket90           float64         `json:"balance_bucket_90"`
	BalanceBucket120          float64         `json:"balance_bucket_120"`
	BalanceBucket150          float64         `json:"balance_bucket_150"`
	BalanceBucket180          float64         `json:"balance_bucket_180"`
	BalanceBucket210          float64         `json:"balance_bucket_210"`
	BalanceBucket240          float64         `json:"balance_bucket_240"`
	BalanceBucket270          float64         `json:"balance_bucket_270"`
	BalanceBucket300          float64         `json:"balance_bucket_300"`
	BalanceBucket330          float64         `json:"balance_bucket_330"`
	BalanceBucket360          float64         `json:"balance_bucket_360"`
	BalanceBucket390          float64         `json:"balance_bucket_390"`
	BalanceBucket420          float64         `json:"balance_bucket_420"`
	BalanceBucket450          float64         `json:"balance_bucket_450"`
	BalanceBucket480          float64         `json:"balance_bucket_480"`
	BalanceBucket510          float64         `json:"balance_bucket_510"`
	BalanceBucket540          float64         `json:"balance_bucket_540"`
	BalanceBucket570          float64         `json:"balance_bucket_570"`
	BalanceBucket600          float64         `json:"balance_bucket_600"`
	BalanceBucket630          float64         `json:"balance_bucket_630"`
	BalanceBucket660          float64         `json:"balance_bucket_660"`
	BalanceBucket690          float64         `json:"balance_bucket_690"`
	BalancesInsuranceCo       sql.NullString  `json:"balances_insurance_co"`
	BalanceInsuranceCompanyID interface{}     `json:"balance_insurance_company_id"`
	BalancesPolicyNumber      sql.NullString  `json:"balances_policy_number"`
	BalanceCountEmrNotes      interface{}     `json:"balance_count_emr_notes"`
	BalanceCountNotes         interface{}     `json:"balance_count_notes"`
	BalanceCountTaskNotes     interface{}     `json:"balance_count_task_notes"`
	BalanceColor              interface{}     `json:"balance_color"`
	FacilityID                int             `json:"facility_id"`
	FacilityName              sql.NullString  `json:"facility_name"`
	ResidentID                int             `json:"resident_id"`
	ResidentFirstName         sql.NullString  `json:"resident_first_name"`
	ResidentLastName          sql.NullString  `json:"resident_last_name"`
	ImportResidentID          sql.NullString  `json:"import_resident_id"`
	ResidentBirthDate         interface{}     `json:"resident_birth_date"`
	ResidentDischargedDate    interface{}     `json:"resident_discharged_date"`
	ResidentAdmit             interface{}     `json:"resident_admit"`
	ContactFirstName          interface{}     `json:"contact_first_name"`
	ContactLastName           interface{}     `json:"contact_last_name"`
	ContactNumber             interface{}     `json:"contact_number"`
	PayerID                   int             `json:"payer_id"`
	PayerDesc                 sql.NullString  `json:"payer_desc"`
	PayerCode                 interface{}     `json:"payer_code"`
	PayerCode2                interface{}     `json:"payer_code2"`
	PayerTypeID               interface{}     `json:"payer_type_id"`
	PayerTypeName             sql.NullString  `json:"payer_type_name"`
	WorkflowName              sql.NullString  `json:"workflow_name"`
	Buckets                   []CompactBucket `json:"buckets"`
	Notes                     []CompactNote   `json:"notes"`
}

type CompactNote struct {
	Text        string `json:"text"`
	Type        string `json:"type"`
	NoteOwner   string `json:"noteOwner"`
	CreatedDate string `json:"createdDate"`
}

type ExcelColumnMapping struct {
	FilterKey string  `json:"filter_key"`
	HeaderKey string  `json:"header_key"`
	ExcelCol  string  `json:"excel_col"`
	ColRange  int     `json:"col_range"`
	IsVisible bool    `json:"is_visible"`
	Width     float64 `json:"width"`
}

type Color struct {
	HexColor sql.NullString `json:"hex_color"`
	Label    sql.NullString `json:"label"`
}
