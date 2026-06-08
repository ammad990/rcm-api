package workflows

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"path/filepath"
	"strconv"
	"strings"

	misc "github.com/AR-Proactive/workflows-api/handlers/misc"
	_ "github.com/go-sql-driver/mysql"
	"github.com/xuri/excelize/v2"
)

type Args struct {
	CompanyId string
	UserId    string
	Filters   string
}

func processWorkflows(db *sql.DB, args Args) (
	workflows []WorkFlow,
	taskIds string,
	residentsIds string,
	workFlowIds string,
	balanceIds string,
	taskWorkFlowMap map[string]string,
	residentWorkFlowMap map[string]string,
	filters Filters,
) {
	taskIds = ""
	residentsIds = ""
	workFlowIds = ""
	balanceIds = ""

	workflows = []WorkFlow{}

	filters, filtersSQL, orderBySQL, havingSQL := processFilters(db, args)

	isBucket := filters.WorkFlowTemplate.AttachedTo == AttachedToBucket
	workflows = []WorkFlow{}
	taskWorkFlowMap = make(map[string]string)
	residentWorkFlowMap = make(map[string]string)

	txOptions := &sql.TxOptions{
		ReadOnly:  true,
		Isolation: sql.LevelRepeatableRead,
	}

	ctx := context.Background()

	_, err := db.ExecContext(ctx, "SET SESSION sql_mode=(SELECT REPLACE(@@sql_mode, 'ONLY_FULL_GROUP_BY', ''));")
	if err != nil {
		logError(
			"Failed to set SQL mode",
			err,
		)
	}

	tx, err := db.BeginTx(ctx, txOptions)
	if err != nil {
		logError(
			"Failed to begin transaction",
			err,
		)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				logError("Failed to rollback transaction", rollbackErr)
			}
		} else {
			err = tx.Commit()
		}
	}()

	query := getModifiedQuery(orderBySQL, filtersSQL, isBucket, havingSQL)

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		tx.Rollback()
		logError(
			"Error in Loading Workflows Query",
			map[string]interface{}{
				"error": err,
				"query": query,
			},
		)
		return workflows, taskIds, residentsIds, workFlowIds, balanceIds, taskWorkFlowMap, residentWorkFlowMap, filters
	}
	defer rows.Close()

	for rows.Next() {
		var workflow WorkFlow
		if isBucket {
			err = rows.Scan(
				&workflow.FacilityName,
				&workflow.Patient,
				&workflow.ResidentImportID,
				&workflow.WorkflowDescription,
				&workflow.WorkFlowDueDate,
				&workflow.BalanceTotal,
				&workflow.ResidentName,
				&workflow.ResidentTasksIds,
				&workflow.TaskIds,
				&workflow.WorkflowID,
				&workflow.ResidentID,
				&workflow.BalanceID,
				&workflow.WorkFlowBucketNameCurrent,
				&workflow.WorkFlowBucketTotal,
				&workflow.WorkFlowBucketPeriod,
				&workflow.WorkFlowBucketDate,
				&workflow.GroupID,
				&workflow.PayerDesc,
				&workflow.PayerTypeName,
			)
			if err != nil {
				fmt.Println("Error scanning rows", err)
				continue
			}

			if workflow.BalanceID != "" {
				if balanceIds == "" {
					balanceIds += workflow.BalanceID
				} else {
					balanceIds += "," + workflow.BalanceID
				}
			}
		} else {
			err = rows.Scan(
				&workflow.FacilityName,
				&workflow.Patient,
				&workflow.ResidentImportID,
				&workflow.WorkflowDescription,
				&workflow.WorkFlowDueDate,
				&workflow.BalanceTotal,
				&workflow.ResidentName,
				&workflow.ResidentTasksIds,
				&workflow.TaskIds,
				&workflow.WorkflowID,
				&workflow.ResidentID,
				&workflow.OtherBalanceTotal,
				&workflow.GroupID,
				&workflow.PayerDesc,
				&workflow.PayerTypeName,
			)
			if err != nil {
				fmt.Println("Error scanning rows", err)
				continue
			}
		}

		if workflow.WorkflowID != "" {
			if workFlowIds == "" {
				workFlowIds += workflow.WorkflowID
			} else {
				workFlowIds += "," + workflow.WorkflowID
			}
		}

		if workflow.ResidentID != "" {
			if residentsIds == "" {
				residentsIds += workflow.ResidentID
			} else {
				residentsIds += "," + workflow.ResidentID
			}
		}

		if workflow.ResidentTasksIds != "" {
			if taskIds == "" {
				taskIds += workflow.ResidentTasksIds
			} else {
				taskIds += "," + workflow.ResidentTasksIds
			}
		}

		if workflow.TaskIds != "" {
			if taskIds == "" {
				taskIds += workflow.TaskIds
			} else {
				taskIds += "," + workflow.TaskIds
			}
		}

		for _, taskId := range strings.Split(workflow.ResidentTasksIds, ",") {
			taskWorkFlowMap[taskId] = workflow.WorkflowID
		}
		for _, residentId := range strings.Split(workflow.TaskIds, ",") {
			taskWorkFlowMap[residentId] = workflow.WorkflowID
		}
		workflows = append(workflows, workflow)
	}

	return workflows, taskIds, residentsIds, workFlowIds, balanceIds, taskWorkFlowMap, residentWorkFlowMap, filters
}

func queryToExcel(db *sql.DB, streamWriter *excelize.StreamWriter, excelFile *excelize.File, args Args) {
	workflows, taskIds, residentsIds, workFlowIds, balanceIds, taskWorkFlowMap, residentWorkFlowMap, filters := processWorkflows(db, args)
	if len(workflows) == 0 {
		return
	}
	rowNum := 5
	tasks, _ := loadTasks(db, workFlowIds)
	_, residentNotes, balanceNotes, taskNotes, maxNotes := loadBalanceNotes(db, filters,
		taskIds,
		balanceIds,
		residentsIds,
		taskWorkFlowMap,
		residentWorkFlowMap,
	)

	writeExcelHeader(excelFile, streamWriter, filters, maxNotes)

	baseColumnsLength := getHeader(filters)
	dateTimeStyleID := createStyle(excelFile, &excelize.Style{NumFmt: 22})
	baseURL := filters.ClientURL + "/pages/inbox;id="

	italicTextID := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Italic: true,
			Color:  "#cccccc",
		},
	})

	var bucketStyleID int

	for workflow := range workflows {
		colNum := 0
		excelRow := make([]interface{}, 0)

		if contains(filters.VisibleColumns, "facility") {
			colNum++
			excelRow = append(excelRow, workflows[workflow].FacilityName)
		}

		if contains(filters.VisibleColumns, "resident") {
			colNum += 2
			excelRow = append(excelRow, excelize.Cell{
				Value: workflows[workflow].Patient,
				StyleID: createStyle(excelFile, &excelize.Style{
					Font: &excelize.Font{
						Bold: true,
					},
				}),
			})

			excelRow = append(excelRow, excelize.Cell{
				Value: "\u200B" + workflows[workflow].ResidentImportID + "",
				StyleID: createStyle(excelFile, &excelize.Style{
					Font: &excelize.Font{
						Bold: true,
					},
				}),
			})
		}

		if contains(filters.VisibleColumns, "detail") {
			colNum++
			detail := workflows[workflow].WorkflowDescription
			columnLetter, err := excelize.ColumnNumberToName(colNum)
			if err != nil {
				logError("Error converting column number to name", err)
			}
			cellAddr := fmt.Sprintf("%s%d", columnLetter, rowNum)
			excelRow = misc.ConvertHtmlToRichText(detail, excelRow, excelFile, cellAddr)
		}

		if contains(filters.VisibleColumns, "due_date") {
			excelRow = append(excelRow, excelize.Cell{
				Value: func() interface{} {
					if workflows[workflow].WorkFlowDueDate.Valid {
						dueDate := workflows[workflow].WorkFlowDueDate.Time.Format(DueDateFormat)
						return ConvertDateStringToTimestamp(dueDate, DueDateFormat)
					}
					return ""
				}(),
				StyleID: createStyle(excelFile, &excelize.Style{
					NumFmt:       22,
					CustomNumFmt: func(s string) *string { return &s }(`m/d/y`),
				}),
			})
		}

		if contains(filters.VisibleColumns, "payer_name") {
			if workflows[workflow].PayerDesc.Valid {
				excelRow = append(excelRow, workflows[workflow].PayerDesc.String)
			} else {
				excelRow = append(excelRow, "")
			}
		}

		if contains(filters.VisibleColumns, "payer_type") {
			if workflows[workflow].PayerTypeName.Valid {
				excelRow = append(excelRow, workflows[workflow].PayerTypeName.String)
			} else {
				excelRow = append(excelRow, "")
			}
		}

		if filters.WorkFlowTemplate.AttachedTo == AttachedToBucket {
			if contains(filters.VisibleColumns, "total") {
				totalFloat, err := strconv.ParseFloat(workflows[workflow].WorkFlowBucketTotal, 64)
				if err != nil {
					logError("Error converting total to float64", err)
					excelRow = append(excelRow, "")
				} else {
					excelRow = append(excelRow, excelize.Cell{
						Value: totalFloat,
						StyleID: createStyle(excelFile, &excelize.Style{
							Font: &excelize.Font{
								Bold: true,
							},
							Alignment: &excelize.Alignment{
								Horizontal: "right",
								Vertical:   "center",
							},
							NumFmt:       165,
							CustomNumFmt: func(s string) *string { return &s }(`$#,##0.00;-$#,##0.00;-`),
						}),
					},
					)
				}
			}
			if contains(filters.VisibleColumns, "workflow_bucket") {
				excelRow = append(excelRow,
					&excelize.Cell{
						Value: "\u200B" + strings.Replace(workflows[workflow].WorkFlowBucketNameCurrent, "bucket_", "", -1),
						StyleID: createStyle(excelFile, &excelize.Style{
							Alignment: &excelize.Alignment{
								Horizontal: "right",
								Vertical:   "center",
							},
						}),
					})
			}
			if workflows[workflow].WorkFlowBucketDate != "" {
				if bucketStyleID == 0 {
					bucketStyleID = createStyle(excelFile, &excelize.Style{
						Alignment: &excelize.Alignment{
							Horizontal: "right",
							Vertical:   "center",
						},
						CustomNumFmt: func(s string) *string { return &s }(`m/dd/yy`),
					})
				}

				excelRow = append(excelRow, excelize.Cell{
					Value:   ConvertDateStringToTimestamp(workflows[workflow].WorkFlowBucketDate, BucketDateFormat),
					StyleID: bucketStyleID,
				})
			} else {
				excelRow = append(excelRow, nil)
			}

		} else {
			if contains(filters.VisibleColumns, "total") {
				totalFloat, err := strconv.ParseFloat(workflows[workflow].OtherBalanceTotal, 64)
				if err != nil {
					logError("Error converting total to float64", err)
					excelRow = append(excelRow, "")
				} else {
					excelRow = append(excelRow, excelize.Cell{
						Value: totalFloat,
						StyleID: createStyle(excelFile, &excelize.Style{
							Font: &excelize.Font{
								Bold: true,
							},
							Alignment: &excelize.Alignment{
								Horizontal: "right",
								Vertical:   "center",
							},
							NumFmt:       165,
							CustomNumFmt: func(s string) *string { return &s }(`$#,##0.00;-$#,##0.00;-`),
						}),
					},
					)
				}
			}
		}

		workflowID, _ := strconv.Atoi(workflows[workflow].WorkflowID)
		allTasks := tasks[workflowID]

		for taskIndex, taskTemplate := range filters.TaskTemplate {
			currentTask := getCurrentTask(allTasks, taskTemplate.ID)

			if currentTask.DeleteAt.Valid {
				excelRow = append(excelRow,
					excelize.Cell{
						Value:   "Task was deleted",
						StyleID: italicTextID,
					},
				)
				continue
			} else if currentTask.ID == 0 {
				excelRow = append(excelRow,
					excelize.Cell{
						Value:   "Not yet triggered",
						StyleID: italicTextID,
					},
				)
				continue
			}

			status := currentTask.Status.Name
			taskColor := getTaskColor(
				currentTask,
				args.UserId,
			)

			colorStyle := createStyle(excelFile, &excelize.Style{
				Font: &excelize.Font{
					Color: "#2a61bb",
					Bold:  true,
				},
				Alignment: &excelize.Alignment{
					Horizontal: "center",
					Vertical:   "center",
				},
				Fill: excelize.Fill{
					Type:    "pattern",
					Pattern: 1,
					Color:   []string{taskColor},
				},
			})

			excelRow = append(excelRow, excelize.Cell{
				Formula: fmt.Sprintf(`HYPERLINK("%s", "%s")`, baseURL+strconv.Itoa(currentTask.ID)+fmt.Sprintf(";company_code=%s", filters.CompanyExternalID), status),
				StyleID: colorStyle,
			})

			currentColumn, _ := excelize.ColumnNumberToName(
				len(baseColumnsLength) + taskIndex + 1,
			)

			if taskNotes[currentTask.ID] != nil {
				addTaskCommentWithNote(
					excelFile,
					fmt.Sprintf("%s%d", currentColumn, rowNum),
					currentTask,
					taskNotes[currentTask.ID],
					rowNum == 5 || rowNum == 6,
				)
			}
		}
		excelRow = processNotes(
			workflow,
			workflows,
			excelRow,
			filters,
			balanceNotes,
			residentNotes,
			"xlsx",
			dateTimeStyleID,
		)

		cell, err := excelize.CoordinatesToCellName(1, rowNum)
		if err != nil {
			logError("Error converting coordinates to cell name", err)
		}

		err = streamWriter.SetRow(cell, excelRow)
		if err != nil {
			logError("Error setting row", err)
		}
		rowNum++
	}
}

func queryToCSV(db *sql.DB, writer *csv.Writer, args Args) {
	workflows, taskIds, residentsIds, workFlowIds, balanceIds, taskWorkFlowMap, residentWorkFlowMap, filters := processWorkflows(db, args)
	tasks, _ := loadTasks(db, workFlowIds)

	balanceNotes, residentNotes, _, _, maxNotes := loadBalanceNotes(db, filters,
		taskIds,
		balanceIds,
		residentsIds,
		taskWorkFlowMap,
		residentWorkFlowMap,
	)

	writeCSVHeader(writer, filters, maxNotes)

	for workflow := range workflows {
		row := make([]interface{}, 0)

		if contains(filters.VisibleColumns, "facility") {
			row = append(row, workflows[workflow].FacilityName)
		}

		if contains(filters.VisibleColumns, "resident") {
			row = append(row, workflows[workflow].Patient)
			row = append(row, workflows[workflow].ResidentImportID)
		}

		if contains(filters.VisibleColumns, "detail") {
			row = append(row, workflows[workflow].WorkflowDescription)
		}

		if contains(filters.VisibleColumns, "due_date") {
			if workflows[workflow].WorkFlowDueDate.Valid {
				row = append(row, workflows[workflow].WorkFlowDueDate.Time.Format(BucketDateFormat))
			} else {
				row = append(row, "")
			}
		}

		if contains(filters.VisibleColumns, "payer_name") {
			if workflows[workflow].PayerDesc.Valid {
				row = append(row, workflows[workflow].PayerDesc.String)
			} else {
				row = append(row, "")
			}
		}

		if contains(filters.VisibleColumns, "payer_type") {
			if workflows[workflow].PayerTypeName.Valid {
				row = append(row, workflows[workflow].PayerTypeName.String)
			} else {
				row = append(row, "")
			}
		}

		if filters.WorkFlowTemplate.AttachedTo == AttachedToBucket {
			if contains(filters.VisibleColumns, "total") {
				row = append(row, workflows[workflow].WorkFlowBucketTotal)
			}
			if contains(filters.VisibleColumns, "workflow_bucket") {
				row = append(row, strings.Replace(workflows[workflow].WorkFlowBucketNameCurrent, "bucket_", "", -1))
			}
			if contains(filters.VisibleColumns, "bucket_date") {
				row = append(row, workflows[workflow].WorkFlowBucketDate)
			}
		} else {
			if contains(filters.VisibleColumns, "total") {
				row = append(row, workflows[workflow].OtherBalanceTotal)
			}
		}

		workflowID, _ := strconv.Atoi(workflows[workflow].WorkflowID)

		allTasks := tasks[workflowID]

		for _, taskTemplate := range filters.TaskTemplate {
			currentTask := getCurrentTask(allTasks, taskTemplate.ID)
			if currentTask.DeleteAt.Valid {
				row = append(row, "Task was deleted")
				continue
			} else if currentTask.ID == 0 {
				row = append(row, "Not yet triggered")
				continue
			}
			status := currentTask.Status.Name
			row = append(row, status)
		}

		row = processNotes(
			workflow,
			workflows,
			row,
			filters,
			balanceNotes,
			residentNotes,
			"csv",
			0,
		)

		stringRow := make([]string, len(row))
		for i, v := range row {
			stringRow[i] = fmt.Sprintf("%v", v)
		}
		writer.Write(stringRow)
		writer.Flush()
	}
}

func processFilters(db *sql.DB, args Args) (
	filters Filters,
	filtersSQL string,
	orderBySQL string,
	havingSQL string,
) {
	var filtersDecodes Filters

	err := json.Unmarshal([]byte(args.Filters), &filtersDecodes)
	if err != nil {
		logError("Error un-marshalling filters:", err)
	}

	err = json.Unmarshal([]byte(args.Filters), &filtersDecodes.Extras)
	if err != nil {
		logError("Error unmarshalling extra fields:", err)
	}

	filtersSQL = filtersDecodes.GetFilters(
		db,
		args.CompanyId,
		args.UserId,
	)

	filtersDecodes.IsDataRelay = filtersDecodes.isDataRelay(db, args.CompanyId)

	havingSQL = filtersDecodes.GetHaving(db)

	orderBySQL = filtersDecodes.GetOrderBy(
		db,
		args.CompanyId,
	)

	return filtersDecodes, filtersSQL, orderBySQL, havingSQL
}

func GetCSVFile(db *sql.DB, filters string, companyId string, userId string) (csvData []byte, filename string) {
	var args = Args{
		CompanyId: companyId,
		UserId:    userId,
		Filters:   filters,
	}

	var csvContent bytes.Buffer
	csvContent.Reset()
	writer := csv.NewWriter(&csvContent)

	queryToCSV(db, writer, args)

	return csvContent.Bytes(), fmt.Sprintf("Workflow-%s.csv", getCurrentTimeForFileName())
}

func GetExcelFile(db *sql.DB, filters string, companyId string, userId string) (excelFileResponse []byte, filename string) {
	var args = Args{
		CompanyId: companyId,
		UserId:    userId,
		Filters:   filters,
	}

	excelFile := excelize.NewFile()
	defaultSheet := excelFile.GetSheetName(0)
	excelFile.SetSheetName(defaultSheet, sheetName)

	streamWriter, err := excelFile.NewStreamWriter(sheetName)
	if err != nil {
		logError("Error creating stream writer:", err)
	}

	queryToExcel(
		db,
		streamWriter,
		excelFile,
		args,
	)

	relativeImagePath := filepath.Join("handlers", "download", "ARProactiveLogo.png")
	if err := excelFile.AddPicture(sheetName, "H1", relativeImagePath, &excelize.GraphicOptions{
		ScaleY:          1.385,
		AutoFit:         true,
		LockAspectRatio: true,
	}); err != nil {
		log.Printf("Error adding picture: %v", err)
	}

	if err := streamWriter.Flush(); err != nil {
		log.Fatalf("Error flushing stream: %v", err)
	}

	var buf []byte
	var buffer *bytes.Buffer
	if buffer, err = excelFile.WriteToBuffer(); err != nil {
		log.Printf("Error writing excel file to buffer: %v", err)
	}

	buf = buffer.Bytes()

	return buf, fmt.Sprintf("Workflow-%s.xlsx", getCurrentTimeForFileName())
}

func createStyle(f *excelize.File, style *excelize.Style) int {
	styleID, err := f.NewStyle(style)
	if err != nil {
		logError("Error creating style", err)
		return 0
	}
	return styleID
}

func writeCSVHeader(writer *csv.Writer, filters Filters, maxNote int) {
	tasks := filters.TaskTemplate
	formattedTime := getCurrentTime()
	header1 := []string{
		fmt.Sprintf("Workflow - %s", filters.WorkflowName), "", "", "", "Powered by ARproactive.com Workflows Automation", "", "", "", "", "", "", "", "", "", "", "",
	}
	header2 := []string{
		fmt.Sprintf("Downloaded: %s", formattedTime),
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
	}
	header3 := []string{
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
	}

	if err := writer.Write(header1); err != nil {
		log.Fatalf("Failed to write header1: %v", err)
	}
	if err := writer.Write(header2); err != nil {
		log.Fatalf("Failed to write header2: %v", err)
	}
	if err := writer.Write(header3); err != nil {
		log.Fatalf("Failed to write header3: %v", err)
	}

	fmt.Println(filters.WorkFlowAttachTo)

	writer.Flush()
	header := getHeader(
		filters,
	)
	reportMaxNote := int(filters.ReportMaxNote)

	if len(tasks) > 0 {
		for taskIndex := range tasks {
			taskName := tasks[taskIndex].Name
			if len(taskName) > 25 {
				taskName = taskName[:25] + "..."
			}

			header = append(header,
				fmt.Sprintf("%s\nTask %d of %d", taskName, taskIndex+1, len(tasks)),
			)
		}
	}

	if maxNote > 0 {
		if maxNote > reportMaxNote && reportMaxNote != -1 {
			maxNote = reportMaxNote
		}
		for i := 0; i < maxNote; i++ {
			for _, noteColumn := range NoteColumns {
				header = append(header, fmt.Sprintf("%s%d", noteColumn, i+1))
			}
		}
	}

	if err := writer.Write(header); err != nil {
		logError(
			"Error writing header to CSV",
			err,
		)
	}
}

func writeExcelHeader(
	excelFile *excelize.File,
	streamWriter *excelize.StreamWriter,
	filters Filters,
	maxNote int,
) {
	tasks := filters.TaskTemplate

	headers := getHeader(
		filters,
	)

	formattedTime := getCurrentTime()
	stylizedHeaders := []interface{}{}

	secondRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("Downloaded: %s", formattedTime),
			StyleID: createStyle(excelFile, &excelize.Style{
				Font: &excelize.Font{
					Size: 14,
				},
			}),
		},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: TipHelpText, StyleID: createStyle(excelFile, &excelize.Style{
			Font: &excelize.Font{
				Bold:   false,
				Size:   11,
				Italic: true,
			},
		})},
	}

	topHeaderStylizedRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("Workflow - %s", filters.WorkFlowTemplate.Name),
			StyleID: createStyle(excelFile, &excelize.Style{
				Font: &excelize.Font{
					Bold: true,
					Size: 18,
				},
				Alignment: &excelize.Alignment{
					Horizontal: "left",
					Vertical:   "center",
				},
			}),
		},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{
			Formula: `HYPERLINK("http://www.arproactive.com", "Powered by ARproactive.com Workflows Automation")`,
			StyleID: createStyle(excelFile, &excelize.Style{
				Alignment: &excelize.Alignment{
					Horizontal: "left",
					Vertical:   "center",
				},
				Font: &excelize.Font{
					Color:     "#0000FF",
					Underline: "single",
				},
			}),
		},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{Value: ""},
		excelize.Cell{
			Value: strings.Repeat("\u00A0", 100),
		},
	}
	streamWriter.SetColWidth(1, 1, 30)
	streamWriter.SetColWidth(2, 2, 30)
	streamWriter.SetColWidth(3, 3, 30)
	streamWriter.SetColWidth(4, 4, 30)
	streamWriter.SetColWidth(5, 5, 30)
	streamWriter.SetColWidth(6, 6, 30)
	streamWriter.SetColWidth(7, 7, 30)
	streamWriter.SetColWidth(8, 8, 30)
	streamWriter.SetColWidth(9, 9, 30)
	streamWriter.SetColWidth(10, 10, 30)

	tasksLength := len(filters.TaskTemplate)

	if len(filters.TaskTemplate) > 0 {
		for taskIndex := range filters.TaskTemplate {
			streamWriter.SetColWidth(len(headers)+taskIndex+1, len(headers)+taskIndex+1, 30)
		}
	}

	reportMaxNote := int(filters.ReportMaxNote)

	if maxNote > 0 {
		if maxNote > reportMaxNote && reportMaxNote != -1 {
			maxNote = reportMaxNote
		}

		otherColumns := len(headers) + tasksLength

		for i := 0; i < maxNote; i++ {
			streamWriter.SetColWidth(otherColumns+i*4+1, otherColumns+i*4+1, 50)
			streamWriter.SetColWidth(otherColumns+i*4+2, otherColumns+i*4+2, 20)
			streamWriter.SetColWidth(otherColumns+i*4+3, otherColumns+i*4+3, 20)
			streamWriter.SetColWidth(otherColumns+i*4+4, otherColumns+i*4+4, 20)
		}
	}

	excelFile.SetPanes("Worksheet", &excelize.Panes{
		ActivePane:  "bottomRight",
		XSplit:      4,
		YSplit:      4,
		TopLeftCell: "E5",
		Freeze:      true,
		Split:       false,
	})

	if err := streamWriter.SetRow("A1", topHeaderStylizedRow); err != nil {
		logError("Error writing top header row to Excel", err)
	}

	if err := streamWriter.SetRow("A2", secondRow); err != nil {
		logError("Error writing facilities row to Excel", err)
	}

	streamWriter.MergeCell("A1", "C1")
	streamWriter.MergeCell("E1", "G1")
	streamWriter.MergeCell("A2", "C2")

	streamWriter.MergeCell("G2", "Z2")

	headRowStyle := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
			WrapText:   true,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#edf1f7"},
			Pattern: 1,
		},
	})

	for _, header := range headers {
		stylizedHeaders = append(stylizedHeaders, excelize.Cell{
			Value:   header,
			StyleID: headRowStyle,
		})
	}

	if tasksLength > 0 {
		for taskIndex, task := range filters.TaskTemplate {
			taskName := tasks[taskIndex].Name
			if len(taskName) > 25 {
				taskName = taskName[:25] + "..."
			}

			stylizedHeaders = append(stylizedHeaders,
				excelize.Cell{
					Value: []excelize.RichTextRun{
						{
							Text: taskName,
							Font: &excelize.Font{
								Bold: true,
							},
						},
						{
							Text: fmt.Sprintf(" \r\n Task %d of %d", taskIndex+1, tasksLength),
							Font: &excelize.Font{
								Color: "#0000FF",
							},
						},
					},
					StyleID: createStyle(excelFile, &excelize.Style{
						Font: &excelize.Font{
							Bold: true,
						},
						Alignment: &excelize.Alignment{
							Horizontal: "left",
							Vertical:   "center",
							WrapText:   true,
						},
						Fill: excelize.Fill{
							Type:    "pattern",
							Color:   []string{"#edf1f7"},
							Pattern: 1,
						},
					}),
				},
			)

			currentColumn, _ := excelize.ColumnNumberToName(
				len(headers) + taskIndex + 1,
			)

			addTaskComment(
				excelFile,
				fmt.Sprintf("%s%d", currentColumn, 4),
				task.Name,
				task.Description,
				taskIndex+1,
				len(tasks),
				filters.WorkflowName,
				maxNote == 0 && taskIndex == tasksLength-1,
			)

		}
	}

	if maxNote > 0 {
		for i := 0; i < maxNote; i++ {
			for _, noteColumn := range NoteColumns {
				stylizedHeaders = addNoteColumnHeader(
					stylizedHeaders,
					i,
					headRowStyle,
					noteColumn,
				)
			}
		}
	}

	streamWriter.SetRow("A4", stylizedHeaders, excelize.RowOpts{
		Height: 35,
	})

	maxColumn, err := excelize.ColumnNumberToName(len(stylizedHeaders))
	if err != nil {
		logError("Error converting column number to name", err)
	}
	err = excelFile.AutoFilter("Worksheet", "A4:"+maxColumn+"4", []excelize.AutoFilterOptions{})
	if err != nil {
		logError("Error setting auto filter", err)
	}
}

func addNoteColumnHeader(stylizedHeaders []interface{}, i int, headRowStyle int, columnText string) []interface{} {
	stylizedHeaders = append(stylizedHeaders, excelize.Cell{
		Value:   fmt.Sprintf("%s%d", columnText, i+1),
		StyleID: headRowStyle,
	})
	return stylizedHeaders
}
