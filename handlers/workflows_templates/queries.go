package workflows_templates

import (
	"database/sql"
	"encoding/json"
	"fmt"

	misc "github.com/AR-Proactive/workflows-api/handlers/misc"
)

func loadTemplates(
	db *sql.DB,
	companyId string,
) []TaskTemplate {
	var templates []TaskTemplate
	query := `
		SELECT
			wt.id,
			wt.name as workflow_name,
			IF(wt.attached_to = 'Resident', 'Patient', wt.attached_to) as attached_to,
			CASE WHEN wt.state = 0 THEN 'Manual' ELSE 'Automatic' END AS workflow_type,
			u.first_name,
			u.last_name,
			tt.id as task_id,
			tt.name as task_name,
			tt.due_date,
			tt.due_date_type,
			tt.order as task_order,
			tt.trigger_rules as task_triggers,
			tr.name as task_owner,
			tt.description as task_desc
		FROM
			workflow_templates as wt
		LEFT JOIN 
			task_templates tt ON wt.id = tt.workflow_template_id
		LEFT JOIN 
			task_owner_rules tr ON tr.id = tt.owner_rule_id
		INNER JOIN 
			users u ON u.id = wt.creator_id
		WHERE 
			wt.company_id = ?
		AND 
			wt.deleted_at IS NULL
		AND 
			(tt.deleted_at IS NULL OR tt.id IS NULL)
		ORDER BY
			wt.name ASC, tt.order ASC;
	`
	rows, err := db.Query(query, companyId)
	if err != nil {
		misc.LogError(
			"failed to execute loadWorkflowNames query",
			map[string]interface{}{
				query: query,
				"err": err,
			},
		)
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var template TaskTemplate
		var taskTriggers sql.NullString
		if err := rows.Scan(
			&template.ID,
			&template.WorkFlowName,
			&template.AttachedTo,
			&template.WorkflowType,
			&template.FirstName,
			&template.LastName,
			&template.TaskId,
			&template.TaskName,
			&template.DueDate,
			&template.DueDateType,
			&template.Order,
			&taskTriggers,
			&template.TaskOwner,
			&template.TaskDesc,
		); err != nil {
			return templates
		}
		if taskTriggers.Valid {
			if err := json.Unmarshal([]byte(taskTriggers.String), &template.TaskTriggers); err != nil {
			}
		}
		templates = append(templates, template)
	}
	return templates
}

func workflowTemplateTaskTriggerTitle(taskTriggers []TaskTrigger) string {
	count := len(taskTriggers)

	if count == 0 {
		return defaultTriggerTitle
	}
	if count > 1 {
		return "Multiple conditions selected"
	}

	trigger := taskTriggers[0]
	switch trigger.Type {
	case "days":
		return fmt.Sprintf("It is %d day after this Workflow triggers", trigger.TriggerDays)
	case "status":
		return fmt.Sprintf("Task # %d is in status %s", trigger.TaskItem, trigger.StatusName)
	default:
		return defaultTriggerTitle
	}
}

func getCompanyName(
	db *sql.DB,
	companyId string,
) string {
	query := `SELECT name FROM companies WHERE id = ?;`
	row := db.QueryRow(query, companyId)
	var companyName string
	if err := row.Scan(&companyName); err != nil {
		misc.LogError(
			"failed to execute getCompanyName query",
			map[string]interface{}{
				"query": query,
				"err":   err,
			},
		)
		return "-"
	}
	return companyName
}
