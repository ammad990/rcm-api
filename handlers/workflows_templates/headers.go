package workflows_templates

func getHeader() []string {
	header := []string{
		"Workflow Name",
		"Associated With",
		"Task Order",
		"Task Name (what must be done?)",
		"Task Description (how to do it?)",
		"Task Assignee (who must do it)",
		"Task Trigger (create this task when...)",
		"Task Due date (days)",
		"Task Due date from when",
		"Workflow trigger",
		"Workflow template creator",
	}
	return header
}

var columnNameWithWidth = map[string]int{
	"workflow_name": 30,
	"attached_to":   30,
	"workflow_type": 30,
	"first_name":    30,
	"last_name":     30,
	"task_name":     30,
	"task_desc":     30,
	"task_triggers": 30,
	"due_date":      30,
	"due_date_type": 30,
	"task_order":    30,
	"task_owner":    30,
}
