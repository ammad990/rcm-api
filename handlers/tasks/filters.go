package taskInbox

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

type Filters struct {
	misc.RootFilters
	OwnerIn     string   `json:"owner_in,omitempty"`
	CreatedByIn string   `json:"created_by_in,omitempty"`
	WorkFlows   []string `json:"workflows,omitempty"`

	TaskName string `json:"name,omitempty"`
	TaskIn   string `json:"task_in,omitempty"`

	TaskDescription string `json:"description,omitempty"`
	AssociationIn   string `json:"association_in,omitempty"`

	WorkflowName   string   `json:"workflow_name,omitempty"`
	ColumnSettings string   `json:"columnSettings,omitempty"`
	WorkflowId     string   `json:"workflow_id,omitempty"`
	VisibleColumns []string `json:"visibleColumns,omitempty"`
	Statuses       string   `json:"statuses,omitempty"`

	StatusCodes string `json:"status_code,omitempty"`

	DueDate       string `json:"due_date,omitempty"`
	Total         string `json:"total,omitempty"`
	AmountFilters string `json:"amount_filter,omitempty"`

	BucketDate     string `json:"bucket_date,omitempty"`
	WorkFlowBucket string `json:"workflow_bucket,omitempty"`

	BucketDateIn []string `json:"bucket_date_in,omitempty"`
	DueDateIn    string   `json:"due_date_in,omitempty"`

	TaskState string `json:"task_state,omitempty"`

	AllFacilities []bool `json:"all_facilities,omitempty"`
	BalanceID     int    `json:"balance_id,omitempty"`

	Facilities []string `json:"facilities,omitempty"`
	Resident   string   `json:"resident,omitempty"`
	ResidentID string   `json:"resident_id,omitempty"`

	Payers     []string `json:"payers,omitempty"`
	PayerTypes []string `json:"payer_types,omitempty"`

	ResidentPayerIds     string `json:"payer_name,omitempty"`
	ResidentPayerTypeIds string `json:"payer_type,omitempty"`

	Search string `json:"search,omitempty"`

	SortingID string `json:"sorting_id,omitempty"`

	CompanyExternalID string `json:"company_external_id,omitempty"`

	ReportNoteType    string    `json:"report_note_type,omitempty"`
	ReportMaxNote     CustomInt `json:"report_max_note,omitempty"`
	ReportMaxUserNote CustomInt `json:"report_max_user_note,omitempty"`

	ReportUsers           string            `json:"report_users,omitempty"`
	ReportPositions       string            `json:"report_positions,omitempty"`
	BucketColorBalanceIDs map[string]string `json:"bucket_color_balance_ids,omitempty"`

	AdmitDate        string `json:"admit_date,omitempty"`
	AdmitDateIn      string `json:"admit_date_in,omitempty"`
	DischargedDate   string `json:"discharged_date,omitempty"`
	DischargedDateIn string `json:"discharged_date_in,omitempty"`
	CreatedDate      string `json:"create_date,omitempty"`
	CreatedDateIn    string `json:"create_date_in,omitempty"`
	MedicaidId       string `json:"medicaid_id,omitempty"`
	MedicaidIdIn     string `json:"medicaid_id_in,omitempty"`
	MedicaidIdNotIn  string `json:"medicaid_id_not_in,omitempty"`
	MBI              string `json:"medicare_beneficiary_id,omitempty"`
	MBIIn            string `json:"medicare_beneficiary_id_in,omitempty"`
	MBINotIn         string `json:"medicare_beneficiary_id_not_in,omitempty"`

	IsDataRelay bool `json:"is_data_relay,omitempty"`
	Is24Bucket  bool `json:"is_24_bucket,omitempty"`

	BucketSubTotal string `json:"bucket_subTotal,omitempty"`
	HiddenBuckets  string `json:"hiddenBuckets,omitempty"`

	WorkFlowAttachTo string           `json:"is_bucket,omitempty"`
	WorkFlowTemplate WorkFlowTemplate `json:"workflow_template,omitempty"`
	WorkFlowDetail   string           `json:"detail,omitempty"`

	WorkFlowDetailIn string `json:"detail_in,omitempty"`

	WorkFlowDetailNotIn string `json:"detail_not_in,omitempty"`

	AssignedMe bool `json:"assigned_me,omitempty"`

	ReturnFiltersBy []string `json:"return_filters_by,omitempty"`

	ClientURL string `json:"client_url,omitempty"`

	Tasks  []map[string]interface{} `json:"tasks,omitempty"`
	Extras map[string]interface{}   `json:"-"`

	OrderByWorkflow string `json:"order_by_workflow,omitempty"`
	OrderByFacility string `json:"order_by_facility,omitempty"`
	OrderByResident string `json:"order_by_resident,omitempty"`

	OrderByStatus      string `json:"order_by_status,omitempty"`
	OrderByDescription string `json:"order_by_description,omitempty"`
	OrderByTask        string `json:"order_by_task,omitempty"`

	OrderByPayer     string `json:"order_by_payer_name,omitempty"`
	OrderByPayerType string `json:"order_by_payer_type,omitempty"`
	OrderByDetail    string `json:"order_by_detail,omitempty"`
	OrderByDueDate   string `json:"order_by_due_date,omitempty"`
	OrderByTotal     string `json:"order_by_total,omitempty"`

	OrderByAssociation string `json:"order_by_association,omitempty"`
	OrderByAmount      string `json:"order_by_amount,omitempty"`
	OrderByCreatedAt   string `json:"order_by_created_at,omitempty"`
	OrderByOwner       string `json:"order_by_owner,omitempty"`
	OrderByCreatedBy   string `json:"order_by_created_by,omitempty"`

	OrderByAdmitDate      string `json:"order_by_admit_date,omitempty"`
	OrderByDischargedDate string `json:"order_by_discharged_date,omitempty"`
	OrderByMedicaidId     string `json:"order_by_medicaid_id,omitempty"`
	OrderByMBI            string `json:"order_by_medicare_beneficiary_id,omitempty"`
}

type AmountFilter struct {
	Type   string `json:"type,omitempty"`
	Title  string `json:"title,omitempty"`
	From   string `json:"value_from,omitempty"`
	To     string `json:"value_to,omitempty"`
	Column string `json:"column,omitempty"`
}

type Settings struct {
	Code sql.NullInt32
}

func (f *Filters) likeFilter(column, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf(" %s LIKE '%%%s%%'", column, value)
}

func (f *Filters) equalFilter(column, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf(" %s = '%s'", column, value)
}

func (f *Filters) searchFilter(search string) string {
	buckets := []string{
		"bucket_30", "bucket_60", "bucket_90", "bucket_120", "bucket_150",
		"bucket_180", "bucket_210", "bucket_240", "bucket_270", "bucket_300",
		"bucket_330", "bucket_360", "bucket_390", "bucket_420", "bucket_450",
		"bucket_480", "bucket_510", "bucket_540", "bucket_570", "bucket_600",
		"bucket_630", "bucket_660", "bucket_690",
	}

	var parts []string

	parts = append(parts, f.likeFilter("facilities.name", search))

	parts = append(parts, fmt.Sprintf("( %s OR %s OR %s )",
		f.likeFilter("residents.first_name", search),
		f.likeFilter("residents.last_name", search),
		f.likeFilter("residents.resident_id", search),
	))

	parts = append(parts, f.likeFilter("CONCAT(owners.first_name, ' ', owners.last_name)", search))

	for _, col := range []string{
		"payers.`desc`",
		"tasks.name",
		"tasks.description",
		"workflows.name",
		"facilities.name",
		"workflows.description",
	} {
		parts = append(parts, f.likeFilter(col, search))
	}

	for _, b := range buckets {
		parts = append(parts, f.equalFilter("balances."+b, search))
	}

	parts = append(parts, f.equalFilter("balances.current", search), f.equalFilter("balances.total", search))

	return fmt.Sprintf(" AND ( %s )", strings.Join(parts, " OR "))

}
func (f *Filters) GetFilters(
	db *sql.DB,
	companyId string,
	userID string,
) (string, string) {
	if f == nil {
		return "", ""
	}
	var filters string
	residentBalanceFiltersSQL := ""

	filters += misc.GetUserRolesQueryByTasks(db, userID, companyId)

	if f.ColumnSettings != "" {
		f.VisibleColumns = strings.Split(f.ColumnSettings, ",")
		f.VisibleColumns = misc.RemoveByValue(f.VisibleColumns, "createdby")
		f.VisibleColumns = misc.RemoveByValue(f.VisibleColumns, "inbox_bulkUpdate")

		for i, column := range f.VisibleColumns {
			if column == "resident" && !contains(f.VisibleColumns, "resident_id") {
				f.VisibleColumns = append(f.VisibleColumns[:i+1], append([]string{"resident_birth_date"}, f.VisibleColumns[i+1:]...)...)
				f.VisibleColumns = append(f.VisibleColumns[:i+2], append([]string{"resident_id"}, f.VisibleColumns[i+2:]...)...)
			}
		}
	}
	if f.Facilities != nil {
		filters += misc.DataInFilter("`tasks`.`facility_id`", f.Facilities)
	}

	if f.Resident != "" {
		words := cleanAndFilter(f.Resident)

		if len(words) > 0 {
			for _, word := range words {
				filters += " AND ("
				filters += fmt.Sprintf(`
					residents.first_name like '%%%s%%'
					OR residents.last_name like '%%%s%%'
					OR residents.resident_id like '%%%s%%'
				
				`, word, word, word)
				filters += ") "
			}
		}
	}

	if f.ResidentID != "" {
		residentId := cleanAndFilter(f.ResidentID)
		if len(residentId) > 0 {
			filters += misc.LikeFilter("residents.resident_id", residentId[0])
		}
	}

	if f.Search != "" {
		search := f.Search

		items := strings.Split(search, ",")
		for _, item := range items {
			filters += f.searchFilter(strings.TrimSpace(misc.SanitizeInput(item)))
		}
	}

	if f.Payers != nil {
		filters += misc.DataInFilter("`payers`.`id`", f.Payers)
	}

	if f.PayerTypes != nil {
		filters += misc.DataInFilter("`payer_types`.`id`", f.PayerTypes)
	}

	if f.WorkflowName != "" {
		filters += misc.LikeFilter("workflows.name", f.WorkflowName)
	}

	if f.WorkFlowDetail != "" {
		filters += fmt.Sprintf(" AND (payers.desc LIKE '%%%s%%' OR workflows.description LIKE '%%%s%%') ", f.WorkFlowDetail, f.WorkFlowDetail)
	}
	if f.MedicaidIdIn != "" && f.MedicaidIdIn != "[]" {
		MedicaidIdIn := cleanArrayString(f.MedicaidIdIn)
		if len(MedicaidIdIn) > 0 {
			filters += " AND ("
			if contains(MedicaidIdIn, "-1") && len(MedicaidIdIn) == 1 {
				filters += "residents.medicaid_id = '' OR residents.medicaid_id IS NULL"
			} else {
				quotedParam := getQuotedParams(MedicaidIdIn)
				filters += fmt.Sprintf("residents.medicaid_id IN (%s)", strings.Join(quotedParam, ", "))

				if contains(MedicaidIdIn, "-1") {
					filters += " OR (residents.medicaid_id = '' OR residents.medicaid_id IS NULL)"
				}
			}
			filters += ")"
		}
	}
	if f.MedicaidIdNotIn != "" && f.MedicaidIdNotIn != "[]" {
		MedicaidIdNotIn := cleanArrayString(f.MedicaidIdNotIn)
		if len(MedicaidIdNotIn) > 0 {
			filters += " AND ("
			if contains(MedicaidIdNotIn, "-1") && len(MedicaidIdNotIn) == 1 {
				filters += "residents.medicaid_id IS NOT NULL AND residents.medicaid_id != ''"
			} else {
				quotedParam := getQuotedParams(MedicaidIdNotIn)
				filters += fmt.Sprintf("residents.medicaid_id NOT IN (%s)", strings.Join(quotedParam, ", "))
				if contains(MedicaidIdNotIn, "-1") {
					filters += " AND (residents.medicaid_id IS NOT NULL AND residents.medicaid_id != '')"
				}
			}

			filters += ")"
		}
	}
	if f.MBIIn != "" && f.MBIIn != "[]" {
		MBIIn := cleanArrayString(f.MBIIn)
		if len(MBIIn) > 0 {
			filters += " AND ("
			if contains(MBIIn, "-1") && len(MBIIn) == 1 {
				filters += "residents.medicare_beneficiary_id = '' OR residents.medicare_beneficiary_id IS NULL"
			} else {
				quotedParam := getQuotedParams(MBIIn)
				filters += fmt.Sprintf("residents.medicare_beneficiary_id IN (%s)", strings.Join(quotedParam, ", "))
				if contains(MBIIn, "-1") {
					filters += " OR (residents.medicare_beneficiary_id = '' OR residents.medicare_beneficiary_id IS NULL)"
				}
			}
			filters += ")"
		}
	}
	if f.MBINotIn != "" && f.MBINotIn != "[]" {
		MBINotIn := cleanArrayString(f.MBINotIn)
		if len(MBINotIn) > 0 {
			filters += " AND ("
			if contains(MBINotIn, "-1") && len(MBINotIn) == 1 {
				filters += "residents.medicare_beneficiary_id IS NOT NULL AND residents.medicare_beneficiary_id != ''"
			} else {
				quotedParam := getQuotedParams(MBINotIn)
				filters += fmt.Sprintf("residents.medicare_beneficiary_id NOT IN (%s)", strings.Join(quotedParam, ", "))
				if contains(MBINotIn, "-1") {
					filters += " AND (residents.medicare_beneficiary_id IS NOT NULL AND residents.medicare_beneficiary_id != '')"
				}
			}
			filters += ")"
		}
	}
	if f.WorkFlowDetailIn != "" && f.WorkFlowDetailIn != "[]" {
		workFlowDetailIn := cleanArrayString(f.WorkFlowDetailIn)
		if len(workFlowDetailIn) > 0 {
			filters += " AND ("
			if contains(workFlowDetailIn, "0") && len(workFlowDetailIn) == 1 {
				filters += "workflows.description = '' OR workflows.description IS NULL"
			} else {
				filters += fmt.Sprintf("workflows.description IN (SELECT description FROM workflows WHERE id IN (%s))", strings.Join(workFlowDetailIn, ","))

				if contains(workFlowDetailIn, "0") {
					filters += " OR (workflows.description = '' OR workflows.description IS NULL)"
				}
			}
			filters += ")"
		}
	}

	if f.WorkFlowDetailNotIn != "" && f.WorkFlowDetailNotIn != "[]" {
		workFlowDetailNotIn := cleanArrayString(f.WorkFlowDetailNotIn)
		if len(workFlowDetailNotIn) > 0 {
			filters += " AND ("

			if contains(workFlowDetailNotIn, "0") && len(workFlowDetailNotIn) == 1 {
				filters += "workflows.description IS NOT NULL AND workflows.description != ''"
			} else {
				filters += fmt.Sprintf("workflows.description NOT IN (SELECT description FROM workflows WHERE id IN (%s)) ", strings.Join(workFlowDetailNotIn, ","))

				if contains(workFlowDetailNotIn, "0") {
					filters += " OR (workflows.description IS NOT NULL AND workflows.description != '')"
				}
			}

			filters += ")"
		}
	}

	if f.TaskName != "" {
		filters += misc.LikeFilter("tasks.name", f.TaskName)
	}

	if f.TaskDescription != "" {
		filters += misc.LikeFilter("tasks.description", f.TaskDescription)
	}

	if f.DueDate != "" {
		filters += misc.DateFilter(f.DueDate, "tasks.due_date")
	}

	if f.DueDateIn != "" {
		dueDateIn := cleanArrayString(f.DueDateIn)
		if len(dueDateIn) > 0 {
			filters += misc.DataInFilter("tasks.due_date", dueDateIn)
		}
	}

	if len(f.Tasks) > 0 {
		for i, task := range f.Tasks {
			order := task["order"]
			statuses := task["statuses"]

			statusesStr, ok := statuses.([]interface{})
			if !ok {
				log.Println("failed to convert statuses to []interface{}")
				continue
			}

			if i == 0 {
				filters += " AND ("
			} else {
				filters += " OR "
			}

			filters += fmt.Sprintf("tasks.`order` = %s AND task_statuses.code IN (", order)

			for j, status := range statusesStr {
				statusStr, _ := status.(string)
				if j == 0 {
					filters += statusStr
				} else {
					filters += ", " + statusStr
				}
			}
			filters += ")"
			filters += ")"
		}
	}

	if f.OwnerIn != "" {
		owners := cleanArrayString(f.OwnerIn)
		if len(owners) > 0 {
			filters += misc.DataInFilter("owners.id", owners)
		}
	}

	if f.CreatedByIn != "" {
		createdBy := cleanArrayString(f.CreatedByIn)
		if len(createdBy) > 0 {
			filters += misc.DataInFilter("creators.id", createdBy)
		}
	}

	if len(f.WorkFlows) > 0 {
		filters += misc.DataInFilter("workflows.workflow_template_id", f.WorkFlows)
	}

	if f.AssociationIn != "" {
		associations := cleanArrayString(f.AssociationIn)
		if len(associations) > 0 {
			filters += " AND ("
			for i, association := range associations {
				if i == 0 {
					filters += "tasks.association = '" + association + "'" + " OR tasks.association_label = '" + association + "'"
				} else {
					filters += " OR tasks.association = '" + association + "'" + " OR tasks.association_label = '" + association + "'"
				}
			}
			filters += ")"
		}
	}

	if f.TaskIn != "" {
		tasks := cleanArrayString(f.TaskIn)
		if len(tasks) > 0 {
			filters += misc.DataInFilter("tasks.name", tasks)
		}
	}

	if f.StatusCodes != "" {
		statusCodes := cleanArrayString(f.StatusCodes)
		if len(statusCodes) > 0 {
			filters += misc.DataInFilter("task_statuses.code", statusCodes)
		}
	}

	if f.CreatedDateIn != "" {
		createdDate := cleanArrayString(f.CreatedDateIn)
		if len(createdDate) > 0 {
			filters += misc.DataInFilter("date(tasks.created_at)", createdDate)
		}
	}

	if f.CreatedDate != "" {
		filters += misc.DateFilter(f.CreatedDate, "tasks.created_at")
	}

	if f.AdmitDate != "" {
		filters += misc.DateFilter(f.AdmitDate, "residents.admit")
	}

	if f.AdmitDateIn != "" {
		admitDateIn := cleanArrayString(f.AdmitDateIn)
		if len(admitDateIn) > 0 {
			filters += misc.DateInWithNullFilter("residents.admit", admitDateIn)
		}
	}

	if f.DischargedDate != "" {
		filters += misc.DateFilter(f.DischargedDate, "residents.discharged_date")
	}

	if f.DischargedDateIn != "" {
		dischargedDateIn := cleanArrayString(f.DischargedDateIn)
		if len(dischargedDateIn) > 0 {
			filters += misc.DateInWithNullFilter("residents.discharged_date", dischargedDateIn)
		}
	}

	if f.AmountFilters != "" {
		var amountFilters []AmountFilter
		err := json.Unmarshal([]byte(f.AmountFilters), &amountFilters)
		if err != nil {
			fmt.Println("Error parsing amount filters: ", err)
		} else {
			for _, filter := range amountFilters {
				filters += " AND ( "
				columName := fmt.Sprintf("CAST(COALESCE(balances.%s, rb.%s) AS DECIMAL(10, 2))", filter.Column, filter.Column)

				if filter.Type == "between" {
					filters += fmt.Sprintf("%s BETWEEN %s AND %s", columName, filter.From, filter.To)
				} else if filter.Type == "greater_than" {
					filters += fmt.Sprintf("%s > %s", columName, filter.From)
				} else if filter.Type == "less_than" {
					filters += fmt.Sprintf("%s < %s", columName, filter.From)
				} else if filter.Type == "equal" {
					filters += fmt.Sprintf("%s = %s", columName, filter.From)
				} else if filter.Type == "not_equal" {
					filters += fmt.Sprintf("%s != %s", columName, filter.From)
				}
				filters += ") "
			}
		}
	}

	// These filters are used for resident balance filters
	if f.ResidentPayerIds != "" {
		payerIds := cleanArrayString(f.ResidentPayerIds)
		if len(payerIds) > 0 {
			residentBalanceFiltersSQL += misc.DataInFilter("b.payer_id", payerIds)
		}
	}

	if f.ResidentPayerTypeIds != "" {
		payerTypeIds := cleanArrayString(f.ResidentPayerTypeIds)
		if len(payerTypeIds) > 0 {
			residentBalanceFiltersSQL += misc.DataInFilter("payers.type_id", payerTypeIds)
		}
	}
	return filters, residentBalanceFiltersSQL
}

func cleanArrayString(input string) []string {
	cleanString := strings.Replace(input, "[", "", -1)
	cleanString = strings.Replace(cleanString, "]", "", -1)
	cleanString = strings.Replace(cleanString, "\"", "", -1)
	pieces := strings.Split(cleanString, ",")

	for i := range pieces {
		pieces[i] = misc.SanitizeInput(pieces[i])
	}

	return pieces
}

func (f *Filters) isDataRelay(db *sql.DB, companyId string) bool {
	dataRelayCompanies := map[string]string{
		"36": "",
	}
	var externalID string
	var is24Bucket bool

	query := fmt.Sprintf("SELECT external_id, is_24_buckets FROM companies WHERE id = %s LIMIT 1;", companyId)
	db.QueryRow(query).Scan(&externalID, &is24Bucket)

	f.Is24Bucket = is24Bucket
	f.CompanyExternalID = externalID

	if _, ok := dataRelayCompanies[externalID]; ok {
		return true
	}

	return false
}

type CustomInt int

func (ci *CustomInt) UnmarshalJSON(b []byte) error {
	var intValue int
	if err := json.Unmarshal(b, &intValue); err == nil {
		*ci = CustomInt(intValue)
		return nil
	}

	var stringValue string
	if err := json.Unmarshal(b, &stringValue); err == nil {
		intValue, err := strconv.Atoi(stringValue)
		if err != nil {
			return err
		}
		*ci = CustomInt(intValue)
		return nil
	}

	return fmt.Errorf("invalid value for CustomInt: %s", string(b))
}

type FacilityCompact struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

func cleanAndFilter(value string) []string {
	value = strings.TrimSpace(value)

	re := regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	value = re.ReplaceAllString(value, " ")

	words := strings.Fields(value)

	return words
}
func getQuotedParams(values []string) []string {
	quoted := make([]string, len(values))
	for i, val := range values {
		val = strings.ReplaceAll(val, "plus", "+")
		quoted[i] = fmt.Sprintf("'%s'", val)
	}
	return quoted
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (f *Filters) GetOrderBy(
	db *sql.DB,
	companyId string,
) string {
	orderBy := ""

	if f.OrderByWorkflow != "" {
		orderByWorkflow := cleanArrayString(f.OrderByWorkflow)
		if len(orderByWorkflow) > 1 {
			orderBy += "workflows.name" + " " + orderByWorkflow[1] + ","
		} else {
			orderBy += "workflows.name ASC,"
		}
	}

	if f.OrderByFacility != "" {
		orderByFacility := cleanArrayString(f.OrderByFacility)
		if len(orderByFacility) > 1 {
			orderBy += "facilities.name" + " " + orderByFacility[1] + ","
		} else {
			orderBy += "facilities.name ASC,"
		}
	}

	if f.OrderByResident != "" {
		orderByResident := cleanArrayString(f.OrderByResident)
		if len(orderByResident) > 1 {
			orderBy += "residents.last_name" + " " + orderByResident[1] + ","
		} else {
			orderBy += "residents.last_name ASC,"
		}
	}

	if f.OrderByPayer != "" {
		orderByPayer := cleanArrayString(f.OrderByPayer)
		if len(orderByPayer) > 1 {
			orderBy += "payers.desc" + " " + orderByPayer[1] + ","
		} else {
			orderBy += "payers.desc ASC,"
		}
	}

	if f.OrderByPayerType != "" {
		orderByPayerType := cleanArrayString(f.OrderByPayerType)
		if len(orderByPayerType) > 1 {
			orderBy += "payer_types.name" + " " + orderByPayerType[1] + ","
		} else {
			orderBy += "payer_types.name ASC,"
		}
	}

	if f.OrderByTask != "" {
		OrderByTask := cleanArrayString(f.OrderByTask)
		if len(OrderByTask) > 1 {
			orderBy += "tasks.name" + " " + OrderByTask[1] + ","
		} else {
			orderBy += "tasks.name ASC,"
		}
	}

	if f.OrderByDescription != "" {
		OrderByDescription := cleanArrayString(f.OrderByDescription)
		if len(OrderByDescription) > 1 {
			orderBy += "tasks.description" + " " + OrderByDescription[1] + ","
		} else {
			orderBy += "tasks.description ASC,"
		}
	}

	if f.OrderByStatus != "" {
		OrderByStatus := cleanArrayString(f.OrderByStatus)
		if len(OrderByStatus) > 1 {
			orderBy += "task_statuses.name" + " " + OrderByStatus[1] + ","
		} else {
			orderBy += "task_statuses.name ASC,"
		}
	}

	if f.OrderByDetail != "" {
		orderByDetail := cleanArrayString(f.OrderByDetail)

		if len(orderByDetail) > 1 {
			orderBy += "workflows.description" + " " + orderByDetail[1] + ","
		} else {
			orderBy += "workflows.description ASC,"
		}
	}

	if f.OrderByDueDate != "" {
		orderByDueDate := cleanArrayString(f.OrderByDueDate)

		if len(orderByDueDate) > 1 {
			orderBy += "tasks.due_date" + " " + orderByDueDate[1] + ","
		} else {
			orderBy += "tasks.due_date ASC,"
		}
	}

	if f.OrderByTotal != "" {
		orderByTotal := cleanArrayString(f.OrderByTotal)

		if len(orderByTotal) > 1 {
			if f.WorkFlowTemplate.AttachedTo == "Bucket" {
				orderBy += "workflow_buckets.bucket_balance" + " " + orderByTotal[1] + ","
			} else {
				orderBy += "balance_total" + orderByTotal[1] + ","
			}
		}
	}

	if f.OrderByAmount != "" {
		orderByAmount := cleanArrayString(f.OrderByAmount)

		if len(orderByAmount) > 1 {
			replacedName := strings.Replace(orderByAmount[0], "balances.", "balance_", -1)
			orderBy += replacedName + " " + orderByAmount[1] + ","
		}
	}

	if f.OrderByAssociation != "" {
		orderByAssociation := cleanArrayString(f.OrderByAssociation)

		if len(orderByAssociation) > 1 {
			orderBy += "tasks.association_label" + " " + orderByAssociation[1] + ","
		} else {
			orderBy += "tasks.association_label ASC,"
		}
	}

	if f.OrderByCreatedAt != "" {
		OrderByCreatedAt := cleanArrayString(f.OrderByCreatedAt)

		if len(OrderByCreatedAt) > 1 {
			orderBy += "tasks.created_at" + " " + OrderByCreatedAt[1] + ","
		} else {
			orderBy += "tasks.created_at ASC,"
		}
	}

	if f.OrderByCreatedBy != "" {
		OrderByCreatedBy := cleanArrayString(f.OrderByCreatedBy)

		if len(OrderByCreatedBy) > 1 {
			orderBy += "creators.first_name" + " " + OrderByCreatedBy[1] + ","
		} else {
			orderBy += "creators.first_name ASC,"
		}
	}

	if f.OrderByCreatedBy != "" {
		orderByCreatedBy := cleanArrayString(f.OrderByCreatedBy)

		if len(orderByCreatedBy) > 1 {
			orderBy += "owners.first_name" + " " + orderByCreatedBy[1] + ","
		} else {
			orderBy += "owners.first_name ASC,"
		}
	}

	if f.OrderByAdmitDate != "" {
		orderByAdmitDate := cleanArrayString(f.OrderByAdmitDate)

		if len(orderByAdmitDate) > 1 {
			orderBy += "residents.admit" + " " + orderByAdmitDate[1] + ","
		} else {
			orderBy += "residents.admit ASC,"
		}
	}

	if f.OrderByDischargedDate != "" {
		orderByDischargedDate := cleanArrayString(f.OrderByDischargedDate)

		if len(orderByDischargedDate) > 1 {
			orderBy += "residents.discharged_date" + " " + orderByDischargedDate[1] + ","
		} else {
			orderBy += "residents.discharged_date ASC,"
		}
	}

	if f.OrderByMedicaidId != "" {
		orderByMedicaidId := cleanArrayString(f.OrderByMedicaidId)

		if len(orderByMedicaidId) > 1 {
			orderBy += "residents.medicaid_id" + " " + orderByMedicaidId[1] + ","
		} else {
			orderBy += "residents.medicaid_id ASC,"
		}
	}

	if f.OrderByMBI != "" {
		orderByMBI := cleanArrayString(f.OrderByMBI)

		if len(orderByMBI) > 1 {
			orderBy += "residents.medicare_beneficiary_id" + " " + orderByMBI[1] + ","
		} else {
			orderBy += "residents.medicare_beneficiary_id ASC,"
		}
	}

	orderBy = strings.TrimSuffix(orderBy, ",")

	if orderBy == "" {
		orderBy = getDefaultOrderBy(db, companyId)
	}
	return orderBy
}

func getDefaultOrderBy(db *sql.DB, companyId string) string {
	query := fmt.Sprintf("SELECT code FROM settings WHERE category_name = '%s' AND state = 1 AND company_id = %s LIMIT 1", "inbox-sorting", companyId)

	setting := Settings{}
	err := db.QueryRow(query).Scan(&setting.Code)
	if err != nil {
		log.Println("Error getting default order by setting: ", err)
	}
	if setting.Code.Valid {
		switch setting.Code.Int32 {
		case 3:
			return `
				residents.last_name ASC,
				tasks.due_date DESC,
				balances.total ASC,
				tasks.order ASC
			`
		}
	}
	return `
		tasks.due_date ASC,
		balances.total DESC,
		residents.first_name ASC,
		tasks.order ASC
	`
}
