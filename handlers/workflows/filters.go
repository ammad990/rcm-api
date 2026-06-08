package workflows

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	misc "github.com/AR-Proactive/workflows-api/handlers/misc"
)

type Filters struct {
	WorkflowName   string   `json:"workflow_name,omitempty"`
	ColumnSettings string   `json:"columnSettings,omitempty"`
	WorkflowId     string   `json:"workflow_id,omitempty"`
	VisibleColumns []string `json:"visibleColumns,omitempty"`
	Statuses       string   `json:"statuses,omitempty"`

	DueDate string `json:"due_date,omitempty"`
	Total   string `json:"total,omitempty"`

	BucketDate     string `json:"bucket_date,omitempty"`
	WorkFlowBucket string `json:"workflow_bucket,omitempty"`

	BucketDateIn []string `json:"bucket_date_in,omitempty"`
	DueDateIn    []string `json:"due_date_in,omitempty"`

	TaskState string `json:"task_state,omitempty"`

	AllFacilities []bool `json:"all_facilities,omitempty"`
	BalanceID     int    `json:"balance_id,omitempty"`

	Facilities []string `json:"facilities,omitempty"`
	Resident   string   `json:"resident,omitempty"`
	ResidentID string   `json:"resident_id,omitempty"`

	Payers     []string `json:"payers,omitempty"`
	PayerTypes []string `json:"payer_types,omitempty"`

	PayerName string `json:"payer_name,omitempty"`
	PayerType string `json:"payer_type,omitempty"`

	Search string `json:"search,omitempty"`

	SortingID string `json:"sorting_id,omitempty"`

	CompanyExternalID string `json:"company_external_id,omitempty"`

	ReportNoteType    string    `json:"report_note_type,omitempty"`
	ReportMaxNote     CustomInt `json:"report_max_note,omitempty"`
	ReportMaxUserNote CustomInt `json:"report_max_user_note,omitempty"`

	ReportUsers           string            `json:"report_users,omitempty"`
	ReportPositions       string            `json:"report_positions,omitempty"`
	OrderBy               []OrderBy         `json:"order_by,omitempty"`
	BucketColorBalanceIDs map[string]string `json:"bucket_color_balance_ids,omitempty"`

	IsDataRelay bool `json:"is_data_relay,omitempty"`
	Is24Bucket  bool `json:"is_24_bucket,omitempty"`

	BucketSubTotal string `json:"bucket_subTotal,omitempty"`
	HiddenBuckets  string `json:"hiddenBuckets,omitempty"`

	WorkFlowAttachTo string           `json:"is_bucket,omitempty"`
	WorkFlowTemplate WorkFlowTemplate `json:"workflow_template,omitempty"`
	WorkFlowDetail   string           `json:"detail,omitempty"`

	AssignedMe bool `json:"assigned_me,omitempty"`

	ReturnFiltersBy []string `json:"return_filters_by,omitempty"`

	ClientURL string `json:"client_url,omitempty"`

	TaskTemplate []TaskTemplate `json:"task_template,omitempty"`

	Tasks  []map[string]interface{} `json:"tasks,omitempty"`
	Extras map[string]interface{}   `json:"-"`

	OrderByFacility       string `json:"order_by_facility,omitempty"`
	OrderByResident       string `json:"order_by_resident,omitempty"`
	OrderByPayer          string `json:"order_by_payer_name,omitempty"`
	OrderByPayerType      string `json:"order_by_payer_type,omitempty"`
	OrderByDetail         string `json:"order_by_detail,omitempty"`
	OrderByDueDate        string `json:"order_by_due_date,omitempty"`
	OrderByTotal          string `json:"order_by_total,omitempty"`
	OrderByWorkflowBucket string `json:"order_by_workflow_bucket,omitempty"`
	OrderByBucketDate     string `json:"order_by_bucket_date,omitempty"`

	NotTriggeredStatus bool `json:"not_triggered_status,omitempty"`
}

type OrderBy struct {
	Column string `json:"column,omitempty"`
	Order  string `json:"order,omitempty"`
}

func (f *Filters) GetHaving(db *sql.DB) string {
	query := ""

	if f.Statuses != "" {
		statuses := cleanArrayString(f.Statuses)

		taskStatusQuery := "SELECT name, code FROM task_statuses"
		rows, _ := db.Query(taskStatusQuery)
		taskStatuses := map[string]string{}

		var name string
		var code string

		for rows.Next() {
			rows.Scan(
				&name,
				&code,
			)
			taskStatuses[code] = name
		}

		var stringStatuses []string
		for _, status := range statuses {
			stringStatuses = append(stringStatuses, taskStatuses[status])
		}
		if len(stringStatuses) == 0 {
			return ""
		}
		caseStatement := `CASE
			WHEN MAX(IF(tasks.status = 1 AND tasks.deleted_at IS NULL, 1, 0)) = 1 THEN "Stuck"
			WHEN MAX(IF(tasks.status = 2 AND tasks.deleted_at IS NULL, 1, 0)) = 1 THEN "Working"
			WHEN MAX(IF(tasks.status = 4 AND tasks.deleted_at IS NULL, 1, 0)) = 1 AND MAX(IF(tasks.status <> 4 AND tasks.deleted_at IS NULL, 1, 0)) = 0 THEN "Not Needed"
			WHEN MAX(IF(tasks.status NOT IN (3, 4) AND tasks.deleted_at IS NULL, 1, 0)) = 0 THEN "Done"
			ELSE "Unknown"
		END`

		query += fmt.Sprintf(" HAVING %s IN ('%s')", caseStatement, strings.Join(stringStatuses, "','"))

		if f.NotTriggeredStatus {
			query += " OR MAX(IF(tasks.workflow_id IS NULL, 1, 0)) = 1 "
		}
	}

	return query
}

func getWorkFlowTemplateSetting(templateId string, db *sql.DB) string {
	workFlowAttachTo := ""
	templateQuery := fmt.Sprintf(`
			select
				attached_to
			from
				workflow_settings
			where
				workflow_settings.workflow_template_id in (%s)
			LIMIT 1;
		`, templateId)

	db.QueryRow(templateQuery).Scan(&workFlowAttachTo)

	return workFlowAttachTo
}

func getWorkFlowTemplateTaskTemplate(templateId string, db *sql.DB) []TaskTemplate {
	var taskTemplates []TaskTemplate

	taskQuery := `
		SELECT
			id,
			IFNULL(name, '') AS name,
			IFNULL(description, '') AS description,
			workflow_template_id,
			created_at,
			updated_at,
			deleted_at
		FROM
			task_templates
		WHERE
		deleted_at IS NULL AND
			task_templates.workflow_template_id = ?
		ORDER BY
			task_templates.order ASC;
	`
	rows, err := db.Query(taskQuery, templateId)
	if err != nil {
		log.Printf("failed to execute query: %v", err)
		return []TaskTemplate{}
	}

	defer rows.Close()

	for rows.Next() {
		var taskTemplate TaskTemplate

		err := rows.Scan(
			&taskTemplate.ID,
			&taskTemplate.Name,
			&taskTemplate.Description,
			&taskTemplate.WorkflowTemplateID,
			&taskTemplate.CreatedAt,
			&taskTemplate.UpdatedAt,
			&taskTemplate.DeletedAt,
		)
		if err != nil {
			log.Printf(
				"Failed to scan task template: %v",
				err,
			)
		}

		taskTemplates = append(taskTemplates, taskTemplate)
	}

	return taskTemplates
}

func getWorkFlowTemplate(templateId string, db *sql.DB) WorkFlowTemplate {
	var workflowTemplate WorkFlowTemplate

	templateQuery := fmt.Sprintf(`
			select
				id,
				name,
				attached_to,
				color
			from
				workflow_templates
			where
				workflow_templates.id in (%s)
			LIMIT 1;
		`, templateId)

	db.QueryRow(templateQuery).Scan(
		&workflowTemplate.ID,
		&workflowTemplate.Name,
		&workflowTemplate.AttachedTo,
		&workflowTemplate.Color,
	)

	return workflowTemplate
}

func (f *Filters) GetFilters(
	db *sql.DB,
	companyId string,
	userID string,
) string {
	if f == nil {
		return ""
	}
	var filters string

	filters += misc.GetUserRolesQuery(db, userID, companyId)

	if f.ColumnSettings != "" {
		f.VisibleColumns = strings.Split(f.ColumnSettings, ",")
	}

	f.TaskTemplate = getWorkFlowTemplateTaskTemplate(f.WorkflowId, db)

	if len(f.TaskTemplate) == 0 {
		f.Statuses = ""
	}

	if f.Facilities != nil {
		filters += "  AND  `facilities`.`id` in ("
		for i, facility := range f.Facilities {
			if i == 0 {
				filters += facility
			} else {
				filters += ", " + facility
			}
		}
		filters += ")"
	}

	if f.Resident != "" {
		words := cleanAndFilter(f.Resident)

		if len(words) > 0 {
			for _, word := range words {
				word = misc.SanitizeInput(word)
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
			filters += " AND (" + fmt.Sprintf(`residents.id like '%%%s%%'`, misc.SanitizeInput(residentId[0])) + ") "
		}
	}

	if f.Search != "" {
		f.Search = misc.SanitizeInput(f.Search)
		filters += fmt.Sprintf(` AND (
			facilities.name like '%%%s%%'
			OR (
				CONCAT(residents.first_name, ' ', residents.last_name) like '%%%s%%'
				OR 
				CONCAT(residents.last_name,' ', residents.first_name) LIKE '%%%s%%'
				OR 
				residents.resident_id like '%%%s%%'
			)
			OR payers.desc like '%%%s%%'
		) `, f.Search, f.Search, f.Search, f.Search, f.Search)
	}

	if f.Payers != nil {
		filters += "  AND  `payers`.`id` in ("
		for i, payer := range f.Payers {
			if i == 0 {
				filters += payer
			} else {
				filters += ", " + payer
			}
		}
		filters += ")"
	}

	if f.PayerName != "" {
		payerNames := cleanArrayString(f.PayerName)
		if len(payerNames) > 0 {
			filters += " AND ("
			for i, payerName := range payerNames {
				payerName = misc.SanitizeInput(payerName)
				if i == 0 {
					filters += fmt.Sprintf("payers.desc LIKE '%%%s%%'", payerName)
				} else {
					filters += fmt.Sprintf(" OR payers.desc LIKE '%%%s%%'", payerName)
				}
			}
			filters += ")"
		}
	}

	if f.PayerType != "" {
		payerTypes := cleanArrayString(f.PayerType)
		if len(payerTypes) > 0 {
			filters += " AND ("
			for i, payerType := range payerTypes {
				payerType = misc.SanitizeInput(payerType)
				if i == 0 {
					filters += fmt.Sprintf("payer_types.name LIKE '%%%s%%'", payerType)
				} else {
					filters += fmt.Sprintf(" OR payer_types.name LIKE '%%%s%%'", payerType)
				}
			}
			filters += ")"
		}
	}

	if f.PayerTypes != nil {
		filters += "  AND  `payer_types`.`id` in ("
		for i, payerType := range f.PayerTypes {
			if i == 0 {
				filters += payerType
			} else {
				filters += ", " + payerType
			}
		}
		filters += ")"
	}

	if f.Extras != nil {
		filters += buildSQLQuery(f.Extras)
	}

	if f.WorkflowName != "" {
		f.WorkflowName = misc.SanitizeInput(f.WorkflowName)
		filters += " AND workflows.name LIKE '%" + f.WorkflowName + "%'"
	}

	if f.WorkflowId != "" {
		f.WorkflowId = misc.SanitizeInput(f.WorkflowId)
		filters += " AND workflows.workflow_template_id IN (" + f.WorkflowId + ")"

		f.WorkFlowAttachTo = getWorkFlowTemplateSetting(f.WorkflowId, db)
		f.WorkFlowTemplate = getWorkFlowTemplate(f.WorkflowId, db)
	}

	if f.WorkFlowDetail != "" {
		f.WorkFlowDetail = misc.SanitizeInput(f.WorkFlowDetail)
		workFlowDetailQuery := "AND ("
		workFlowDetailQuery += "workflows.description  LIKE '%" + f.WorkFlowDetail + "%'"
		workFlowDetailQuery += ")"
		filters += workFlowDetailQuery
	}

	if f.DueDate != "" {
		dueDate := strings.Split(f.DueDate, ",")

		if dueDate[0] == "less_than" {
			filters += "  AND date(STR_TO_DATE(tasks.due_date, '%Y-%m-%d')) <= '" + misc.SanitizeInput(dueDate[1]) + "'"
		}

		if dueDate[0] == "greater_than" {
			filters += "  AND date(STR_TO_DATE(tasks.due_date, '%Y-%m-%d')) >= '" + misc.SanitizeInput(dueDate[1]) + "'"
		}

		if dueDate[0] == "between" {
			filters += "  AND date(STR_TO_DATE(tasks.due_date, '%Y-%m-%d')) between '" + misc.SanitizeInput(dueDate[1]) + "'  AND  '" + misc.SanitizeInput(dueDate[2]) + "'"
		}
	}

	if f.BucketDate != "" {
		bucketDate := strings.Split(f.BucketDate, ",")
		if bucketDate[0] == "less_than" {
			filters += "  AND  STR_TO_DATE(workflow_buckets.bucket_date, '%Y-%m-%d') <= '" + misc.SanitizeInput(bucketDate[1]) + "'"
		}

		if bucketDate[0] == "greater_than" {
			filters += "  AND  STR_TO_DATE(workflow_buckets.bucket_date, '%Y-%m-%d') >= '" + misc.SanitizeInput(bucketDate[1]) + "'"
		}

		if bucketDate[0] == "between" {
			filters += "  AND  STR_TO_DATE(workflow_buckets.bucket_date, '%Y-%m-%d') between '" + misc.SanitizeInput(bucketDate[1]) + "'  AND  '" + misc.SanitizeInput(bucketDate[2]) + "'"
		}
	}

	if len(f.BucketDateIn) > 0 {
		inQuery := ""

		for i, date := range f.BucketDateIn {
			date = misc.SanitizeInput(date)
			if i == 0 {
				inQuery += "'" + date + "'"
			} else {
				inQuery += ", '" + date + "'"
			}
		}

		filters += " AND " + "workflow_buckets.bucket_date IN (" + inQuery + ")"
	}

	if len(f.DueDateIn) > 0 {
		inQuery := ""

		for i, date := range f.DueDateIn {
			date = misc.SanitizeInput(date)
			if i == 0 {
				inQuery += "'" + date + "'"
			} else {
				inQuery += ", '" + date + "'"
			}
		}
		filters += " AND " + "tasks.due_date IN (" + inQuery + ")"
	}

	if f.WorkFlowBucket != "" {
		workflowBucketsArr := cleanArrayString(f.WorkFlowBucket)

		if len(workflowBucketsArr) > 0 {
			filters += " AND ("
			for i, bucket := range workflowBucketsArr {
				if i == 0 {
					filters += "workflow_buckets.bucket_name_current = 'bucket_" + bucket + "'"
				} else {
					filters += " OR workflow_buckets.bucket_name_current = 'bucket_" + bucket + "'"
				}
			}
			filters += ")"
		}

	}

	statuses := cleanArrayString(f.Statuses)
	if (len(statuses) == 0 || (len(statuses) == 1 && statuses[0] == "")) && f.NotTriggeredStatus {
		filters += `
			AND NOT EXISTS (
				SELECT 1 FROM tasks
				WHERE tasks.workflow_id = workflows.id
				AND tasks.state = 1
			)
		`
	}

	if len(f.Tasks) > 0 {
		workflowIds := filterByTasksStatuses(db, f.Tasks, companyId, f.WorkflowId, f.WorkflowName)
		if len(workflowIds) > 0 {
			filters += " AND workflows.id IN ("
			for i, id := range workflowIds {
				if i == 0 {
					filters += strconv.Itoa(id)
				} else {
					filters += ", " + strconv.Itoa(id)
				}
			}
			filters += ")"
		}
	}

	if f.Total != "" {
		totalFilter := strings.Split(f.Total, ",")

		if len(totalFilter) >= 2 {
			appliedFilter := ""
			columnName := ""

			if f.WorkFlowTemplate.AttachedTo == AttachedToBucket {
				columnName = "CAST(workflow_buckets.bucket_balance AS DECIMAL(10, 2))"
			} else {
				columnName = "CAST(COALESCE(balances.total, 0) AS DECIMAL(10, 2))"
			}

			switch totalFilter[0] {
			case "greater_than":
				appliedFilter = fmt.Sprintf("%s > %s", columnName, misc.SanitizeInput(totalFilter[1]))
			case "less_than":
				appliedFilter = fmt.Sprintf("%s < %s", columnName, misc.SanitizeInput(totalFilter[1]))
			case "between":
				if len(totalFilter) >= 3 {
					appliedFilter = fmt.Sprintf("%s BETWEEN %s AND %s", columnName, misc.SanitizeInput(totalFilter[1]), misc.SanitizeInput(totalFilter[2]))
				}
			case "not_equal":
				appliedFilter = fmt.Sprintf("%s != %s", columnName, misc.SanitizeInput(totalFilter[1]))
			case "equal":
				appliedFilter = fmt.Sprintf("%s = %s", columnName, misc.SanitizeInput(totalFilter[1]))
			}

			if appliedFilter != "" {
				filters += " AND (" + appliedFilter + ")"
			}
		}

	}

	return filters
}

func cleanArrayString(input string) []string {
	cleanString := strings.Replace(input, "[", "", -1)
	cleanString = strings.Replace(cleanString, "]", "", -1)
	cleanString = strings.Replace(cleanString, "\"", "", -1)
	cleanString = misc.SanitizeInput(cleanString)
	pieces := strings.Split(cleanString, ",")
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

type FacilityCompact struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

var bucketColumns = []string{
	"total",
}

func getAmountColumnFromParameter(param string) string {
	re := regexp.MustCompile(`(_greater_than|_between|_less_than|_equal|_not_equal).*`)
	columnPrefix := re.ReplaceAllString(param, "")

	for _, column := range bucketColumns {
		if columnPrefix == column {
			return columnPrefix
		}
	}
	return ""
}

func buildSQLQuery(filters map[string]interface{}) string {
	query := ""
	var conditions []string

	for key, filter := range filters {
		columnName := getAmountColumnFromParameter(key)

		if filterString, ok := filter.(string); ok {

			if columnName != "" {
				searchString := strings.Split(filterString, ",")

				column := fmt.Sprintf("balances.%s", columnName)
				var value string
				if !strings.Contains(searchString[0], ".") {
					value = fmt.Sprintf("FLOOR(%s)", column)
				} else {
					value = column
				}

				if strings.HasSuffix(key, "_greater_than") {
					conditions = append(conditions, fmt.Sprintf("%s > %s", column, searchString[0]))
				} else if strings.HasSuffix(key, "_less_than") {
					conditions = append(conditions, fmt.Sprintf("%s < %s", column, searchString[0]))
				} else if strings.HasSuffix(key, "_between") {
					if len(searchString) == 2 {
						conditions = append(conditions, fmt.Sprintf("%s BETWEEN %s AND %s", column, searchString[0], searchString[1]))
					}
				} else if strings.HasSuffix(key, "_not_equal") {
					conditions = append(conditions, fmt.Sprintf("%s != %s", value, searchString[0]))
				} else if strings.HasSuffix(key, "_equal") {
					conditions = append(conditions, fmt.Sprintf("%s = %s", value, searchString[0]))
				}
			}
		}
	}
	query += strings.Join(conditions, " AND ")

	if len(conditions) > 0 {
		query = " AND (" + query + ")"
	}
	return query
}

func cleanAndFilter(value string) []string {
	value = strings.TrimSpace(value)

	re := regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	value = re.ReplaceAllString(value, " ")

	words := strings.Fields(value)

	return words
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
				orderBy += "CAST(workflow_buckets.bucket_balance AS DECIMAL(10, 2))" + " " + orderByTotal[1] + ","
			} else {
				orderBy += "CAST(balances.total AS DECIMAL(10, 2))" + " " + orderByTotal[1] + ","
			}
		}
	}

	if f.WorkFlowTemplate.AttachedTo == "Bucket" {

		if f.OrderByWorkflowBucket != "" {
			orderByWorkflowBucket := cleanArrayString(f.OrderByWorkflowBucket)

			if len(orderByWorkflowBucket) > 1 {
				orderBy += "workflow_buckets.bucket_name_current" + " " + orderByWorkflowBucket[1] + ","
			} else {
				orderBy += "workflow_buckets.bucket_name_current ASC,"
			}
		}

		if f.OrderByBucketDate != "" {
			orderByBucketDate := cleanArrayString(f.OrderByBucketDate)

			if len(orderByBucketDate) > 1 {
				orderBy += "bucket_date" + " " + orderByBucketDate[1] + ","
			} else {
				orderBy += "bucket_date ASC,"
			}
		}
	}

	orderBy += `
		workflow_due_date ASC,
		total DESC,
		residents.last_name ASC
	`

	return orderBy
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

func filterByTasksStatuses(db *sql.DB, tasks []map[string]interface{}, companyId string, workflowTemplateId string, workflowName string) []int {
	var workflowIds []int

	var queryParams []interface{}
	var mainQuery string
	innerJoins := ""

	for key, task := range tasks {
		order, ok := task["order"].(string)
		if !ok {
			log.Println("Skipping task order is missing")
			continue
		}

		var statuses []string
		if rawStatuses, ok := task["statuses"].([]interface{}); ok {
			for _, s := range rawStatuses {
				if str, isString := s.(string); isString {
					statuses = append(statuses, str)
				}
			}
		} else {
			statuses = []string{}
		}

		subquery := `
			SELECT workflows.id
			FROM workflows
			LEFT JOIN tasks ON tasks.workflow_id = workflows.id
			LEFT JOIN residents ON residents.id = workflows.resident_id`

		whereCondition := `
			WHERE workflows.deleted_at IS NULL 
			AND tasks.state = 1
			AND tasks.order = ?`

		queryParams = append(queryParams, order)

		// Add statuses condition only if `statuses` is not empty
		if len(statuses) > 0 {
			statusPlaceholders := strings.Repeat("?,", len(statuses)-1) + "?"
			whereCondition += " AND tasks.status IN (" + statusPlaceholders + ")"
			for _, status := range statuses {
				queryParams = append(queryParams, status)
			}
		} else {
			whereCondition += " AND 0 = 1 " // Skip this task if statuses are empty
		}

		whereCondition += " AND residents.company_id = ?"
		queryParams = append(queryParams, companyId)

		if workflowName != "" {
			whereCondition += " AND workflows.name = ?"
			queryParams = append(queryParams, workflowName)
		}

		// Handle deleted_status
		if deletedStatus, ok := task["deleted_status"].(bool); ok && deletedStatus {
			deletedTasksQuery := `
				SELECT workflows.id
				FROM workflows
				LEFT JOIN tasks ON tasks.workflow_id = workflows.id
				WHERE workflows.deleted_at IS NULL
				AND tasks.state = 1
				AND workflows.workflow_template_id = ?
				AND tasks.order = ?
				AND workflows.deleted_at IS NULL
				AND tasks.deleted_at IS NOT NULL`

			deletedTasks := fetchWorkflowIdsQuery(db, deletedTasksQuery, workflowTemplateId, order)
			workflowIds = append(workflowIds, deletedTasks...)
		}

		// Handle not_triggered_status
		if notTriggeredStatus, ok := task["not_triggered_status"].(bool); ok && notTriggeredStatus {
			notTriggeredTasksQuery := `
				SELECT workflows.id
				FROM workflows
				LEFT JOIN tasks ON tasks.workflow_id = workflows.id
				WHERE workflows.deleted_at IS NULL
				AND workflows.workflow_template_id = ?
				AND workflows.deleted_at IS NULL
				AND NOT EXISTS (
					SELECT 1 FROM tasks 
					WHERE tasks.workflow_id = workflows.id 
					AND tasks.order = ?
					AND tasks.state = 1 )`

			notTriggeredTasks := fetchWorkflowIdsQuery(db, notTriggeredTasksQuery, workflowTemplateId, order)
			workflowIds = append(workflowIds, notTriggeredTasks...)
		}

		if key == 0 {
			//adding the INNER join string so that it can be replaced in the main query
			mainQuery = subquery + " ----INNER---- " + whereCondition
		} else {
			innerJoins += " INNER JOIN (" + subquery + whereCondition + ") AS q" + fmt.Sprint(key) + " ON q" + fmt.Sprint(key) + ".id = workflows.id "
		}
	}

	mainQuery = strings.ReplaceAll(mainQuery, "----INNER----", innerJoins)
	ids := fetchWorkflowIdsQuery(db, mainQuery, queryParams...)
	workflowIds = append(workflowIds, ids...)
	return unique(workflowIds)
}

func fetchWorkflowIdsQuery(db *sql.DB, query string, args ...interface{}) []int {
	rows, err := db.Query(query, args...)
	if err != nil {
		log.Println("Query Execution Error:", err)
		return nil
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
