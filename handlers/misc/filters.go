package misc

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type RootFilters struct {
	Page    string `json:"page,omitempty"`
	PerPage string `json:"per_page,omitempty"`

	OverallCounts int `json:"total,omitempty"`
	Offset        int `json:"offset,omitempty"`
	Limit         int `json:"limit,omitempty"`

	UserID    string `json:"user_id,omitempty"`
	CompanyID string `json:"company_id,omitempty"`

	Stats map[string]float64 `json:"stats,omitempty"`
}

func (f *RootFilters) SetPage() {
	const defaultLimit = 25

	f.Limit = defaultLimit
	f.Offset = 0

	if f.PerPage != "" {
		if limit, err := strconv.Atoi(f.PerPage); err == nil && limit > 0 {
			f.Limit = limit
		}
	}

	if f.Page != "" {
		if page, err := strconv.Atoi(f.Page); err == nil && page > 0 {
			f.Offset = (page - 1) * f.Limit
		}
	}
}

func DateFilter(dateStr string, column string) string {
	var date DateFromToFilter
	err := json.Unmarshal([]byte(dateStr), &date)
	if err != nil {
		log.Println("Error parsing dueDate JSON:", err)
	}

	var filters strings.Builder

	columnFilter := fmt.Sprintf(" AND date(STR_TO_DATE(%s, '%%Y-%%m-%%d')) ", column)

	switch date.Type {
	case "less_than":
		filters.WriteString(columnFilter + " <= '" + date.ValueFrom + "'")
	case "greater_than":
		filters.WriteString(columnFilter + " >= '" + date.ValueFrom + "'")
	case "between":
		filters.WriteString(columnFilter + " between '" + date.ValueFrom + "' AND '" + date.ValueTo + "'")
	}

	return filters.String()
}

func DataInFilter(column string, values []string) string {
	if len(values) == 0 {
		return ""
	}

	inQuery := strings.Join(values, "', '")
	return fmt.Sprintf(" AND %s IN ('%s') ", column, inQuery)
}

func DateInWithNullFilter(column string, values []string) string {
	if len(values) == 0 {
		return ""
	}

	column = fmt.Sprintf("DATE(%s)", column)

	var conditions []string
	var nonNullDates []string
	hasNull := false

	for _, date := range values {
		if strings.EqualFold(date, "null") || date == "" {
			hasNull = true
		} else {
			nonNullDates = append(nonNullDates, extractDate(date))
		}
	}

	if hasNull {
		conditions = append(conditions, fmt.Sprintf("%s IS NULL", column))
	}

	if len(nonNullDates) > 0 {
		conditions = append(conditions, fmt.Sprintf("%s IN ('%s')", column, strings.Join(nonNullDates, "', '")))
	}

	if len(conditions) > 0 {
		return " AND (" + strings.Join(conditions, " OR ") + ") "
	}

	return ""
}

func LikeFilter(column string, value string) string {
	return fmt.Sprintf(" AND %s LIKE '%%%s%%' ", column, value)
}

func GetUserRolesQuery(db *sql.DB, userId string, companyId string) string {
	var userRoles string
	query := ``

	db.QueryRow(`
	 		SELECT
			    GROUP_CONCAT(roles.name) AS role_user
			FROM roles
			INNER JOIN role_user ON roles.id = role_user.role_id
			WHERE role_user.user_id = ?;
	`, userId).Scan(&userRoles)

	if !strings.Contains(userRoles, "super admin") {
		query = ` AND residents.company_id = ` + companyId
	}

	if strings.Contains(userRoles, "staff") {
		var userFacilities string

		db.QueryRow(`SELECT COALESCE(GROUP_CONCAT(facility_id), '') FROM facility_user WHERE user_id = ?;`, userId).Scan(&userFacilities)

		if userFacilities != "" {
			query += ` AND facilities.id IN (` + userFacilities + `)`
		}
	}

	return query
}

func GetUserRolesQueryByTasks(db *sql.DB, userId string, companyId string) string {
	var userRoles string
	query := ``

	db.QueryRow(`
	 		SELECT
			    GROUP_CONCAT(roles.name) AS role_user
			FROM roles
			INNER JOIN role_user ON roles.id = role_user.role_id
			WHERE role_user.user_id = ?;
	`, userId).Scan(&userRoles)

	if !strings.Contains(userRoles, "super admin") {
		query = ` AND tasks.company_id = ` + companyId
	}

	if strings.Contains(userRoles, "staff") {
		var userFacilities string

		db.QueryRow(`SELECT COALESCE(GROUP_CONCAT(facility_id), '') FROM facility_user WHERE user_id = ?;`, userId).Scan(&userFacilities)

		if userFacilities != "" {
			query += ` AND facilities.id IN (` + userFacilities + `)`
		}
	}

	return query
}

func extractDate(input string) string {
	layouts := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z07:00",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, input); err == nil {
			return t.Format("2006-01-02")
		}
	}

	if parts := strings.Split(input, " "); len(parts) > 0 {
		if len(parts[0]) == 10 && strings.Count(parts[0], "-") == 2 {
			return parts[0]
		}
	}

	return input
}
