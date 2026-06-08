package taskInbox

import (
	"fmt"
)

func getModifiedQuery(
	companyId string,
	filterSQL string,
	residentBalanceFiltersSQL string,
	orderBySQL string,
	limit int,
	offset int,
) string {
	const ANY_FACILITY = -1

	baseQuery :=
		fmt.Sprintf(`
		WITH resident_balances AS (
			SELECT
				MAX(b.id) AS id,
				b.resident_id,
				SUM(b.total) AS total,
				SUM(b.current) AS current,
				SUM(b.bucket_30) AS bucket_30,
				SUM(b.bucket_60) AS bucket_60,
				SUM(b.bucket_90) AS bucket_90,
				SUM(b.bucket_120) AS bucket_120,
				SUM(b.bucket_150) AS bucket_150,
				SUM(b.bucket_180) AS bucket_180,
				SUM(b.bucket_210) AS bucket_210,
				SUM(b.bucket_240) AS bucket_240,
				SUM(b.bucket_270) AS bucket_270,
				SUM(b.bucket_300) AS bucket_300,
				SUM(b.bucket_330) AS bucket_330,
				SUM(b.bucket_360) AS bucket_360,
				SUM(b.bucket_390) AS bucket_390,
				SUM(b.bucket_420) AS bucket_420,
				SUM(b.bucket_450) AS bucket_450,
				SUM(b.bucket_480) AS bucket_480,
				SUM(b.bucket_510) AS bucket_510,
				SUM(b.bucket_540) AS bucket_540,
				SUM(b.bucket_570) AS bucket_570,
				SUM(b.bucket_600) AS bucket_600,
				SUM(b.bucket_630) AS bucket_630,
				SUM(b.bucket_660) AS bucket_660,
				SUM(b.bucket_690) AS bucket_690
			FROM balances as b
			JOIN payers ON b.payer_id = payers.id
			WHERE b.deleted_at IS NULL AND b.company_id = %s
			%s
			GROUP BY resident_id
		)
		SELECT 
			tasks.id AS task_id,
			COALESCE(tasks.name, '') AS task_name,
			COALESCE(tasks.description, '') AS task_description,

			COALESCE(IF(tasks.association_label = 'Resident', 'Patient', tasks.association_label), '') AS task_association_label,
			
			COALESCE(tasks.status, '') AS task_status,
			COALESCE(UPPER(task_statuses.name), '') AS task_status_name,
			COALESCE(task_statuses.color, '') AS task_status_color,
			tasks.due_date AS task_due_date,
			tasks.created_at AS task_create_date,

			COALESCE(owners.id, 0) AS owner_id,
			COALESCE(owners.first_name, '') AS owner_first_name,
			COALESCE(owners.last_name, '') AS owner_last_name,

			COALESCE(workflows.name, '') AS workflow_name,
			COALESCE(workflows.description, '') AS workflow_description,
	
			COALESCE(residents.id, 0) AS resident_id,
			COALESCE(residents.first_name, '') AS resident_first_name,
			COALESCE(residents.last_name, '') AS resident_last_name,
			COALESCE(residents.resident_id, '') AS import_resident_id,
			residents.birth_date AS resident_birth_date,
			residents.discharged_date AS resident_discharged_date,
			STR_TO_DATE(residents.admit, '%%Y-%%m-%%d %%H:%%i') AS resident_admit,
			COALESCE(residents.medicaid_id, '') AS medicaid_id,
			COALESCE(residents.medicare_beneficiary_id, '') AS medicare_beneficiary_id,
			
			COALESCE(facilities.name, '') AS facility_name,

			IFNULL(COALESCE(balances.id, rb.id), 0) AS balance_id,
			COALESCE(balances.total, rb.total) AS balance_total,
			COALESCE(balances.current, rb.current) AS balance_current,
			COALESCE(balances.bucket_30, rb.bucket_30) AS balance_bucket_30,
			COALESCE(balances.bucket_60, rb.bucket_60) AS balance_bucket_60,
			COALESCE(balances.bucket_90, rb.bucket_90) AS balance_bucket_90,
			COALESCE(balances.bucket_120, rb.bucket_120) AS balance_bucket_120,
			COALESCE(balances.bucket_150, rb.bucket_150) AS balance_bucket_150,
			COALESCE(balances.bucket_180, rb.bucket_180) AS balance_bucket_180,
			COALESCE(balances.bucket_210, rb.bucket_210) AS balance_bucket_210,
			COALESCE(balances.bucket_240, rb.bucket_240) AS balance_bucket_240,
			COALESCE(balances.bucket_270, rb.bucket_270) AS balance_bucket_270,
			COALESCE(balances.bucket_300, rb.bucket_300) AS balance_bucket_300,
			COALESCE(balances.bucket_330, rb.bucket_330) AS balance_bucket_330,
			COALESCE(balances.bucket_360, rb.bucket_360) AS balance_bucket_360,
			COALESCE(balances.bucket_390, rb.bucket_390) AS balance_bucket_390,
			COALESCE(balances.bucket_420, rb.bucket_420) AS balance_bucket_420,
			COALESCE(balances.bucket_450, rb.bucket_450) AS balance_bucket_450,
			COALESCE(balances.bucket_480, rb.bucket_480) AS balance_bucket_480,
			COALESCE(balances.bucket_510, rb.bucket_510) AS balance_bucket_510,
			COALESCE(balances.bucket_540, rb.bucket_540) AS balance_bucket_540,
			COALESCE(balances.bucket_570, rb.bucket_570) AS balance_bucket_570,
			COALESCE(balances.bucket_600, rb.bucket_600) AS balance_bucket_600,
			COALESCE(balances.bucket_630, rb.bucket_630) AS balance_bucket_630,
			COALESCE(balances.bucket_660, rb.bucket_660) AS balance_bucket_660,
			COALESCE(balances.bucket_690, rb.bucket_690) AS balance_bucket_690
		FROM tasks
			LEFT JOIN task_statuses ON tasks.status = task_statuses.code
			LEFT JOIN users AS owners ON tasks.owner_id = owners.id
			LEFT JOIN users AS creators ON tasks.user_id = creators.id
			LEFT JOIN workflows ON tasks.workflow_id = workflows.id
			LEFT JOIN residents ON tasks.resident_id = residents.id
			LEFT JOIN facilities ON facilities.id = tasks.facility_id
			LEFT JOIN balances ON tasks.balance_id = balances.id
			LEFT JOIN payers ON balances.payer_id = payers.id
			LEFT JOIN payer_types ON payers.type_id = payer_types.id
			LEFT JOIN resident_balances AS rb ON rb.resident_id = residents.id
		WHERE 
			tasks.deleted_at IS NULL
			AND workflows.deleted_at IS NULL
			AND tasks.state = 1
			AND (facilities.enabled = 1 OR tasks.facility_id = %d)
			%s
		ORDER BY %s
	`, companyId, residentBalanceFiltersSQL, ANY_FACILITY, filterSQL, orderBySQL)

	baseQuery += fmt.Sprintf(" LIMIT %d", limit)
	baseQuery += fmt.Sprintf(" OFFSET %d", offset)

	baseQuery += ";\n"
	return baseQuery
}
