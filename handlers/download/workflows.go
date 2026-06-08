package handlers

import (
	"database/sql"
	"fmt"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

func loadWorkflowNames(
	db *sql.DB,
	balancesIds string,
) (map[int]string, error) {
	balanceWorkflows := make(map[int]string)

	if balancesIds == "" {
		return balanceWorkflows, nil
	}

	query := fmt.Sprintf(`
		SELECT
			workflows.balance_id,
			ANY_VALUE(workflows.name) AS workflow_name
		FROM
			workflows
		WHERE
			workflows.balance_id IN (%s)  
			AND workflows.deleted_at IS NULL
			AND workflows.name != ''
			AND workflows.name != '-- Needs Workflow --'
		GROUP BY
			workflows.balance_id;
		`, balancesIds,
	)
	rows, err := db.Query(query)
	if err != nil {
		misc.LogError(
			"failed to execute loadWorkflowNames query",
			map[string]interface{}{
				query: query,
				"err": err,
			},
		)
		return nil, fmt.Errorf("failed to execute loadWorkflowNames query: %v", err)
	}
	defer rows.Close()

	var balanceID int
	var workFlowName sql.NullString

	for rows.Next() {
		if err := rows.Scan(
			&balanceID,
			&workFlowName,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		balanceWorkflows[balanceID] = workFlowName.String
	}

	return balanceWorkflows, nil
}
