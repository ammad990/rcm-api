package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

type Filters struct {
	misc.RootFilters

	AllFacilities []bool `json:"all_facilities,omitempty"`
	BalanceID     int    `json:"balance_id,omitempty"`

	Facilities []string `json:"facilities,omitempty"`
	Resident   string   `json:"resident,omitempty"`

	Payers     []string `json:"payers,omitempty"`
	PayerTypes []string `json:"payer_types,omitempty"`

	DischargeDateIn []string `json:"discharge_date_in,omitempty"`
	AdmitDateIn     []string `json:"admit_date_in,omitempty"`

	AdmitDate     string `json:"admit_date,omitempty"`
	DischargeDate string `json:"discharge_date,omitempty"`

	Admit     string `json:"admit,omitempty"`
	Discharge string `json:"discharge,omitempty"`

	InsuranceCompanies []string `json:"insurance_companies,omitempty"`

	BucketColor  map[string]string `json:"bucket_color,omitempty"`
	CustomFilter []FilterItem      `json:"custom_filter,omitempty"`
	Search       string            `json:"search,omitempty"`

	Extras map[string]interface{} `json:"-"`

	SortingID string `json:"sorting_id,omitempty"`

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

	NotesDate string `json:"notes_date,omitempty"`

	Timezone string `json:"timezone,omitempty"`
	VisibleColumnsOrdered string `json:"visible_columns_ordered,omitempty"`
}

type FacilityCompact struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type BucketColor struct {
	Total          string `json:"total,omitempty"`
	Current        string `json:"current,omitempty"`
	Bucket30       string `json:"bucket_30,omitempty"`
	Bucket60       string `json:"bucket_60,omitempty"`
	Bucket90       string `json:"bucket_90,omitempty"`
	Bucket120      string `json:"bucket_120,omitempty"`
	Bucket150      string `json:"bucket_150,omitempty"`
	Bucket180      string `json:"bucket_180,omitempty"`
	Bucket210      string `json:"bucket_210,omitempty"`
	Bucket240      string `json:"bucket_240,omitempty"`
	Bucket270      string `json:"bucket_270,omitempty"`
	Bucket300      string `json:"bucket_300,omitempty"`
	Bucket330      string `json:"bucket_330,omitempty"`
	Bucket360      string `json:"bucket_360,omitempty"`
	Bucket390      string `json:"bucket_390,omitempty"`
	Bucket420      string `json:"bucket_420,omitempty"`
	Bucket450      string `json:"bucket_450,omitempty"`
	Bucket480      string `json:"bucket_480,omitempty"`
	Bucket510      string `json:"bucket_510,omitempty"`
	Bucket540      string `json:"bucket_540,omitempty"`
	Bucket570      string `json:"bucket_570,omitempty"`
	Bucket600      string `json:"bucket_600,omitempty"`
	Bucket630      string `json:"bucket_630,omitempty"`
	Bucket660      string `json:"bucket_660,omitempty"`
	Bucket690      string `json:"bucket_690,omitempty"`
	BucketSubTotal string `json:"bucket_subTotal,omitempty"`
}

type OrderBy struct {
	Column string `json:"column,omitempty"`
	Order  string `json:"order,omitempty"`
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

	if _, ok := dataRelayCompanies[externalID]; ok {
		return true
	}

	return false
}

func (f *Filters) GetVisibleColumnsOrdered() []string {
	if f.VisibleColumnsOrdered == "" {
		misc.LogError("VisibleColumnsOrdered is empty", map[string]interface{}{
			"VisibleColumnsOrdered": f.VisibleColumnsOrdered,
		})
		return nil
	}
	cols := strings.Split(f.VisibleColumnsOrdered, ",")
	return cols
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

func getFacilitiesByIds(db *sql.DB, ids []int) []FacilityCompact {
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")

	query := fmt.Sprintf(`
		SELECT 
			id,
			name,
			code
		FROM
			facilities
		WHERE id IN (%s);
	`, placeholders)

	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Printf("failed to execute query: %v", err)
		return []FacilityCompact{}
	}

	defer rows.Close()

	facilities := []FacilityCompact{}

	for rows.Next() {
		var facility FacilityCompact
		err := rows.Scan(
			&facility.ID,
			&facility.Name,
			&facility.Code,
		)
		if err != nil {
			misc.LogError(
				"Failed to scan row for the facilities query",
				map[string]interface{}{
					"error": err,
				},
			)
		}
		facilities = append(facilities, facility)
	}

	return facilities
}

func generateFacilitiesString(facilities []string, db *sql.DB) string {
	facilitiesString := "all"

	if len(facilities) > 0 {
		facilityIDs := make([]int, len(facilities))
		for i, idStr := range facilities {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				log.Printf("Error converting facility ID to int: %v", err)
				continue
			}
			facilityIDs[i] = id
		}
		facilities := getFacilitiesByIds(db, facilityIDs)
		facilitiesString = ""

		for i, facility := range facilities {
			if i == 0 {
				facilitiesString += facility.Name + " (" + facility.Code + ")"
			} else {
				facilitiesString += ", " + facility.Name + " (" + facility.Code + ")"
			}
		}
	}
	return facilitiesString
}

var otherColumns = []string{
	"residents.discharged_date",
	"residents.admit",
	"insurance_co",
	"payer_types.name",
	"payers.desc",
	"residents.last_name",
	"residents.first_name",
	"residents.resident_id",
	"facility_id",
	"facilities.name",
}

var bucketColumns = []string{
	"total",
	"current",
	"bucket_30",
	"bucket_60",
	"bucket_90",
	"bucket_120",
	"bucket_150",
	"bucket_180",
	"bucket_210",
	"bucket_240",
	"bucket_270",
	"bucket_300",
	"bucket_330",
	"bucket_360",
	"bucket_390",
	"bucket_420",
	"bucket_450",
	"bucket_480",
	"bucket_510",
	"bucket_540",
	"bucket_570",
	"bucket_600",
	"bucket_630",
	"bucket_660",
	"bucket_690",
	"bucket_subTotal",
}

func getBucketColumnOrder(order OrderBy) string {
	if strings.Contains(order.Column, "sub") {
		return order.Column + " " + order.Order
	} else {
		return "balances." + order.Column + " " + order.Order
	}
}

func (f *Filters) getBucketDetailJoin() string {
	bucketJoin := ""

	if f.BucketColor != nil || f.CustomFilter != nil {
		bucketJoin += " LEFT JOIN bucket_details ON bucket_details.balance_id = balances.id"
	}

	return bucketJoin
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

	if _, ok := filters["workflow_filter"]; ok {
		buckets := ""
		template_ids := ""
		workflowFilter := filters["workflow_filter"].(map[string]interface{})
		for key, value := range workflowFilter {
			if key == "total" {
				query = fmt.Sprintf(`
				    AND EXISTS (
						SELECT
							1
						FROM
							workflows
						WHERE
						balances.id = workflows.balance_id
						AND workflow_template_id = %s
						AND workflows.deleted_at IS NULL
					)
				`, value)
				continue
			}
			if misc.Contains(bucketColumns, key) {
				if buckets == "" {
					buckets = fmt.Sprintf("'%s'", key)
				} else {
					buckets += fmt.Sprintf(",'%s'", key)
				}

				if template_ids == "" {
					template_ids = fmt.Sprintf("%s", value)
				} else {
					template_ids += fmt.Sprintf(",%s", value)
				}
			}
		}
		if buckets != "" && template_ids != "" {
			query += fmt.Sprintf(`
			    AND balances.id IN (
					SELECT DISTINCT wb.balance_id
						FROM workflow_buckets wb
					INNER JOIN workflows w ON wb.id = w.bucket_id
						WHERE wb.bucket_name_current IN (%s)
					AND w.workflow_template_id IN (%s)
					AND w.deleted_at IS NULL
			)
		`, buckets, template_ids)
		}
	}

	return query
}

func getColorBucketBalanceIDs(
	db *sql.DB,
	companyId string,
	colorFilters []ColorFilter,
) map[string]string {
	colorConditions := ""
	bucketColorBalanceIDs := make(map[string]string)
	for i := range colorFilters {
		hashedColor := ""

		if !strings.HasPrefix(colorFilters[i].Color, "#") {
			hashedColor = fmt.Sprintf("#%s", colorFilters[i].Color)
		} else {
			hashedColor = colorFilters[i].Color
		}

		colorConditions += fmt.Sprintf(`( (bd.color = '%s' OR bd.color = '%s') AND  bd.bucket_name_current = '%s' )`, hashedColor, colorFilters[i].Color, colorFilters[i].BucketNameCurrent)
		if i != len(colorFilters)-1 {
			colorConditions += " OR "
		}
	}

	detailsQuery := fmt.Sprintf(`
	SELECT
		GROUP_CONCAT(DISTINCT bd.balance_id) AS balance_id,
		CONCAT(bd.bucket_name_current, '-' ,bd.color) AS bucket_color
	FROM
		bucket_details AS bd
		INNER JOIN balances AS b ON bd.balance_id = b.id
	WHERE
		bd.color IS NOT NULL
		AND bd.color != ''
		AND b.company_id = %s
		AND (
			%s
		)
		GROUP BY bucket_color;
	`, companyId, colorConditions)

	rows, err := db.Query(detailsQuery)
	if err != nil {
		log.Printf("failed to execute query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var balanceIDs string
		var bucketColor sql.NullString

		if err := rows.Scan(
			&balanceIDs,
			&bucketColor,
		); err != nil {
			log.Printf("failed to scan row: %v", err)
		}

		if bucketColor.Valid {
			bucketColorBalanceIDs[bucketColor.String] = balanceIDs
		}
	}

	return bucketColorBalanceIDs
}

func cleanAndFilter(value string) []string {
	value = strings.TrimSpace(value)

	re := regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	value = re.ReplaceAllString(value, " ")

	words := strings.Fields(value)

	return words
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

	isNotColorColumns := f.getIsNotColoredColumns(f.CustomFilter)
	f.BucketColorBalanceIDs = make(map[string]string)

	if len(isNotColorColumns) > 0 {
		f.BucketColorBalanceIDs = getColorBucketBalanceIDs(db, companyId, isNotColorColumns)
	}

	filters += misc.GetUserRolesQuery(db, userID, companyId)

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

	if f.Search != "" {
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

	if len(f.InsuranceCompanies) > 0 {
		hasInsuranceCompany := false
		for _, insuranceCompany := range f.InsuranceCompanies {
			if insuranceCompany == "has_insurance_company" {
				hasInsuranceCompany = true
				break
			}
		}

		if !hasInsuranceCompany {
			filters += " AND ("
			insuranceFilter := ""

			for i, insuranceCompany := range f.InsuranceCompanies {
				if insuranceCompany == "" || insuranceCompany == "null" {
					continue
				}

				if i == 0 {
					insuranceFilter += "`balances`.`insurance_company_id` in ('" + insuranceCompany + "'"
				} else {
					insuranceFilter += ", '" + insuranceCompany + "'"
				}
			}

			if insuranceFilter != "" {
				insuranceFilter += ")"
				filters += insuranceFilter
			}

			for _, insuranceCompany := range f.InsuranceCompanies {
				if insuranceCompany == "null" {
					filters += " OR `balances`.`insurance_company_id` IS NULL"
					break
				}
			}

			filters += ")"
		}
	}

	if f.Extras != nil {
		filters += buildSQLQuery(f.Extras)
	}

	if f.AdmitDate != "" {
		admitDate := strings.Split(f.AdmitDate, ",")
		if admitDate[0] == "less_than" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) <= '" + admitDate[1] + "'"
		}

		if admitDate[0] == "greater_than" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) >= '" + admitDate[1] + "'"
		}

		if admitDate[0] == "between" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) between '" + admitDate[1] + "'  AND  '" + admitDate[2] + "'"
		}
	}

	if f.Admit != "" {
		admit := strings.Split(f.Admit, ",")
		if admit[0] == "less_than" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) <= '" + admit[1] + "'"
		}
		if admit[0] == "greater_than" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) >= '" + admit[1] + "'"
		}
		if admit[0] == "between" {
			filters += "  AND  date(STR_TO_DATE(residents.admit, '%Y-%m-%d')) between '" + admit[1] + "'  AND  '" + admit[2] + "'"
		}
	}

	if f.DischargeDate != "" {
		dischargeDate := strings.Split(f.DischargeDate, ",")
		if dischargeDate[0] == "less_than" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') <= '" + dischargeDate[1] + "'"
		}

		if dischargeDate[0] == "greater_than" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') >= '" + dischargeDate[1] + "'"
		}

		if dischargeDate[0] == "between" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') between '" + dischargeDate[1] + "'  AND  '" + dischargeDate[2] + "'"
		}
	}

	if f.Discharge != "" {
		discharge := strings.Split(f.Discharge, ",")
		if discharge[0] == "less_than" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') <= '" + discharge[1] + "'"
		}
		if discharge[0] == "greater_than" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') >= '" + discharge[1] + "'"
		}
		if discharge[0] == "between" {
			filters += "  AND  STR_TO_DATE(residents.discharged_date, '%Y-%m-%d') between '" + discharge[1] + "'  AND  '" + discharge[2] + "'"
		}
	}

	if len(f.DischargeDateIn) > 0 {
		filters += misc.DateInWithNullFilter("residents.discharged_date", f.DischargeDateIn)
	}

	if len(f.AdmitDateIn) > 0 {
		filters += misc.DateInWithNullFilter("residents.admit", f.AdmitDateIn)
	}

	if f.CustomFilter != nil && len(f.CustomFilter) > 0 {
		filters += " AND (" + f.buildCustomFilters(f.CustomFilter, "AND") + ")"
	}

	if f.BucketColor != nil {
		colorFilters := []ColorFilter{}

		for bucketName, color := range f.BucketColor {
			colorFilters = append(colorFilters, ColorFilter{
				BucketNameCurrent: bucketName,
				Color:             color,
			})
		}

		colorBucketBalanceIds := getColorBucketBalanceIDs(db, companyId, colorFilters)

		balanceIds := ""

		for _, balanceIDs := range colorBucketBalanceIds {
			if balanceIds == "" {
				balanceIds = balanceIDs
			} else {
				balanceIds += ", " + balanceIDs
			}
		}
		if balanceIds != "" {
			filters += " AND balances.id IN ( " + balanceIds + " )"
		}
	}

	return filters
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func defaultSort(company_id string, sorting_id string, db *sql.DB) string {
	code := "4"

	if sorting_id != "" {
		settingQuery := fmt.Sprintf("SELECT code FROM settings WHERE settings.id = %s LIMIT 1;", sorting_id)
		db.QueryRow(settingQuery).Scan(&code)

	} else {
		settingQuery := fmt.Sprintf(` SELECT code from settings where ( category_name = 'ar-aging-sorting'  AND  state = 1  AND  company_id = %s ) limit 1; `, company_id)
		db.QueryRow(settingQuery).Scan(&code)
	}

	return code
}

func (f *Filters) GetOrderBy(
	db *sql.DB,
	companyId string,
) string {
	sortCode := defaultSort(companyId, f.SortingID, db)
	payerTypesOrder := getPayerTypesSorting(f)
	defaultTotalOrder := "balances.total DESC"
	OrderByPayerTypePayerNameResidentName := `
		payer_type_name ASC,
		payers.desc ASC,
		residents.last_name ASC
	`
	orderBy := ""

	for i, order := range f.OrderBy {
		if contains(otherColumns, order.Column) {
			if i == 0 {
				orderBy += order.Column + " " + order.Order
			} else {
				orderBy += ", " + order.Column + " " + order.Order
			}
		}
		if contains(bucketColumns, order.Column) {
			if i == 0 {
				orderBy += getBucketColumnOrder(order)
			} else {
				orderBy += ", " + getBucketColumnOrder(order)
			}
		}
	}

	if sortCode == "5" {
		if (payerTypesOrder == "") && (orderBy == "") {
			return OrderByPayerTypePayerNameResidentName
		}

		if payerTypesOrder == "" && orderBy != "" {
			return orderBy + ", " + OrderByPayerTypePayerNameResidentName
		}

		if payerTypesOrder+orderBy == "" {
			return OrderByPayerTypePayerNameResidentName
		}

		return payerTypesOrder + orderBy + ", " + OrderByPayerTypePayerNameResidentName
	} else {
		if orderBy == "" {
			if payerTypesOrder == "" {
				return defaultTotalOrder
			}
			return defaultTotalOrder + "," + payerTypesOrder
		} else {
			if payerTypesOrder == "" {
				return orderBy
			}
			return orderBy + ", " + payerTypesOrder
		}
	}
}

func getPayerTypesSorting(filters *Filters) string {
	payerTypes := filters.PayerTypes
	payerTypesSorting := ""

	for _, payerType := range filters.OrderBy {
		if payerType.Column == "payer_types.name" {
			for i, payerType := range payerTypes {
				if i == 0 {
					payerTypesSorting += "FIELD(payer_types.id, " + payerType
				} else {
					payerTypesSorting += ", " + payerType
				}
			}
			if payerTypesSorting != "" {
				payerTypesSorting += ") DESC"
			}
		}
	}
	return payerTypesSorting
}

type FilterItem struct {
	Type      string       `json:"type"`
	Condition string       `json:"condition"`
	Column    string       `json:"column,omitempty"`
	Value     interface{}  `json:"value,omitempty"`
	Items     []FilterItem `json:"items,omitempty"`
}

type ColorFilter struct {
	BucketNameCurrent string `json:"bucket_name_current"`
	Color             string `json:"color"`
}

func (filter *Filters) getIsNotColoredColumns(filterItems []FilterItem) []ColorFilter {
	conditions := []ColorFilter{}

	for _, item := range filterItems {
		if item.Type == "filter" && (item.Condition == "color_is_not" && item.Value != "#ffffff") {
			conditions = append(conditions, ColorFilter{
				BucketNameCurrent: item.Column,
				Color:             item.Value.(string),
			})
		}
		if item.Type == "group" {
			conditions = append(conditions, filter.getIsNotColoredColumns(item.Items)...)
		}
	}

	return conditions
}

func (filter *Filters) buildCustomFilters(items []FilterItem, groupCondition string) string {
	var sqlParts []string

	for _, item := range items {
		switch item.Type {
		case "group":
			nestedGroupCondition := "AND"
			if strings.ToLower(item.Condition) == "or" {
				nestedGroupCondition = "OR"
			}
			nestedSql := filter.buildCustomFilters(item.Items, nestedGroupCondition)
			sqlParts = append(sqlParts, fmt.Sprintf("(%s)", nestedSql))
		case "filter":
			if item.Column != "" {
				sqlParts = append(sqlParts, filter.buildFilterCondition(item))
			}
		}
	}

	return strings.Join(sqlParts, fmt.Sprintf(" %s ", groupCondition))
}

func (filter *Filters) buildFilterCondition(item FilterItem) string {
	column := item.Column
	if column == "payer_id" {
		column = "payers.id"
	}

	value := fmt.Sprintf("%v", item.Value)

	if column == "residents.admit" || column == "residents.discharged_date" {
		var dates []string

		if v, ok := item.Value.([]interface{}); ok {
			for _, val := range v {
				if strVal, ok := val.(string); ok {
					dates = append(dates, strVal)
				} else {
					dates = append(dates, fmt.Sprintf("%v", val))
				}
			}
		}

		var from, to string
		if len(dates) > 0 && dates[0] != "" {
			if t, err := time.Parse("01/02/2006", dates[0]); err == nil {
				from = t.Format("2006-01-02")
			}
		}
		if len(dates) > 1 && dates[1] != "" {
			if t, err := time.Parse("01/02/2006", dates[1]); err == nil {
				to = t.Format("2006-01-02")
			}
		}
		if from != "" && to != "" {
			value = fmt.Sprintf("%s,%s", from, to)
		} else if from != "" {
			value = fmt.Sprintf("'%s'", from)
		}
		column = fmt.Sprintf("STR_TO_DATE(%s, '%%Y-%%m-%%d')", column)
	} else {
		if v, ok := item.Value.([]interface{}); ok {
			value = strings.Trim(strings.Replace(fmt.Sprint(v), " ", ",", -1), "[]")
		}
	}

	switch item.Condition {
	case "in":
		return filter.buildInCondition(column, value)
	case "is_one_of":
		return filter.buildInCondition(column, value)
	case "between":
		return filter.buildBetweenCondition(column, value)
	case "contains":
		return filter.buildContainsCondition(column, value)
	case "less_than":
		return fmt.Sprintf("%s < %s", column, value)
	case "greater_than":
		return fmt.Sprintf("%s > %s", column, value)
	case "equals":
		return fmt.Sprintf("%s = %s", column, value)
	case "does_not_equal":
		return fmt.Sprintf("%s != %s", column, value)
	case "color_is":
		return filter.buildColorIsCondition(column, value)
	case "color_is_not":
		return filter.buildColorIsNotCondition(column, value)
	case "by_bucket_workflow":
		return filter.buildBucketWorkflowCondition(column, value)
	default:
		return ""
	}
}

func (filter *Filters) buildInCondition(column, value string) string {
	values := strings.Split(value, ",")
	for i, v := range values {
		values[i] = fmt.Sprintf("'%s'", strings.TrimSpace(v))
	}
	return fmt.Sprintf("%s IN (%s)", column, strings.Join(values, ","))
}

func (filter *Filters) buildBetweenCondition(column, value string) string {
	values := strings.Split(value, ",")
	if len(values) != 2 {
		log.Fatalf("Invalid between condition value: %s", value)
	}
	return fmt.Sprintf("%s BETWEEN '%s' AND '%s'", column, strings.TrimSpace(values[0]), strings.TrimSpace(values[1]))
}

func (filter *Filters) buildContainsCondition(column, value string) string {
	if column == "residents.first_name" {
		return fmt.Sprintf(
			"(CONCAT(residents.first_name,' ', residents.last_name, ' ', residents.resident_id) LIKE '%%%s%%' OR CONCAT(residents.last_name,' ', residents.first_name, ' ', residents.resident_id) LIKE '%%%s%%')",
			value, value,
		)
	}
	if column == "payers.id" {
		return fmt.Sprintf("payers.desc LIKE BINARY '%%%s%%'", value)
	}

	return fmt.Sprintf("%s LIKE '%%%s%%'", column, value)
}

func (filter *Filters) buildColorIsCondition(column, value string) string {
	var query string

	if value == "#ffffff" {
		query = fmt.Sprintf(`
				(
					bucket_details.id IS NULL 
					OR bucket_details.color in ('#ffffff', '#fff', '#fffff')
				 	OR bucket_details.color IS NULL
				)
                AND (
					bucket_details.bucket_name_current = '%s' 
					OR bucket_details.id IS NULL
				)
			`, column)
	} else {
		if !strings.HasPrefix(value, "#") {
			value = "#" + value
		}

		query = fmt.Sprintf(`bucket_details.color = '%s' and bucket_details.bucket_name_current = '%s'`, value, column)
	}

	return query
}

func (filter *Filters) buildColorIsNotCondition(column, value string) string {
	var query string

	if value == "#ffffff" {
		query = fmt.Sprintf(`bucket_details.color not in ('#ffffff', '#fff', '#fffff') AND bucket_details.bucket_name_current = '%s'`, column)
	} else {
		if exists, ok := filter.BucketColorBalanceIDs[fmt.Sprintf("%s-%s", column, value)]; ok && exists != "" {
			return fmt.Sprintf("balances.id NOT IN (%s)", exists)
		} else {
			return "1=1"
		}
	}

	return query
}

func (filter *Filters) buildBucketWorkflowCondition(column, value string) string {
	return fmt.Sprintf(
		`EXISTS (
			SELECT 1 
			FROM workflow_buckets 
				WHERE balances.id = workflow_buckets.balance_id 
			AND bucket_name_current = '%s' 
			AND EXISTS (
				SELECT 1 
					FROM workflows 
				WHERE 
					workflow_buckets.id = workflows.bucket_id 
					AND workflow_template_id = '%s' 
					AND workflows.deleted_at IS NULL
			)
		)`, column, value)
}
