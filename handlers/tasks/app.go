package taskInbox

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/goccy/go-json"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
	"github.com/xuri/excelize/v2"
)

func createStyle(f *excelize.File, style *excelize.Style) int {
	return misc.CreateStyle(f, style)
}

type Args struct {
	CompanyId string
	UserId    string
	Filters   string
	Limit     int
	Offset    int
}

func processTasks(db *sql.DB, args Args) (
	tasks []TaskInbox,
	taskIds string,
	residentsIds string,
	balanceIds string,
	balanceTaskMap map[string][]string,
	residentTaskMap map[string][]string,
	filters Filters,
) {
	taskIds = ""
	residentsIds = ""
	balanceIds = ""

	residentTaskMap = make(map[string][]string)
	balanceTaskMap = make(map[string][]string)

	txOptions := &sql.TxOptions{
		ReadOnly:  true,
		Isolation: sql.LevelRepeatableRead,
	}

	ctx := context.Background()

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

	filters, filtersSQL, orderBySQL, residentBalanceFiltersSQL := processFilters(db, args)
	query := getModifiedQuery(
		args.CompanyId,
		filtersSQL,
		residentBalanceFiltersSQL,
		orderBySQL,
		args.Limit,
		args.Offset,
	)

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		logError(
			"Error in Loading Workflows Query",
			map[string]interface{}{
				"error": err,
				"query": query,
			},
		)
	}
	defer rows.Close()

	for rows.Next() {
		var task TaskInbox

		if err = rows.Scan(
			&task.TaskID,
			&task.TaskName,
			&task.TaskDescription,
			&task.TaskAssociationLabel,
			&task.TaskStatus,
			&task.TaskStatusName,
			&task.TaskStatusColor,
			&task.TaskDueDate,
			&task.TaskCreateDate,
			&task.OwnerID,
			&task.OwnerFirstName,
			&task.OwnerLastName,
			&task.WorkflowName,
			&task.WorkflowDescription,

			&task.ResidentID,
			&task.ResidentFirstName,
			&task.ResidentLastName,
			&task.ImportResidentID,
			&task.ResidentBirthDate,
			&task.ResidentDischargedDate,
			&task.ResidentAdmit,
			&task.ResidentMedicaidID,
			&task.ResidentMedicareBeneficiaryID,
			&task.FacilityName,

			&task.BalanceID,
			&task.BalanceTotal,
			&task.BalanceCurrent,
			&task.BalanceBucket30,
			&task.BalanceBucket60,
			&task.BalanceBucket90,
			&task.BalanceBucket120,
			&task.BalanceBucket150,
			&task.BalanceBucket180,
			&task.BalanceBucket210,
			&task.BalanceBucket240,
			&task.BalanceBucket270,
			&task.BalanceBucket300,
			&task.BalanceBucket330,
			&task.BalanceBucket360,
			&task.BalanceBucket390,
			&task.BalanceBucket420,
			&task.BalanceBucket450,
			&task.BalanceBucket480,
			&task.BalanceBucket510,
			&task.BalanceBucket540,
			&task.BalanceBucket570,
			&task.BalanceBucket600,
			&task.BalanceBucket630,
			&task.BalanceBucket660,
			&task.BalanceBucket690,
		); err != nil {
			logError("Error scanning task row", err)
			continue
		}

		taskIDStr := fmt.Sprintf("%d", task.TaskID)

		if task.TaskID != 0 {
			if taskIds == "" {
				taskIds = taskIDStr
			} else {
				taskIds += fmt.Sprintf(",%d", task.TaskID)
			}
		}

		if task.ResidentID != 0 {
			residentIDStr := fmt.Sprintf("%d", task.ResidentID)
			if residentsIds == "" {
				residentsIds = residentIDStr
			} else {
				residentsIds += "," + residentIDStr
			}
			residentTaskMap[residentIDStr] = append(residentTaskMap[residentIDStr], taskIDStr)

		}

		tasks = append(tasks, task)
	}
	return tasks, taskIds, residentsIds, balanceIds, balanceTaskMap, residentTaskMap, filters
}

func queryToExcel(db *sql.DB, streamWriter *excelize.StreamWriter, excelFile *excelize.File, args Args) {
	tasks, taskIds, residentsIds, balanceIds, balanceTaskMap, residentTaskMap, filters := processTasks(db, args)

	if args.Offset == 0 {
		writeExcelHeader(excelFile, streamWriter, filters, 3)
	}

	if len(tasks) == 0 {
		return
	}

	residentNotes, balanceNotes, taskNotes, _ := loadTaskNotes(
		db,
		filters,
		taskIds,
		balanceIds,
		residentsIds,
		balanceTaskMap,
		residentTaskMap,
	)

	dateTimeStyleID := createStyle(excelFile, &excelize.Style{NumFmt: 22})

	genericStyle := createStyle(excelFile, &excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       165,
		CustomNumFmt: func(s string) *string { return &s }(`$#,##0.00;-$#,##0.00;-`),
	})

	boldTextID := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
	})

	customDateTimeStyleID := createStyle(excelFile, &excelize.Style{
		NumFmt:       22,
		CustomNumFmt: func(s string) *string { return &s }(`m/d/y`),
	})
	taskStyleID := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "#438ad1",
			Size:  11,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})

	baseURL := filters.ClientURL + "/pages/inbox;id="
	rowNum := 5 + args.Offset
	styleCache := make(map[string]int)

	for task := range tasks {
		colNum := 0
		excelRow := make([]interface{}, 0)

		for _, visibleColumn := range filters.VisibleColumns {
			switch visibleColumn {

			case "facility":
				colNum++
				excelRow = append(excelRow, tasks[task].FacilityName)
			case "workflow":
				colNum++

				if tasks[task].WorkflowName == "" {
					excelRow = append(excelRow, "No workflow")
				} else {
					excelRow = append(excelRow, "\u200B"+misc.RemoveTags(tasks[task].WorkflowName))
				}

			case "owner":
				colNum++
				excelRow = append(excelRow, excelize.Cell{
					Value:   tasks[task].OwnerFirstName + " " + tasks[task].OwnerLastName,
					StyleID: boldTextID,
				},
				)
			case "resident":
				colNum++

				var residentInfo string
				if tasks[task].ResidentLastName != "" && tasks[task].ResidentFirstName != "" {
					residentInfo = fmt.Sprintf("%s, %s",
						tasks[task].ResidentLastName,
						tasks[task].ResidentFirstName)
				} else if tasks[task].ResidentLastName != "" {
					residentInfo = tasks[task].ResidentLastName
				} else if tasks[task].ResidentFirstName != "" {
					residentInfo = tasks[task].ResidentFirstName
				} else {
					residentInfo = ""
				}
				excelRow = append(excelRow, excelize.Cell{
					Value:   residentInfo,
					StyleID: boldTextID,
				})
			case "resident_id":
				colNum++
				excelRow = append(excelRow,
					excelize.Cell{
						Value:   "\u200B" + tasks[task].ImportResidentID + "",
						StyleID: boldTextID,
					})
			case "admit_date":
				colNum++
				admitDate := tasks[task].ResidentAdmit
				excelRow = append(excelRow, excelize.Cell{
					Value: func() interface{} {
						if admitDate.Valid {
							admitDate := admitDate.Time.Format(DueDateFormat)
							return ConvertDateStringToTimestamp(admitDate, DueDateFormat)
						}
						return ""
					}(),
					StyleID: customDateTimeStyleID,
				})
			case "discharged_date":
				colNum++
				dischargedDate := tasks[task].ResidentDischargedDate
				excelRow = append(excelRow, excelize.Cell{
					Value: func() interface{} {
						if dischargedDate.Valid {
							dischargedDate := dischargedDate.Time.Format(DueDateFormat)
							return ConvertDateStringToTimestamp(dischargedDate, DueDateFormat)
						}
						return ""
					}(),
					StyleID: customDateTimeStyleID,
				})
			case "resident_birth_date":
				colNum++
				dob := tasks[task].ResidentBirthDate
				excelRow = append(excelRow, excelize.Cell{
					Value: func() interface{} {
						if dob.Valid {
							dob := dob.Time.Format(DueDateFormat)
							return ConvertDateStringToTimestamp(dob, DueDateFormat)
						}
						return ""
					}(),
					StyleID: customDateTimeStyleID,
				})
			case "medicaid_id":
				colNum++
				excelRow = append(excelRow, excelize.Cell{
					Value: tasks[task].ResidentMedicaidID,
				},
				)
			case "medicare_beneficiary_id":
				colNum++
				excelRow = append(excelRow, excelize.Cell{
					Value: tasks[task].ResidentMedicareBeneficiaryID,
				},
				)
			case "detail":
				colNum++
				detail := tasks[task].WorkflowDescription
				columnLetter, err := excelize.ColumnNumberToName(colNum)
				if err != nil {
					logError("Error converting column number to name", err)
				}
				cellAddr := fmt.Sprintf("%s%d", columnLetter, rowNum)
				excelRow = misc.ConvertHtmlToRichText(detail, excelRow, excelFile, cellAddr)
			case "task":
				colNum++
				excelRow = append(excelRow, excelize.Cell{
					Formula: fmt.Sprintf(`HYPERLINK("%s", "%s")`, baseURL+strconv.Itoa(tasks[task].TaskID)+fmt.Sprintf(";company_code=%s", filters.CompanyExternalID), misc.RemoveTags(tasks[task].TaskName)),
					StyleID: taskStyleID,
				})
			case "description":
				colNum++
				taskDescription := tasks[task].TaskDescription
				cellAddr := fmt.Sprintf("H%d", rowNum)
				excelRow = misc.ConvertHtmlToRichText(taskDescription, excelRow, excelFile, cellAddr)
			case "status_code":
				colNum++
				taskColor := getTaskColor(
					tasks[task].TaskStatusColor,
					fmt.Sprintf("%d", tasks[task].OwnerID),
					args.UserId,
				)

				if _, exists := styleCache[taskColor]; !exists {
					styleCache[taskColor] = createStyle(excelFile, &excelize.Style{
						Font: &excelize.Font{
							Color: "#ffffff",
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
				}
				colorStyle := styleCache[taskColor]

				excelRow = append(excelRow, excelize.Cell{
					Value:   tasks[task].TaskStatusName,
					StyleID: colorStyle,
				})

			case "due_date":
				colNum++
				dueDate := tasks[task].TaskDueDate

				excelRow = append(excelRow, excelize.Cell{
					Value: func() interface{} {
						if dueDate.Valid {
							dueDate := dueDate.Time.Format(DueDateFormat)
							return ConvertDateStringToTimestamp(dueDate, DueDateFormat)
						}
						return ""
					}(),
					StyleID: customDateTimeStyleID,
				})

			case "create_date":
				colNum++
				creationDate := tasks[task].TaskCreateDate
				excelRow = append(excelRow, excelize.Cell{
					Value: func() interface{} {
						if creationDate.Valid {
							creationDate := creationDate.Time.Format(DueDateFormat)
							return ConvertDateStringToTimestamp(creationDate, DueDateFormat)
						}
						return ""
					}(),
					StyleID: customDateTimeStyleID,
				})
			case "association":
				colNum++
				excelRow = append(excelRow, excelize.Cell{
					Value: tasks[task].TaskAssociationLabel,
				})
			case "total":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceTotal, genericStyle)
			case "current":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceCurrent, genericStyle)
			case "bucket_30":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket30, genericStyle)
			case "bucket_60":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket60, genericStyle)
			case "bucket_90":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket90, genericStyle)
			case "bucket_120":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket120, genericStyle)
			case "bucket_150":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket150, genericStyle)
			case "bucket_180":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket180, genericStyle)
			case "bucket_210":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket210, genericStyle)
			case "bucket_240":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket240, genericStyle)
			case "bucket_270":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket270, genericStyle)
			case "bucket_300":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket300, genericStyle)
			case "bucket_330":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket330, genericStyle)
			case "bucket_360":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket360, genericStyle)
			case "bucket_390":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket390, genericStyle)
			case "bucket_420":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket420, genericStyle)
			case "bucket_450":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket450, genericStyle)
			case "bucket_480":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket480, genericStyle)
			case "bucket_510":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket510, genericStyle)
			case "bucket_540":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket540, genericStyle)
			case "bucket_570":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket570, genericStyle)
			case "bucket_600":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket600, genericStyle)
			case "bucket_630":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket630, genericStyle)
			case "bucket_660":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket660, genericStyle)
			case "bucket_690":
				colNum++
				excelRow = processBucketValue(excelRow, tasks[task], tasks[task].BalanceBucket690, genericStyle)
			}
		}

		excelRow = processTaskNotes(
			tasks[task],
			excelRow,
			taskNotes,
			balanceNotes,
			residentNotes,
			"xlsx",
			dateTimeStyleID,
			filters,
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

	tasks = nil
	residentNotes = nil
	balanceNotes = nil
	taskNotes = nil
	balanceTaskMap = nil
	residentTaskMap = nil
}

func processBucketValue(
	excelRow []interface{},
	task TaskInbox,
	bucket sql.NullFloat64,
	styleID int,
) []interface{} {

	if task.BalanceID == 0 {
		excelRow = append(excelRow, excelize.Cell{
			Value:   float32(0),
			StyleID: styleID,
		})
	} else {
		if bucket.Valid {
			excelRow = append(excelRow, excelize.Cell{
				Value:   bucket.Float64,
				StyleID: styleID,
			})
		} else {
			excelRow = append(excelRow, excelize.Cell{
				Value:   float32(0),
				StyleID: styleID,
			})
		}
	}
	return excelRow
}

func processFilters(db *sql.DB, args Args) (
	filters Filters,
	filtersSQL string,
	orderBySQL string,
	residentBalanceFiltersSQL string,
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

	filtersSQL, residentBalanceFiltersSQL = filtersDecodes.GetFilters(
		db,
		args.CompanyId,
		args.UserId,
	)

	filtersDecodes.IsDataRelay = filtersDecodes.isDataRelay(db, args.CompanyId)

	orderBySQL = filtersDecodes.GetOrderBy(
		db,
		args.CompanyId,
	)
	return filtersDecodes, filtersSQL, orderBySQL, residentBalanceFiltersSQL
}

func writeExcelHeader(
	excelFile *excelize.File,
	streamWriter *excelize.StreamWriter,
	filters Filters,
	maxNote int,
) {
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
	}

	topHeaderStylizedRow := []interface{}{
		excelize.Cell{
			Value: inFileName,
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

	for i, visibleColumn := range filters.VisibleColumns {
		streamWriter.SetColWidth(
			i+1,
			i+2,
			columnsWidth[visibleColumn],
		)
	}

	if maxNote > 0 {
		otherColumns := len(headers)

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

	if maxNote > 0 {
		for i := 0; i < maxNote; i++ {
			for _, noteColumn := range noteColumns {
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

func GetExcelFile(db *sql.DB, filters string, companyId string, userId string) (excelFileResponse []byte, filename string) {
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
		Args{
			CompanyId: companyId,
			UserId:    userId,
			Filters:   filters,
			Limit:     1000000,
			Offset:    0,
		},
	)

	relativeImagePath := filepath.Join("handlers", "download", "ARProactiveLogo.png")
	if err := excelFile.AddPicture(sheetName, "I1", relativeImagePath, &excelize.GraphicOptions{
		ScaleY:          1.385,
		AutoFit:         true,
		LockAspectRatio: true,
	}); err != nil {
		log.Printf("Error adding picture: %v", err)
	}

	if err := streamWriter.Flush(); err != nil {
		log.Fatalf("Error flushing stream: %v", err)
	}

	var buffer *bytes.Buffer
	if buffer, err = excelFile.WriteToBuffer(); err != nil {
		log.Printf("Error writing excel file to buffer: %v", err)
	}

	return buffer.Bytes(), fmt.Sprintf("Task-%s.xlsx", getCurrentTimeForFileName())
}
