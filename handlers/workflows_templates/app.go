package workflows_templates

import (
	"bytes"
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
	"time"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
	"github.com/xuri/excelize/v2"
)

type Args struct {
	CompanyId string
	UserId    string
	Filters   string
}

func queryToExcel(db *sql.DB, streamWriter *excelize.StreamWriter, excelFile *excelize.File, args Args) {
	var filtersDecodes Filters
	err := json.Unmarshal([]byte(args.Filters), &filtersDecodes)
	if err != nil {
		misc.LogError("Error un-marshalling filters:", err)
	}
	rowNum := 5
	templates := loadTemplates(db, args.CompanyId)
	companyName := getCompanyName(db, args.CompanyId)
	clientUrl := filtersDecodes.ClientUrl + "/pages/workflows-templates/"

	writeExcelHeader(excelFile, streamWriter, companyName)

	centerStyle := misc.CreateStyle(excelFile, &excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	headers := getHeader()

	verticalCenterStyle := misc.CreateStyle(excelFile, &excelize.Style{
		Alignment: &excelize.Alignment{
			Vertical: "center",
		},
	})

	for _, template := range templates {
		excelRow := make([]interface{}, 0)
		taskAssigneeName := template.FirstName.String + " " + template.LastName.String
		url := fmt.Sprintf("%s%d", clientUrl, template.ID)

		for _, header := range headers {
			switch header {
			case "Workflow Name":
				excelRow = append(excelRow, excelize.Cell{
					Formula: fmt.Sprintf(`HYPERLINK("%s", "%s")`, url, template.WorkFlowName),
					StyleID: misc.CreateStyle(excelFile, &excelize.Style{
						Alignment: &excelize.Alignment{
							Horizontal: "left",
							Vertical:   "center",
						},
						Font: &excelize.Font{
							Color:     "#438ad1",
							Underline: "single",
						},
					}),
				})

			case "Associated With":
				excelRow = append(excelRow, excelize.Cell{
					Value:   template.AttachedTo.String,
					StyleID: centerStyle,
				})

			case "Task Order":
				if template.Order.Valid {
					excelRow = append(excelRow, excelize.Cell{
						Value:   template.Order.Int64,
						StyleID: centerStyle,
					})
				} else {
					excelRow = append(excelRow, "")
				}

			case "Task Name (what must be done?)":
				excelRow = append(excelRow, excelize.Cell{
					Value:   template.TaskName.String,
					StyleID: verticalCenterStyle,
				})
			case "Task Description (how to do it?)":
				excelRow = misc.ProcessHTML(
					template.TaskDesc.String,
					excelRow,
					excelFile,
					"E"+strconv.Itoa(rowNum),
					sheetName,
				)

			case "Task Trigger (create this task when...)":
				if template.TaskTriggers != nil {
					taskTrigger := workflowTemplateTaskTriggerTitle(template.TaskTriggers)
					excelRow = append(excelRow, excelize.Cell{
						Value:   taskTrigger,
						StyleID: centerStyle,
					})
				} else {
					if template.TaskId.Valid {
						excelRow = append(excelRow, excelize.Cell{
							Value:   defaultTriggerTitle,
							StyleID: centerStyle,
						})
					} else {
						excelRow = append(excelRow, "")
					}
				}

			case "Task Due date (days)":
				if template.DueDate.Valid {
					excelRow = append(excelRow, excelize.Cell{
						Value:   template.DueDate.Int64,
						StyleID: centerStyle,
					})
				} else {
					excelRow = append(excelRow, "")
				}
			case "Task Due date from when":
				if template.DueDateType.Valid {
					dueDateType := strings.ToUpper(template.DueDateType.String[:1]) + strings.ToLower(template.DueDateType.String[1:])
					excelRow = append(excelRow, excelize.Cell{
						Value:   fmt.Sprintf("%s Triggers", dueDateType),
						StyleID: centerStyle,
					})
				} else {
					excelRow = append(excelRow, "")
				}
			case "Task Assignee (who must do it)":
				excelRow = append(excelRow, excelize.Cell{
					Value:   template.TaskOwner.String,
					StyleID: centerStyle,
				})

			case "Workflow trigger":
				excelRow = append(excelRow, excelize.Cell{
					Value:   template.WorkflowType.String,
					StyleID: centerStyle,
				})
			case "Workflow template creator":
				excelRow = append(excelRow, excelize.Cell{
					Value:   taskAssigneeName,
					StyleID: centerStyle,
				})
			}
		}

		cell, err := excelize.CoordinatesToCellName(1, rowNum)
		if err != nil {
			misc.LogError("Error converting coordinates to cell name", err)
		}

		err = streamWriter.SetRow(cell, excelRow)
		if err != nil {
			misc.LogError("Error setting row", err)
		}
		rowNum++
	}
}

func queryToCSV(db *sql.DB, writer *csv.Writer, args Args) {
	templates := loadTemplates(db, args.CompanyId)
	companyName := getCompanyName(db, args.CompanyId)
	writeCSVHeader(writer, companyName)

	for _, template := range templates {
		row := []string{}
		taskAssigneeName := template.FirstName.String + " " + template.LastName.String

		row = append(row, template.WorkFlowName)
		row = append(row, template.AttachedTo.String)

		if template.Order.Valid {
			row = append(row, strconv.FormatInt(template.Order.Int64, 10))
		} else {
			row = append(row, "")
		}

		row = append(row, template.TaskName.String)

		taskDesc := misc.RemoveTags(template.TaskDesc.String)
		if taskDesc != "" {
			row = append(row, taskDesc)
		} else {
			row = append(row, "")
		}

		if template.TaskTriggers != nil {
			taskTrigger := workflowTemplateTaskTriggerTitle(template.TaskTriggers)
			row = append(row, taskTrigger)
		} else {
			if template.TaskId.Valid {
				row = append(row, defaultTriggerTitle)
			} else {
				row = append(row, "")
			}
		}

		if template.DueDate.Valid {
			row = append(row, strconv.FormatInt(template.DueDate.Int64, 10))
		} else {
			row = append(row, "")
		}

		if template.DueDateType.Valid {
			dueDateType := strings.ToUpper(template.DueDateType.String[:1]) + strings.ToLower(template.DueDateType.String[1:])
			row = append(row, fmt.Sprintf("%s Triggers", dueDateType))
		} else {
			row = append(row, "")
		}

		row = append(row, taskAssigneeName)
		row = append(row, template.WorkflowType.String)
		row = append(row, template.TaskOwner.String)

		writer.Write(row)
		writer.Flush()
	}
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

	return csvContent.Bytes(), fmt.Sprintf("Workflow-%s.%s", getCurrentTimeForFileName(), csvFileType)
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
	excelFile.SetSheetView(sheetName, 0, &excelize.ViewOptions{
		ZoomScale: func(v float64) *float64 { return &v }(85),
	})

	streamWriter, err := excelFile.NewStreamWriter(sheetName)
	if err != nil {
		misc.LogError("Error creating stream writer:", err)
	}

	queryToExcel(
		db,
		streamWriter,
		excelFile,
		args,
	)

	wrapTextOff := misc.CreateStyle(excelFile, &excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: false,
		},
	})

	relativeImagePath := filepath.Join("handlers", "download", "ARProactiveLogo.png")
	if err := excelFile.AddPicture(sheetName, "F1", relativeImagePath, &excelize.GraphicOptions{
		LockAspectRatio: true,
		Locked:          func(v bool) *bool { return &v }(true),
		Positioning:     "absolute",
		ScaleY:          .62,
		ScaleX:          .62,
	}); err != nil {
		log.Printf("Error adding picture: %v", err)
	}

	if err := streamWriter.Flush(); err != nil {
		log.Fatalf("Error flushing stream: %v", err)
	}

	rows, _ := excelFile.GetRows(sheetName)
	for row := 6; row <= len(rows); row++ {
		cell := fmt.Sprintf("E%d", row)
		excelFile.SetRowHeight(sheetName, row, 30)
		excelFile.SetCellStyle(sheetName, cell, cell, wrapTextOff)
	}

	var buf []byte
	var buffer *bytes.Buffer
	if buffer, err = excelFile.WriteToBuffer(); err != nil {
		log.Printf("Error writing excel file to buffer: %v", err)
	}

	buf = buffer.Bytes()

	return buf, fmt.Sprintf("WorkflowsTemplates-%s.%s", getCurrentTimeForFileName(), excelFileType)
}

func writeCSVHeader(writer *csv.Writer, companyName string) {
	formattedTime := getCurrentTime()
	header1 := []string{
		"Workflows Templates", "", "", "", "Powered by ARproactive.com Workflows Automation", "", "", "", "", "", "",
	}
	header2 := []string{
		fmt.Sprintf("Downloaded: %s", formattedTime),
		"", "", "", fmt.Sprintf("Company Name: %s", companyName), "", "", "", "", "", "",
	}
	header3 := []string{
		"", "", "", "", "", "", "", "", "", "", "",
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

	writer.Flush()
	header := getHeader()
	if err := writer.Write(header); err != nil {
		misc.LogError(
			"Error writing header to CSV",
			err,
		)
	}
}

func writeExcelHeader(
	excelFile *excelize.File,
	streamWriter *excelize.StreamWriter,
	companyName string,
) {
	headers := getHeader()
	formattedTime := getCurrentTime()
	stylizedHeaders := []interface{}{}

	facilitiesRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("Company Name: %s", companyName),
			StyleID: misc.CreateStyle(excelFile, &excelize.Style{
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
		excelize.Cell{Value: ""},
	}

	topHeaderStylizedRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("Workflows Templates (%s)", formattedTime),
			StyleID: misc.CreateStyle(excelFile, &excelize.Style{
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
			StyleID: misc.CreateStyle(excelFile, &excelize.Style{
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
	}

	streamWriter.SetColWidth(1, 1, 40)
	streamWriter.SetColWidth(2, 2, 20)
	streamWriter.SetColWidth(3, 3, 18)
	streamWriter.SetColWidth(4, 4, 50)
	streamWriter.SetColWidth(5, 5, 70)
	streamWriter.SetColWidth(6, 6, 35)
	streamWriter.SetColWidth(7, 7, 40)
	streamWriter.SetColWidth(8, 8, 18)
	streamWriter.SetColWidth(9, 9, 30)
	streamWriter.SetColWidth(10, 10, 25)
	streamWriter.SetColWidth(11, 11, 30)

	excelFile.SetPanes(sheetName, &excelize.Panes{
		ActivePane:  "bottomRight",
		XSplit:      2,
		YSplit:      4,
		TopLeftCell: "C5",
		Freeze:      true,
		Split:       false,
	})

	if err := streamWriter.SetRow("A1", topHeaderStylizedRow); err != nil {
		misc.LogError("Error writing top header row to Excel", err)
	}

	if err := streamWriter.SetRow("A2", facilitiesRow); err != nil {
		misc.LogError("Error writing facilities row to Excel", err)
	}

	streamWriter.MergeCell("A1", "C1")
	streamWriter.MergeCell("A2", "C2")

	headRowStyle := misc.CreateStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 12,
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
		switch header {
		case "Workflow Name":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   "Workflow Name",
				StyleID: headRowStyle,
			})

		case "Associated With":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   "Associated \nWith",
				StyleID: headRowStyle,
			})
		case "Task Order":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   "Task Order",
				StyleID: headRowStyle,
			})

		case "Task Name (what must be done?)":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Name ",
						Font: &excelize.Font{Bold: true},
					},
					{
						Text: "(what must be done?)",
						Font: &excelize.Font{Bold: false},
					},
				},
				StyleID: headRowStyle,
			})

		case "Task Description (how to do it?)":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Description ",
						Font: &excelize.Font{Bold: true},
					},
					{
						Text: "(how to do it?)",
						Font: &excelize.Font{Bold: false},
					},
				},
				StyleID: headRowStyle,
			})
		case "Task Trigger (create this task when...)":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Trigger\n",
						Font: &excelize.Font{Bold: true},
					},
					{
						Text: "(create this task when...)",
						Font: &excelize.Font{Bold: false},
					},
				},
				StyleID: headRowStyle,
			})

		case "Task Due date (days)":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Due date\n",
						Font: &excelize.Font{Bold: true},
					},
					{
						Text: "(days)",
						Font: &excelize.Font{Bold: false},
					},
				},
				StyleID: headRowStyle,
			})
		case "Task Due date from when":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Due date\n from when",
						Font: &excelize.Font{Bold: true},
					},
				},
				StyleID: headRowStyle,
			})
		case "Task Assignee (who must do it)":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value: []excelize.RichTextRun{
					{
						Text: "Task Assignee\n",
						Font: &excelize.Font{Bold: true},
					},
					{
						Text: "(who must do it)",
						Font: &excelize.Font{Bold: false},
					},
				},
				StyleID: headRowStyle,
			})
		case "Workflow trigger":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   "Workflow trigger",
				StyleID: headRowStyle,
			})
		case "Workflow template creator":
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   "Workflow \ntemplate creator",
				StyleID: headRowStyle,
			})
		default:
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   header,
				StyleID: headRowStyle,
			})
		}
	}

	streamWriter.SetRow("A4", stylizedHeaders, excelize.RowOpts{
		Height: 30,
	})

	maxColumn, err := excelize.ColumnNumberToName(len(stylizedHeaders))
	if err != nil {
		misc.LogError("Error converting column number to name", err)
	}

	err = excelFile.AutoFilter(sheetName, "A4:"+maxColumn+"4", []excelize.AutoFilterOptions{})
	if err != nil {
		misc.LogError("Error setting auto filter", err)
	}
}

func getCurrentTime() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		misc.LogError("Error loading location", err)
		loc = time.UTC
	}

	formattedTime := currentTime.In(loc).Format("1/2/2006, 3:04pm CST")
	return formattedTime
}

func getCurrentTimeForFileName() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		misc.LogError("Error loading location", err)
		loc = time.UTC
	}

	formattedTime := currentTime.In(loc).Format("01-02-2006 15-04-05")
	return formattedTime
}
