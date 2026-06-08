package workflows

import (
	"fmt"
	"strings"
)

func getModifiedQuery(
	orderBySQL string,
	filterSQL string,
	isBucket bool,
	havingSQL string,
) string {
	groupBySQL := ""

	columns := []string{
		`IFNULL(facilities.name, "") AS facility_name`,
		`CONCAT(IFNULL(residents.last_name, ""), ", ", IFNULL(residents.first_name, "")) AS resident_name`,
		`IFNULL(residents.resident_id, "") AS resident_import_id`,
		`IFNULL(workflows.description, "") AS workflow_description`,
		`MAX(tasks.due_date) AS workflow_due_date`,
		`IFNULL(balances.total, "0") AS balance_total`,
		`IFNULL(residents.last_name, "") AS resident_last_name`,
		`IFNULL((
			SELECT GROUP_CONCAT(tasks.id ORDER BY tasks.due_date ASC)
			FROM tasks
			WHERE tasks.workflow_id IS NULL
			AND tasks.state = 1
			AND tasks.resident_id = residents.id
			AND tasks.balance_id IS NULL
			AND tasks.deleted_at IS NULL
		), "") AS resident_task_ids`,
		`IFNULL((
			SELECT GROUP_CONCAT(tasks.id ORDER BY tasks.order ASC)
			FROM tasks
			WHERE tasks.workflow_id = workflows.id AND tasks.state = 1
		), "") AS task_ids`,
		`IFNULL(workflows.id, "") AS workflow_id`,
		`residents.id AS resident_id`,
	}

	additionalJoin := ""

	if isBucket {
		columns = append(columns, "balances.id AS balance_id")
		columns = append(columns, "workflow_buckets.bucket_name_current AS bucket_name_current")
		columns = append(columns, "workflow_buckets.bucket_balance AS balance_total")
		columns = append(columns, "workflow_buckets.created_at AS bucket_period")
		columns = append(columns, "DATE_FORMAT(COALESCE(LAST_DAY(workflow_buckets.bucket_date), ''), '%m/%d/%Y') AS bucket_date")

		additionalJoin = `
			LEFT JOIN workflow_buckets ON workflow_buckets.id = workflows.bucket_id
			LEFT JOIN balances ON workflow_buckets.balance_id = balances.id
		`

		columns = append(columns, "CONCAT(workflow_buckets.balance_id, '-', workflow_buckets.bucket_name_current) AS group_id")
	} else {
		columns = append(columns, "COALESCE(balances.total, '0') AS balance_total")
		additionalJoin = "LEFT JOIN balances ON workflows.balance_id = balances.id"
		columns = append(columns, "workflows.id AS balance_id")
	}

	if isBucket {
		groupBySQL = "workflow_buckets.balance_id, workflow_buckets.bucket_name_current"
	} else {
		groupBySQL = "workflows.id"
	}

	columns = append(columns,
		`IFNULL(payers.desc, "") AS payer_name`,
		`IFNULL(payer_types.name, "") AS payer_type`,
	)

	columnsStr := strings.Join(columns, ", ")

	query := fmt.Sprintf(`
		SELECT
			%s
		FROM
			workflows
		LEFT JOIN tasks ON workflows.id = tasks.workflow_id
		LEFT JOIN task_statuses ON tasks.status = task_statuses.code
		LEFT JOIN residents ON workflows.resident_id = residents.id
		LEFT JOIN facilities ON residents.facility_id = facilities.id
		LEFT JOIN companies ON workflows.company_id = companies.id
		LEFT JOIN staff ON workflows.staff_id = staff.id
		LEFT JOIN workflow_templates ON workflows.workflow_template_id = workflow_templates.id
		%s
		LEFT JOIN payers ON balances.payer_id = payers.id
		LEFT JOIN payer_types ON payers.type_id = payer_types.id
		WHERE
			workflows.deleted_at IS NULL
			AND balances.deleted_at IS NULL
			AND facilities.enabled = 1
			%s
		GROUP BY
			%s
			%s
		ORDER BY
		%s;`,
		columnsStr,
		additionalJoin,
		filterSQL,
		groupBySQL,
		havingSQL,
		orderBySQL,
	)

	return query
}
