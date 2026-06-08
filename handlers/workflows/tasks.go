package workflows

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type TaskTemplate struct {
	ID                 int          `json:"id"`
	Name               string       `json:"name"`
	WorkflowTemplateID int          `json:"workflow_template_id"`
	Description        string       `json:"description,omitempty"`
	Order              int          `json:"order"`
	DeletedAt          sql.NullTime `json:"deleted_at,omitempty"`
	CreatedAt          sql.NullTime `json:"created_at,omitempty"`
	UpdatedAt          sql.NullTime `json:"updated_at,omitempty"`
}

type Task struct {
	ID             int          `json:"id"`
	TaskTemplateID int          `json:"task_template_id"`
	Name           string       `json:"name"`
	Description    string       `json:"description,omitempty"`
	Order          int          `json:"order"`
	DueDate        string       `json:"due_date"`
	Status         TaskStatus   `json:"status,omitempty"`
	WorkflowID     int          `json:"workflow_id"`
	OwnerID        string       `json:"owner_id,omitempty"`
	DeleteAt       sql.NullTime `json:"deleted_at,omitempty"`
	OwnerFirstName string       `json:"owner_first_name"`
	OwnerLastName  string       `json:"owner_last_name"`
	OwnerDeletedAt string       `json:"owner_deleted_at"`
}

type TaskStatus struct {
	ID          int    `json:"id"`
	Name        string `json:"name,omitempty"`
	Code        int    `json:"code,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	Default     bool   `json:"default,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type CompanyTaskStatus struct {
	ID           int    `json:"id"`
	CompanyID    int    `json:"company_id"`
	TaskStatusID int    `json:"task_status_id"`
	Name         string `json:"name"`
	Enabled      bool   `json:"enabled"`
	Default      bool   `json:"default"`
	Color        string `json:"color"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func loadTasks(
	db *sql.DB,
	workFlowIds string,
) (
	map[int][]Task,
	int,
) {
	balanceWorkflows := make(map[int][]Task)
	var maxTasks = 0

	if workFlowIds == "" {
		return make(map[int][]Task), maxTasks
	}

	query := fmt.Sprintf(`
		SELECT
			tasks.id,
			tasks.task_template_id as task_template_id,
			tasks.name AS name,
			IFNULL(tasks.description, '') AS description,
			tasks.order,
			tasks.due_date,
			tasks.workflow_id,
			tasks.owner_id,
			tasks.deleted_at,
			users.first_name AS owner_first_name,
			users.last_name AS owner_last_name,
			IF(
				task_statuses.id IS NULL,
				JSON_OBJECT(),
				JSON_OBJECT(
					'id', task_statuses.id,
					'name', UPPER(task_statuses.name),
					'code', task_statuses.code,
					'category', task_statuses.category,
					'description', IFNULL(task_statuses.description, ''),
					'color', task_statuses.color
				)
			) AS status
		FROM
			tasks
		LEFT JOIN
			task_statuses ON tasks.status = task_statuses.code
		LEFT JOIN
			users ON tasks.owner_id = users.id
		WHERE
			tasks.state = 1 AND
			tasks.workflow_id IN (%s);`, workFlowIds,
	)

	rows, err := db.Query(query)
	if err != nil {
		logError(
			"failed to execute loadWorkflowNames query",
			map[string]interface{}{
				query: query,
				"err": err,
			},
		)
		return nil, 0
	}
	defer rows.Close()

	for rows.Next() {
		var task Task
		var statusJSON string

		if err := rows.Scan(
			&task.ID,
			&task.TaskTemplateID,
			&task.Name,
			&task.Description,
			&task.Order,
			&task.DueDate,
			&task.WorkflowID,
			&task.OwnerID,
			&task.DeleteAt,
			&task.OwnerFirstName,
			&task.OwnerLastName,
			&statusJSON,
		); err != nil {
			return balanceWorkflows, maxTasks
		}

		if err := json.Unmarshal([]byte(statusJSON), &task.Status); err != nil {
			return balanceWorkflows, maxTasks
		}

		balanceWorkflows[task.WorkflowID] = append(balanceWorkflows[task.WorkflowID], task)

		if len(balanceWorkflows[task.WorkflowID]) > maxTasks {
			maxTasks = len(balanceWorkflows[task.WorkflowID])
		}
	}
	return balanceWorkflows, maxTasks
}

func adjustTaskColor(taskColor string) string {
	r := int(255 - float64(255-hexToDec(taskColor[1:3]))*0.12)
	g := int(255 - float64(255-hexToDec(taskColor[3:5]))*0.12)
	b := int(255 - float64(255-hexToDec(taskColor[5:7]))*0.12)

	r = clamp(r, 0, 255)
	g = clamp(g, 0, 255)
	b = clamp(b, 0, 255)

	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func hexToDec(s string) int {
	i, _ := strconv.ParseInt(s, 16, 0)
	return int(i)
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func getTaskColor(task Task, currentUserId string) (color string) {
	color = "#ffffff"

	if task.Status.ID != 0 {
		if task.Status.Color == "" {
			return color
		}
		if task.OwnerID != currentUserId {
			return adjustTaskColor(task.Status.Color)
		}
		return task.Status.Color
	}
	return color
}

func addTaskComment(
	f *excelize.File,
	cell string,
	taskName string,
	taskDescription string,
	taskIndex int,
	taskCount int,
	workflowName string,
	lastColumnTask bool,
) {
	baseWidth := 140
	baseHeight := 125

	if len(taskName) > 80 {
		baseWidth = int(float64(len(taskName)) * (3))
	}

	if lastColumnTask {
		baseWidth = 500
	}

	gap := "\n\n"

	richText := []excelize.RichTextRun{
		{
			Text: taskName,
			Font: &excelize.Font{
				Color: "#000000",
				Bold:  true,
				Size:  10,
			},
		},
		{Text: gap},
		{
			Text: strconv.Itoa(taskIndex), Font: &excelize.Font{Bold: true},
		},
		{Text: " of "},
		{
			Text: strconv.Itoa(taskCount), Font: &excelize.Font{Bold: true},
		},
		{Text: " in the "},
		{
			Text: workflowName, Font: &excelize.Font{Bold: true},
		},
		{Text: " workflow\n\n"},

		{
			Text: "How to do this task:\n\n",
			Font: &excelize.Font{
				Color: "#000000",
				Bold:  true,
			},
		},
		{
			Text: removeTags(taskDescription),
		},
	}

	comment := &excelize.Comment{
		Author:    "System",
		Text:      "",
		Width:     uint(baseWidth),
		Height:    uint(baseHeight),
		Cell:      cell,
		Paragraph: richText,
	}
	comment.Height = uint(getDynamicHeight(taskDescription, baseHeight))

	err := f.AddComment(sheetName, *comment)
	if err != nil {
		fmt.Println("Error adding comment:", err)
	}
}

func getDynamicHeight(content string, baseHeight int) int {
	newLines := strings.Count(content, "\n")
	contentLines := int(len(content)/80) + 1

	if newLines < contentLines {
		newLines = contentLines
	}

	lines := newLines + 6
	return baseHeight + (lines * 15)
}

func addTaskCommentWithNote(
	f *excelize.File,
	cell string,
	task Task,
	notes []CompactNote,
	firstRow bool,
) {
	baseWidth := 140
	text := fmt.Sprintf("Assigned to: %s %s\n\nNotes:\n", task.OwnerFirstName, task.OwnerLastName)

	topPadding := "\u200B"
	if firstRow {
		topPadding = "\n\n"
	}

	if len(notes) > 0 {
		richText := []excelize.RichTextRun{
			{Text: topPadding},
			{
				Text: "Assigned to: ",
				Font: &excelize.Font{
					Color: "#000000",
					Size:  12,
				},
			},
			{
				Text: fmt.Sprintf("%s %s", task.OwnerFirstName, task.OwnerLastName),
				Font: &excelize.Font{
					Color: "#000000",
					Bold:  true,
					Size:  12,
				},
			},
			{Text: "\r\n\r\nNotes:\r\n"},
		}

		for noteIndex := range notes {
			note := notes[noteIndex]
			richText = append(richText,
				excelize.RichTextRun{
					Text: removeTags(note.Text),
					Font: &excelize.Font{
						Color: "#000000",
						Bold:  true,
					},
				},
				excelize.RichTextRun{Text: "\n"},
				excelize.RichTextRun{
					Text: fmt.Sprintf("(%s, %s)\n", note.NoteOwner, note.CreatedDate),
					Font: &excelize.Font{
						Color: "#000000",
						Size:  12,
					},
				},
			)

			text += fmt.Sprintf("%s\n(%s, %s)\n", removeTags(note.Text), note.NoteOwner, note.CreatedDate)

		}
		comment := &excelize.Comment{
			Author:    "System",
			Width:     uint(baseWidth),
			Cell:      cell,
			Paragraph: richText,
		}
		comment.Height = uint(getDynamicHeight(text, 125))

		err := f.AddComment(sheetName, *comment)
		if err != nil {
			fmt.Println("Error adding comment:", err)
		}
	}
}

func getCurrentTask(
	allTasks []Task,
	templateId int,
) Task {
	currentTask := Task{
		ID: 0,
	}

	for _, task := range allTasks {
		if task.TaskTemplateID == templateId {
			currentTask = task
			break
		}
	}

	return currentTask
}
