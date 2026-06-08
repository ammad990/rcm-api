package handlers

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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"path/filepath"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
	"github.com/xuri/excelize/v2"
)

var allColumnsMappings []ExcelColumnMapping

func processBalances(db *sql.DB, query string) []Balance {
	var balances = []Balance{}
	rows, err := db.Query(query)
	if err != nil {
		misc.LogError(
			"Error in processing balances",
			map[string]interface{}{
				"query": query,
				"error": err,
			},
		)
		return balances
	}
	defer rows.Close()

	for rows.Next() {
		var balance Balance
		err := rows.Scan(
			&balance.BalanceID,
			&balance.BalanceTotal,
			&balance.BucketSubTotal,
			&balance.BalanceCurrent,
			&balance.BalanceBucket30,
			&balance.BalanceBucket60,
			&balance.BalanceBucket90,
			&balance.BalanceBucket120,
			&balance.BalanceBucket150,
			&balance.BalanceBucket180,
			&balance.BalanceBucket210,
			&balance.BalanceBucket240,
			&balance.BalanceBucket270,
			&balance.BalanceBucket300,
			&balance.BalanceBucket330,
			&balance.BalanceBucket360,
			&balance.BalanceBucket390,
			&balance.BalanceBucket420,
			&balance.BalanceBucket450,
			&balance.BalanceBucket480,
			&balance.BalanceBucket510,
			&balance.BalanceBucket540,
			&balance.BalanceBucket570,
			&balance.BalanceBucket600,
			&balance.BalanceBucket630,
			&balance.BalanceBucket660,
			&balance.BalanceBucket690,
			&balance.BalancesInsuranceCo,
			&balance.BalanceInsuranceCompanyID,
			&balance.BalancesPolicyNumber,
			&balance.BalanceCountEmrNotes,
			&balance.FacilityID,
			&balance.FacilityName,
			&balance.ResidentID,
			&balance.ResidentFirstName,
			&balance.ResidentLastName,
			&balance.ImportResidentID,
			&balance.ResidentBirthDate,
			&balance.ResidentDischargedDate,
			&balance.ResidentAdmit,
			&balance.ContactFirstName,
			&balance.ContactLastName,
			&balance.ContactNumber,
			&balance.PayerID,
			&balance.PayerDesc,
			&balance.PayerCode,
			&balance.PayerCode2,
			&balance.PayerTypeID,
			&balance.PayerTypeName,
		)
		if err != nil {
			misc.LogError(
				"Error in processing balances",
				map[string]interface{}{
					"error": err,
				},
			)
		}
		balances = append(balances, balance)
	}

	return balances
}

func getBucketNameColor(bucketNameColors map[string]string, bucket string) string {
	if bucketNameColors[bucket] != "" {
		return bucketNameColors[bucket]
	}
	return "#ffffff"
}

func formatBalance(balance float64) string {
	if balance == 0 {
		return "-"
	}
	if balance < 0 {
		return "-$" + strconv.FormatFloat(balance*-1, 'f', 2, 64)
	}
	sign := ""
	if balance < 0 {
		sign = "-"
		balance = -balance
	}

	str := strconv.FormatFloat(balance, 'f', 2, 64)

	parts := strings.Split(str, ".")

	intPart := parts[0]
	for i := len(intPart) - 3; i > 0; i -= 3 {
		intPart = intPart[:i] + "," + intPart[i:]
	}

	return fmt.Sprintf("%s$%s.%s", sign, intPart, parts[1])
}

func queryForColors(db *sql.DB, companyId string, colorsHexs []string, colorSheetStreamWriter *excelize.StreamWriter, excelFile *excelize.File) {
	colors, err := getColorsByCompany(db, companyId, colorsHexs)
	if err != nil {
		misc.LogError("Error in getting colors by company", err)
		return
	}
	if len(colors) == 0 {
		return
	}

	borderStyle := []excelize.Border{
		{
			Type:  "right",
			Color: "#d4d4d4",
			Style: 1,
		},
		{
			Type:  "bottom",
			Color: "#d4d4d4",
			Style: 1,
		},
		{
			Type:  "left",
			Color: "#d4d4d4",
			Style: 1,
		},
		{
			Type:  "top",
			Color: "#d4d4d4",
			Style: 1,
		},
	}

	headerStyle := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 13,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#edf1f7"},
			Pattern: 1,
		},
		Border: borderStyle,
	})
	headerRow := []interface{}{
		excelize.Cell{Value: "Color", StyleID: headerStyle},
		excelize.Cell{Value: "Label", StyleID: headerStyle},
	}
	_ = colorSheetStreamWriter.SetRow("A1", headerRow, excelize.RowOpts{Height: 25})

	labelStyle := createStyle(excelFile, &excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		CustomNumFmt: func(s string) *string { return &s }(`@`),
		Border:       borderStyle,
	})

	for i, color := range colors {
		if !color.HexColor.Valid {
			continue
		}
		colorStyle := createStyle(excelFile, &excelize.Style{
			Fill: excelize.Fill{
				Type:    "pattern",
				Pattern: 1,
				Color:   []string{color.HexColor.String},
			},
			Border: borderStyle,
		})
		colorLabel := ""
		if color.Label.Valid {
			colorLabel = color.Label.String
		}
		excelRow := []interface{}{
			excelize.Cell{
				Value:   "",
				StyleID: colorStyle,
			},
			excelize.Cell{
				Value:   colorLabel,
				StyleID: labelStyle,
			},
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := colorSheetStreamWriter.SetRow(cell, excelRow, excelize.RowOpts{Height: 22}); err != nil {
			misc.LogError("Error in setting row", err)
		}
	}
}

func queryToExcel(db *sql.DB, query string, filters Filters, streamWriter *excelize.StreamWriter, excelFile *excelize.File, tempBalanceResidentTable string, residentsIds string, residentBalanceMap map[string]string, allColumnsMappings []ExcelColumnMapping) []string {

	var balances = []Balance{}
	var balanceNotes map[int][]CompactNote
	var bucketDetails map[int][]CompactBucket
	var colors []string
	var latestBalanceNotes map[int]map[string][]CompactNote
	var (
		maxNote int = 0
	)
	var wgSubExcel sync.WaitGroup
	wgSubExcel.Add(4)
	maxMonths := 13
	if filters.Is24Bucket {
		maxMonths = 24
	}

	go func() {
		defer wgSubExcel.Done()
		var err error
		balanceNotes, maxNote, err = loadBalanceNotes(
			db,
			tempBalanceResidentTable,
			filters,
			maxNote,
			residentsIds,
			residentBalanceMap,
		)
		if err != nil {
			misc.LogError("Error in loading balance notes", err)
		}
	}()
	go func() {
		defer wgSubExcel.Done()
		var err error
		latestBalanceNotes, err = loadLatestBalanceBucketNotes(
			db,
			tempBalanceResidentTable,
			4,
		)
		if err != nil {
			misc.LogError("Error in loading latest balance bucket notes", err)
		}
	}()
	go func() {
		defer wgSubExcel.Done()
		var err error
		bucketDetails, colors, err = loadBuckets(db, tempBalanceResidentTable)
		if err != nil {
			misc.LogError("Error in loading bucket details", err)
		}
	}()
	go func() {
		defer wgSubExcel.Done()
		balances = processBalances(db, query)
	}()
	wgSubExcel.Wait()

	facilitiesString := generateFacilitiesString(filters.Facilities, db)

	writeExcelHeader(excelFile, streamWriter, filters, maxNote, facilitiesString, allColumnsMappings)

	colorsStyleIDs := make(map[string]int, len(colors))
	for _, color := range colors {
		fontColor := bestTextColorForBackground(color)

		colorsStyleIDs[color] = createStyle(excelFile, &excelize.Style{
			Fill: excelize.Fill{
				Type:    "pattern",
				Pattern: 1,
				Color:   []string{color},
			},
			Alignment: &excelize.Alignment{
				Horizontal: "right",
				Vertical:   "center",
			},
			Border: []excelize.Border{
				{
					Type:  "left",
					Color: "#d4d4d4",
					Style: 1,
				},
				{
					Type:  "right",
					Color: "#d4d4d4",
					Style: 1,
				},
				{
					Type:  "bottom",
					Color: "#d4d4d4",
					Style: 1,
				},
			},
			NumFmt:       165,
			CustomNumFmt: func(s string) *string { return &s }(`$#,##0.00;-$#,##0.00;-`),
			Font: &excelize.Font{
				Color: fontColor,
			},
		})
	}
	genericStyle := createStyle(excelFile, &excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{"#ffffff"},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{
				Type:  "left",
				Color: "#d4d4d4",
				Style: 1,
			},
			{
				Type:  "right",
				Color: "#d4d4d4",
				Style: 1,
			},
			{
				Type:  "bottom",
				Color: "#d4d4d4",
				Style: 1,
			},
		},
		NumFmt:       165,
		CustomNumFmt: func(s string) *string { return &s }(`$#,##0.00;-$#,##0.00;-`),
	})

	getColorStyleID := func(color string) int {
		if color == "" {
			return genericStyle
		}
		if _, ok := colorsStyleIDs[color]; ok {
			return colorsStyleIDs[color]
		}
		return genericStyle
	}

	textStyleID := createStyle(excelFile, &excelize.Style{
		NumFmt: 0,
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})

	boldTextID := createStyle(excelFile, &excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
	})

	dateStyleID := createStyle(excelFile, &excelize.Style{NumFmt: 14})
	// dateTimeStyleID := createStyle(excelFile, &excelize.Style{NumFmt: 22})

	rowNum := 0
	colorHexes := []string{}

	for bal := range balances {
		balance := balances[bal]
		var excelRow []interface{}

		cellMap := map[string]excelize.Cell{}

		if balance.FacilityName.Valid {
			cellMap["facility"] = excelize.Cell{Value: balance.FacilityName.String}
		} else {
			cellMap["facility"] = excelize.Cell{Value: ""}
		}

		cellMap["resident"] = excelize.Cell{
			Value:   residentName(balance),
			StyleID: boldTextID,
		}

		if balance.ImportResidentID.Valid {
			cellMap["resident_id"] = excelize.Cell{Value: "\u200B" + balance.ImportResidentID.String, StyleID: textStyleID}
		} else {
			cellMap["resident_id"] = excelize.Cell{Value: "", StyleID: textStyleID}
		}

		if balance.PayerDesc.Valid {
			cellMap["payer_desc"] = excelize.Cell{Value: balance.PayerDesc.String}
		} else {
			cellMap["payer_desc"] = excelize.Cell{Value: ""}
		}

		if balance.PayerTypeName.Valid {
			cellMap["payer_type"] = excelize.Cell{Value: balance.PayerTypeName.String}
		} else {
			cellMap["payer_type"] = excelize.Cell{Value: ""}
		}

		if balance.BalancesInsuranceCo.Valid {
			cellMap["insurance"] = excelize.Cell{Value: balance.BalancesInsuranceCo.String}
		} else {
			cellMap["insurance"] = excelize.Cell{Value: ""}
		}

		residentAdmit, err := ConvertUint8ToString(balance.ResidentAdmit)
		if err != nil {
			cellMap["admit_date"] = excelize.Cell{Value: "", StyleID: dateStyleID}
		} else {
			cellMap["admit_date"] = excelize.Cell{
				Value: func() interface{} {
					ts := ConvertDateStringToTimestamp(residentAdmit, "01/02/2006")
					if ts != 0 {
						return ts
					}
					return ""
				}(),
				StyleID: dateStyleID,
			}
		}

		dischargedDate, err := ConvertUint8ToString(balance.ResidentDischargedDate)
		if err != nil {
			cellMap["discharged_date"] = excelize.Cell{Value: "", StyleID: dateStyleID}
		} else {
			cellMap["discharged_date"] = excelize.Cell{
				Value: func() interface{} {
					ts := ConvertDateStringToTimestamp(dischargedDate, "01/02/2006")
					if ts != 0 {
						return ts
					}
					return ""
				}(),
				StyleID: dateStyleID,
			}
		}

		// Reordering the columns based on filters.GetVisibleColumnsOrdered()
		excelRow = []interface{}{}
		added := map[string]bool{}
		for _, col := range filters.GetVisibleColumnsOrdered() {
			parts := strings.SplitN(col, "__", 2)
			if len(parts) != 2 {
				continue
			}
			key := parts[0]

			if key == "resident" {
				if cell, ok := cellMap["resident"]; ok {
					excelRow = append(excelRow, cell)
				}
				// Manually adding resident_id if resident is present
				if cell, ok := cellMap["resident_id"]; ok {
					excelRow = append(excelRow, cell)
				}
				added["resident"] = true
				continue
			}
			if cell, ok := cellMap[key]; ok && !added[key] {
				excelRow = append(excelRow, cell)
				added[key] = true
			}
		}

		//Balance Count EMR Notes Column
		bucketNameColors := make(map[string]string)
		if bucketDetails[balance.BalanceID] != nil {
			balanceBucketDetail := bucketDetails[balance.BalanceID]
			for _, bucket := range balanceBucketDetail {
				bucketNameColors[bucket.BucketNameCurrent] = bucket.Color
			}
		}

		currentRow := rowNum + 5
		bucketColor := getBucketNameColor(bucketNameColors, "total")
		colorHexes = append(colorHexes, bucketColor)

		bucketColor = getBucketNameColor(bucketNameColors, "subTotal")
		colorHexes = append(colorHexes, bucketColor)

		bucketColor = getBucketNameColor(bucketNameColors, "current")
		colorHexes = append(colorHexes, bucketColor)

		//Total Balance Column
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceTotal, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "total"))})

		// Bucket SubTotal Column
		excelRow = append(excelRow, excelize.Cell{Value: balance.BucketSubTotal, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "subTotal"))})

		// Balance Current Column
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceCurrent, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "current"))})

		// Bucket 30 to 360 Columns
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket30, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_30"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket60, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_60"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket90, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_90"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket120, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_120"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket150, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_150"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket180, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_180"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket210, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_210"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket240, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_240"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket270, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_270"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket300, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_300"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket330, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_330"))})
		excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket360, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_360"))})

		// Additional Buckets 390 to 690 Columns
		if filters.Is24Bucket {
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket390, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_390"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket420, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_420"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket450, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_450"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket480, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_480"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket510, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_510"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket540, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_540"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket570, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_570"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket600, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_600"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket630, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_630"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket660, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_660"))})
			excelRow = append(excelRow, excelize.Cell{Value: balance.BalanceBucket690, StyleID: getColorStyleID(getBucketNameColor(bucketNameColors, "bucket_690"))})
		}

		allNotes := balanceNotes[balance.BalanceID]

		sort.Slice(allNotes, func(i, j int) bool {
			iTimeStamp := ConvertDateStringToTimestamp(allNotes[i].CreatedDate, "1/2/2006 15:04")
			jTimeStamp := ConvertDateStringToTimestamp(allNotes[j].CreatedDate, "1/2/2006 15:04")

			return jTimeStamp < iTimeStamp
		})

		count := 0
		user_notes_counter := map[string]int{}

		for _, note := range allNotes {
			if int(filters.ReportMaxUserNote) != -1 && user_notes_counter[note.NoteOwner] >= int(filters.ReportMaxUserNote) {
				continue
			} else {
				user_notes_counter[note.NoteOwner]++
			}

			if int(filters.ReportMaxNote) != -1 && count >= int(filters.ReportMaxNote) {
				break
			} else {
				count++
			}

			cleanedNote := ""
			if note.Text != "" {
				cleanedNote = misc.RemoveTags(note.Text)
			}

			if note.Type == "Resident Notes" {
				note.Type = "Patient Notes"
			}

			excelRow = append(excelRow, excelize.Cell{Value: cleanedNote})
			excelRow = append(excelRow, excelize.Cell{Value: note.NoteOwner})
			excelRow = append(excelRow, excelize.Cell{Value: note.Type})

			noteDateTimeStamp := ConvertDateStringToTimestampWithTimezone(note.CreatedDate, "1/2/2006 15:04", filters.Timezone)

			excelRow = append(excelRow, excelize.Cell{
				Value: func() interface{} {
					if noteDateTimeStamp != "" {
						return noteDateTimeStamp
					}
					return ""
				}(),
			})
		}

		// Add task comments for total, subTotal, and current buckets
		for _, bucket := range []string{"total", "subTotal", "current"} {
			filteredNotes := getNotesByBalanceID(latestBalanceNotes, balance.BalanceID, bucket)
			notesCol := getExcelCellByHeaderKey(allColumnsMappings, bucket)
			if len(filteredNotes) > 0 {
				addNotesAsCommentOnCell(
					excelFile,
					fmt.Sprintf("%s%d", notesCol, currentRow),
					filteredNotes,
				)
			}
		}

		for i := 1; i < maxMonths; i++ {
			days := i * 30
			bucketKey := fmt.Sprintf("bucket_%d", days)
			bucketColor := getBucketNameColor(bucketNameColors, bucketKey)
			colorHexes = append(colorHexes, bucketColor)

			filteredNotes := getNotesByBalanceID(latestBalanceNotes, balance.BalanceID, bucketKey)
			notesCol := getExcelCellByHeaderKey(allColumnsMappings, bucketKey)
			if len(filteredNotes) > 0 {
				addNotesAsCommentOnCell(
					excelFile,
					fmt.Sprintf("%s%d", notesCol, currentRow),
					filteredNotes,
				)
			}
		}

		cell, _ := excelize.CoordinatesToCellName(1, rowNum+5)
		err = streamWriter.SetRow(cell, excelRow)
		if err != nil {
			misc.LogError("Error in setting row", err)
		}
		rowNum += 1
	}
	balances = []Balance{}
	return colorHexes
}

func getNotesByBalanceID(notes map[int]map[string][]CompactNote, balanceID int, balNoteType string) []CompactNote {
	if notes == nil {
		return nil
	}
	noteGroups, ok := notes[balanceID]
	if !ok {
		return nil
	}
	var filteredNotes []CompactNote
	if balNoteType == "total" {
		if n, ok := noteGroups["balance_notes"]; ok {
			filteredNotes = append(filteredNotes, n...)
		}
	} else {
		if n, ok := noteGroups[balNoteType]; ok {
			filteredNotes = append(filteredNotes, n...)
		}
	}
	return filteredNotes
}

func residentName(balance Balance) string {
	residentName := ""
	if balance.ResidentLastName.Valid {
		residentName += balance.ResidentLastName.String
	}
	if balance.ResidentFirstName.Valid {
		if residentName != "" {
			residentName += ", "
		}
		residentName += balance.ResidentFirstName.String
	}

	return residentName
}

func queryToCSV(db *sql.DB, query string, filters Filters, writer *csv.Writer, balancesIds string, residentsIds string, residentBalanceMap map[string]string) {
	var balances = []Balance{}
	var wgSubCSV sync.WaitGroup
	wgSubCSV.Add(2)

	var balanceNotes map[int][]CompactNote
	var (
		maxNote int = 0
	)

	go func() {
		defer wgSubCSV.Done()
		var err error
		balanceNotes, maxNote, err = loadBalanceNotes(db, balancesIds, filters, maxNote, residentsIds, residentBalanceMap)
		if err != nil {
			misc.LogError("Error in loading balance notes",
				map[string]interface{}{
					"error": err,
				},
			)
		}
	}()
	go func() {
		defer wgSubCSV.Done()
		balances = processBalances(db, query)
	}()

	wgSubCSV.Wait()

	allVisibleColumns := filters.GetVisibleColumnsOrdered()
	var visibleColumns []string
	seenKeys := map[string]bool{}

	for _, col := range allVisibleColumns {
		parts := strings.SplitN(col, "__", 2)
		if len(parts) != 2 || parts[1] != "1" {
			continue
		}
		key := parts[0]
		if seenKeys[key] {
			continue
		}
		seenKeys[key] = true
		visibleColumns = append(visibleColumns, key)
	}

	writeCSVHeader(writer, filters, maxNote, visibleColumns)

	for bal := range balances {
		balance := balances[bal]
		var row []string
		cellMap := make(map[string]string)

		if contains(visibleColumns, "facility") {
			cellMap["facility"] = ""
			if balance.FacilityName.Valid {
				cellMap["facility"] = balance.FacilityName.String
			}
		}

		if contains(visibleColumns, "resident") {
			cellMap["resident"] = residentName(balance)
			cellMap["resident_id"] = ""
			if balance.ImportResidentID.Valid {
				cellMap["resident_id"] = balance.ImportResidentID.String
			}
		}

		if contains(visibleColumns, "payer_desc") {
			cellMap["payer_desc"] = ""
			if balance.PayerDesc.Valid {
				cellMap["payer_desc"] = balance.PayerDesc.String
			}
		}

		if contains(visibleColumns, "payer_type") {
			cellMap["payer_type"] = ""
			if balance.PayerTypeName.Valid {
				cellMap["payer_type"] = balance.PayerTypeName.String
			}
		}

		if contains(visibleColumns, "insurance") {
			cellMap["insurance"] = ""
			if balance.BalancesInsuranceCo.Valid {
				cellMap["insurance"] = balance.BalancesInsuranceCo.String
			}
		}

		if contains(visibleColumns, "admit_date") {
			residentAdmit, err := ConvertUint8ToString(balance.ResidentAdmit)
			if err != nil {
				cellMap["admit_date"] = ""
			} else {
				cellMap["admit_date"] = residentAdmit
			}
		}

		if contains(visibleColumns, "discharged_date") {
			residentDischargedDate, err := ConvertUint8ToString(balance.ResidentDischargedDate)
			if err != nil {
				cellMap["discharged_date"] = ""
			} else {
				cellMap["discharged_date"] = residentDischargedDate
			}
		}

		// Reordering the columns based on filters.GetVisibleColumnsOrdered()
		added := map[string]bool{}
		for _, col := range filters.GetVisibleColumnsOrdered() {
			parts := strings.SplitN(col, "__", 2)
			if len(parts) != 2 {
				continue
			}
			key := parts[0]

			if key == "resident" {
				if cell, ok := cellMap["resident"]; ok {
					row = append(row, cell)
				}
				// Manually adding resident_id if resident is present
				if cell, ok := cellMap["resident_id"]; ok {
					row = append(row, cell)
				}
				added["resident"] = true
				continue
			}
			if cell, ok := cellMap[key]; ok && !added[key] {
				row = append(row, cell)
				added[key] = true
			}
		}

		if contains(visibleColumns, "total") {
			row = append(row, formatBalance(balance.BalanceTotal))
		}

		if contains(visibleColumns, "bucket_subTotal") {
			row = append(row, formatBalance(balance.BucketSubTotal))
		}

		if contains(visibleColumns, "current") {
			row = append(row, formatBalance(balance.BalanceCurrent))
		}
		if contains(visibleColumns, "bucket_30") {
			row = append(row, formatBalance(balance.BalanceBucket30))
		}
		if contains(visibleColumns, "bucket_60") {
			row = append(row, formatBalance(balance.BalanceBucket60))
		}
		if contains(visibleColumns, "bucket_90") {
			row = append(row, formatBalance(balance.BalanceBucket90))
		}
		if contains(visibleColumns, "bucket_120") {
			row = append(row, formatBalance(balance.BalanceBucket120))
		}
		if contains(visibleColumns, "bucket_150") {
			row = append(row, formatBalance(balance.BalanceBucket150))
		}
		if contains(visibleColumns, "bucket_180") {
			row = append(row, formatBalance(balance.BalanceBucket180))
		}
		if contains(visibleColumns, "bucket_210") {
			row = append(row, formatBalance(balance.BalanceBucket210))
		}
		if contains(visibleColumns, "bucket_240") {
			row = append(row, formatBalance(balance.BalanceBucket240))
		}
		if contains(visibleColumns, "bucket_270") {
			row = append(row, formatBalance(balance.BalanceBucket270))
		}
		if contains(visibleColumns, "bucket_300") {
			row = append(row, formatBalance(balance.BalanceBucket300))
		}
		if contains(visibleColumns, "bucket_330") {
			row = append(row, formatBalance(balance.BalanceBucket330))
		}
		if contains(visibleColumns, "bucket_360") {
			row = append(row, formatBalance(balance.BalanceBucket360))
		}

		if filters.Is24Bucket {

			if contains(visibleColumns, "bucket_390") {
				row = append(row, formatBalance(balance.BalanceBucket390))
			}
			if contains(visibleColumns, "bucket_420") {
				row = append(row, formatBalance(balance.BalanceBucket420))
			}
			if contains(visibleColumns, "bucket_450") {
				row = append(row, formatBalance(balance.BalanceBucket450))
			}
			if contains(visibleColumns, "bucket_480") {
				row = append(row, formatBalance(balance.BalanceBucket480))
			}
			if contains(visibleColumns, "bucket_510") {
				row = append(row, formatBalance(balance.BalanceBucket510))
			}
			if contains(visibleColumns, "bucket_540") {
				row = append(row, formatBalance(balance.BalanceBucket540))
			}
			if contains(visibleColumns, "bucket_570") {
				row = append(row, formatBalance(balance.BalanceBucket570))
			}
			if contains(visibleColumns, "bucket_600") {
				row = append(row, formatBalance(balance.BalanceBucket600))
			}
			if contains(visibleColumns, "bucket_630") {
				row = append(row, formatBalance(balance.BalanceBucket630))
			}
			if contains(visibleColumns, "bucket_660") {
				row = append(row, formatBalance(balance.BalanceBucket660))
			}
			if contains(visibleColumns, "bucket_690") {
				row = append(row, formatBalance(balance.BalanceBucket690))
			}
		}

		count := 0
		user_notes_counter := map[string]int{}

		allNotes := balanceNotes[balance.BalanceID]
		sort.Slice(allNotes, func(i, j int) bool {
			iTimeStamp := ConvertDateStringToTimestamp(allNotes[i].CreatedDate, "1/2/2006 15:04")
			jTimeStamp := ConvertDateStringToTimestamp(allNotes[j].CreatedDate, "1/2/2006 15:04")

			return jTimeStamp < iTimeStamp
		})

		for _, note := range allNotes {
			if int(filters.ReportMaxUserNote) != -1 && user_notes_counter[note.NoteOwner] >= int(filters.ReportMaxUserNote) {
				continue
			} else {
				user_notes_counter[note.NoteOwner]++
			}

			if int(filters.ReportMaxNote) != -1 && count >= int(filters.ReportMaxNote) {
				break
			}

			if note.Type == "Resident Notes" {
				note.Type = "Patient Notes"
			}

			cleanedNote := ""
			if note.Text != "" {
				cleanedNote = misc.RemoveTags(note.Text)
			}
			row = append(row, cleanedNote)
			row = append(row, note.NoteOwner)
			row = append(row, note.Type)

			row = append(row, ConvertDateStringToTimestampWithTimezone(note.CreatedDate, "1/2/2006 15:04", filters.Timezone))

			count++
		}
		writer.Write(row)
		writer.Flush()
	}
	balances = []Balance{}
}

func GetCSVFile(db *sql.DB, filters string, companyId string, userId string) (csvData []byte, filename string) {
	var filtersDecodes Filters
	var csvContent bytes.Buffer
	csvContent.Reset()

	err := json.Unmarshal([]byte(filters), &filtersDecodes)
	if err != nil {
		misc.LogError(
			"Error un-marshalling filters:",
			map[string]interface{}{
				"error":   err,
				"filters": filters,
			},
		)
	}

	err = json.Unmarshal([]byte(filters), &filtersDecodes.Extras)
	if err != nil {
		misc.LogError("Error unmarshalling extra fields:",
			map[string]interface{}{
				"error":   err,
				"filters": filters,
			},
		)
	}

	filtersSQL := filtersDecodes.GetFilters(
		db,
		companyId,
		userId,
	)

	filtersDecodes.IsDataRelay = filtersDecodes.isDataRelay(db, companyId)
	bucketJoin := filtersDecodes.getBucketDetailJoin()
	orderBySQL := filtersDecodes.GetOrderBy(
		db,
		companyId,
	)

	balancesIds, residentsIds, residentBalanceMap := getBalanceResidentIds(db, companyId, filtersSQL, bucketJoin, filtersDecodes)

	facilitiesString := generateFacilitiesString(filtersDecodes.Facilities, db)

	formattedTime := getCurrentTime()

	header1 := []string{
		fmt.Sprintf("AR Aging (%s)", formattedTime), "", "", "", "Powered by ARproactive.com Workflows Automation", "", "", "", "", "", "", "", "", "", "", "",
	}
	header2 := []string{
		fmt.Sprintf("Facility selected: %s", facilitiesString),
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
	}
	header3 := []string{
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
	}

	writer := csv.NewWriter(&csvContent)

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

	queryToCSV(db, getModifiedQuery(balancesIds, orderBySQL, filtersDecodes), filtersDecodes, writer, balancesIds, residentsIds, residentBalanceMap)

	return csvContent.Bytes(), fmt.Sprintf("AR_Aging-%s.csv", getCurrentTimeForFileName())
}

func GetExcelFile(db *sql.DB, filters string, companyId string, userId string) (excelFileResponse []byte, filename string) {
	var filtersDecodes Filters

	err := json.Unmarshal([]byte(filters), &filtersDecodes)
	if err != nil {
		misc.LogError("Error un-marshalling filters:", map[string]interface{}{
			"error":   err,
			"filters": filters,
		})
	}

	err = json.Unmarshal([]byte(filters), &filtersDecodes.Extras)
	if err != nil {
		misc.LogError("Error unmarshalling extra fields:", map[string]interface{}{
			"error":   err,
			"filters": filters,
		})
	}

	filtersSQL := filtersDecodes.GetFilters(
		db,
		companyId,
		userId,
	)
	filtersDecodes.IsDataRelay = filtersDecodes.isDataRelay(db, companyId)

	orderBySQL := filtersDecodes.GetOrderBy(
		db,
		companyId,
	)

	bucketJoin := filtersDecodes.getBucketDetailJoin()
	balancesIds, residentsIds, residentBalanceMap := getBalanceResidentIds(db, companyId, filtersSQL, bucketJoin, filtersDecodes)

	allColumnsMappings = getExcelColumnMapping(filtersDecodes)

	excelFile := excelize.NewFile()
	if err != nil {
		misc.LogError("Error creating excel file:", err)
	}

	sheetName := "AR Aging"
	defaultSheet := excelFile.GetSheetName(0)
	excelFile.SetSheetName(defaultSheet, sheetName)

	streamWriter, err := excelFile.NewStreamWriter(sheetName)
	if err != nil {
		misc.LogError("Error creating stream writer:", err)
	}

	colorsHexs := queryToExcel(
		db,
		getModifiedQuery(balancesIds, orderBySQL, filtersDecodes),
		filtersDecodes,
		streamWriter,
		excelFile,
		balancesIds,
		residentsIds,
		residentBalanceMap,
		allColumnsMappings,
	)

	// New sheet for color labels
	colorLabelSheet := "Color Label Legend"
	excelFile.NewSheet(colorLabelSheet)
	colorSheetStreamWriter, err := excelFile.NewStreamWriter(colorLabelSheet)
	if err != nil {
		log.Fatal("StreamWriter error:", err)
	}

	queryForColors(db, companyId, colorsHexs, colorSheetStreamWriter, excelFile)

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

	if err := colorSheetStreamWriter.Flush(); err != nil {
		log.Fatalf("Error flushing color sheet stream: %v", err)
	}

	var buf []byte
	var buffer *bytes.Buffer
	if buffer, err = excelFile.WriteToBuffer(); err != nil {
		log.Printf("Error writing excel file to buffer: %v", err)
	}

	excelFileReopened, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
	if err != nil {
		log.Fatalf("Reopen failed: %v", err)
	}

	colorLabelNoteCol := "J1"
	excelFileReopened = applyVisibleColumns(excelFileReopened)
	excelFileReopened.SetCellRichText(excelFileReopened.GetSheetName(0), colorLabelNoteCol, []excelize.RichTextRun{
		{
			Text: "Note: ",
			Font: &excelize.Font{
				Bold: true,
			},
		},
		{
			Text: "open the \"Color Label Legend\" tab to see what each color means.",
		},
	})

	styleID, err := excelFileReopened.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Vertical:   "center",
			Horizontal: "left",
		},
	})
	if err != nil {
		log.Printf("Error creating style: %v", err)
	}
	err = excelFileReopened.SetCellStyle(excelFileReopened.GetSheetName(0), colorLabelNoteCol, colorLabelNoteCol, styleID)
	if err != nil {
		log.Printf("Error setting style: %v", err)
	}

	excelFileReopened.SetColWidth(colorLabelSheet, "A", "A", 15)
	excelFileReopened.SetColWidth(colorLabelSheet, "B", "B", 30)

	err = excelFileReopened.AutoFilter(colorLabelSheet, "A1:B1", []excelize.AutoFilterOptions{})
	if err != nil {
		misc.LogError("Error setting auto filter", err)
	}

	finalBuf, err := excelFileReopened.WriteToBuffer()
	if err != nil {
		log.Fatalf("Error writing final buffer: %v", err)
	}

	buf = finalBuf.Bytes()

	return buf, fmt.Sprintf("AR_Aging-%s.xlsx", getCurrentTimeForFileName())
}

func applyVisibleColumns(file *excelize.File) *excelize.File {
	sheetName := file.GetSheetName(0)
	for _, col := range allColumnsMappings {
		if col.ExcelCol != "" {
			file.SetColVisible(sheetName, col.ExcelCol, col.IsVisible)
		}
	}
	return file
}

func getExcelColumnMapping(filters Filters) []ExcelColumnMapping {
	allColumns := []ExcelColumnMapping{
		{"Facility Name", "facility", "", 1, false, 17.5},
		{"Patient Name", "resident", "", 1, false, 20},
		{"ID", "resident", "", 1, false, 11},
		{"Payer Description", "payer_desc", "", 1, false, 26.8},
		{"Payer Type", "payer_type", "", 1, false, 14.3},
		{"Insurance", "insurance", "", 1, false, 20},
		{"Admit Date", "admit_date", "", 1, false, 12.3},
		{"Discharged Date", "discharged_date", "", 1, false, 12.3},
		{"Total", "total", "", 1, false, 12.3},
		{"Bucket SubTotal", "bucket_subTotal", "", 1, false, 12.3},
		{"Current", "current", "", 1, false, 12.3},
		{"30 Days", "bucket_30", "", 1, false, 12.3},
		{"60 Days", "bucket_60", "", 1, false, 12.3},
		{"90 Days", "bucket_90", "", 1, false, 12.3},
		{"120 Days", "bucket_120", "", 1, false, 12.3},
		{"150 Days", "bucket_150", "", 1, false, 12.3},
		{"180 Days", "bucket_180", "", 1, false, 12.3},
		{"210 Days", "bucket_210", "", 1, false, 12.3},
		{"240 Days", "bucket_240", "", 1, false, 12.3},
		{"270 Days", "bucket_270", "", 1, false, 12.3},
		{"300 Days", "bucket_300", "", 1, false, 12.3},
		{"330 Days", "bucket_330", "", 1, false, 12.3},
		{"360 Days", "bucket_360", "", 1, false, 12.3},
	}

	if filters.Is24Bucket {
		allColumns = append(allColumns,
			ExcelColumnMapping{"390 Days", "bucket_390", "", 1, false, 12.3},
			ExcelColumnMapping{"420 Days", "bucket_420", "", 1, false, 12.3},
			ExcelColumnMapping{"450 Days", "bucket_450", "", 1, false, 12.3},
			ExcelColumnMapping{"480 Days", "bucket_480", "", 1, false, 12.3},
			ExcelColumnMapping{"510 Days", "bucket_510", "", 1, false, 12.3},
			ExcelColumnMapping{"540 Days", "bucket_540", "", 1, false, 12.3},
			ExcelColumnMapping{"570 Days", "bucket_570", "", 1, false, 12.3},
			ExcelColumnMapping{"600 Days", "bucket_600", "", 1, false, 12.3},
			ExcelColumnMapping{"630 Days", "bucket_630", "", 1, false, 12.3},
			ExcelColumnMapping{"660 Days", "bucket_660", "", 1, false, 12.3},
			ExcelColumnMapping{"690 Days", "bucket_690", "", 1, false, 12.3},
		)
	}

	// Create a map to track visibility and order of columns
	visibleMap := map[string]bool{}
	orderKeys := []string{}
	for _, entry := range filters.GetVisibleColumnsOrdered() {
		parts := strings.SplitN(entry, "__", 2)
		if len(parts) == 2 {
			key := parts[0]
			visibleMap[key] = parts[1] == "1"
			if !contains(orderKeys, key) {
				orderKeys = append(orderKeys, key)
			}
		}
	}

	// Sort orderKeys to maintain consistent order
	letterCounter := 1
	for _, key := range orderKeys {
		for i := range allColumns {
			if allColumns[i].HeaderKey == key {
				letter, _ := excelize.ColumnNumberToName(letterCounter)
				allColumns[i].ExcelCol = letter
				allColumns[i].ColRange = letterCounter
				allColumns[i].IsVisible = visibleMap[key]
				letterCounter++
			}
		}
	}
	return allColumns
}

func createStyle(f *excelize.File, style *excelize.Style) int {
	styleID, err := f.NewStyle(style)
	if err != nil {
		misc.LogError("Error creating style", err)
		return 0
	}
	return styleID
}

func writeCSVHeader(writer *csv.Writer, filters Filters, maxNote int, visibleColumns []string) {
	header := getCsvHeader(
		excelFileType,
		filters.BucketSubTotal == "true",
		strings.Split(filters.HiddenBuckets, ","),
		filters.Is24Bucket,
		visibleColumns,
	)
	reportMaxNote := int(filters.ReportMaxNote)

	if maxNote > 0 {
		if maxNote > reportMaxNote && reportMaxNote != -1 {
			maxNote = reportMaxNote
		}
		for i := 0; i < maxNote; i++ {
			header = append(header, fmt.Sprintf("Note %d", i+1))
			header = append(header, fmt.Sprintf("Note Owner %d", i+1))
			header = append(header, fmt.Sprintf("Note Type %d", i+1))
			header = append(header, fmt.Sprintf("Note Date %d", i+1))
		}
	}

	if err := writer.Write(header); err != nil {
		misc.LogError(
			"Error writing header to CSV",
			err,
		)
	}
}

func writeExcelHeader(excelFile *excelize.File, streamWriter *excelize.StreamWriter, filters Filters, maxNote int, facilitiesString string, allColumnsMappings []ExcelColumnMapping) {
	formattedTime := getCurrentTime()
	stylizedHeaders := []interface{}{}
	reportMaxNote := int(filters.ReportMaxNote)

	facilitiesRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("Facility selected: %s", facilitiesString),
		},
	}

	headers := getExcelHeader(
		excelFileType,
		filters.Is24Bucket,
		filters.GetVisibleColumnsOrdered(),
	)

	topHeaderStylizedRow := []interface{}{
		excelize.Cell{
			Value: fmt.Sprintf("AR Aging (%s)", formattedTime),
			StyleID: createStyle(excelFile, &excelize.Style{
				Font: &excelize.Font{
					Bold: true,
					Size: 14,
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
	}

	// Adjust column widths based on Column Mappings
	for _, col := range allColumnsMappings {
		err := streamWriter.SetColWidth(col.ColRange, col.ColRange, col.Width)
		if err != nil {
			misc.LogError("Error setting column width:",
				map[string]interface{}{"column": col.ExcelCol, "header": col.HeaderKey, "error": err})
		}
	}

	if maxNote > 0 {
		if (maxNote > reportMaxNote) && (reportMaxNote != -1) {
			maxNote = reportMaxNote
		}
		for i := 0; i < maxNote; i++ {
			err := streamWriter.SetColWidth(len(headers)+i*4+1, len(headers)+i*4+1, 50)
			if err != nil {
				misc.LogError("Error setting column width:", map[string]interface{}{"error": err})
			}

			err = streamWriter.SetColWidth(len(headers)+i*4+2, len(headers)+i*4+2, 20)
			if err != nil {
				misc.LogError("Error setting column width:", map[string]interface{}{"error": err})
			}

			err = streamWriter.SetColWidth(len(headers)+i*4+3, len(headers)+i*4+3, 20)
			if err != nil {
				misc.LogError("Error setting column width:", map[string]interface{}{"error": err})
			}

			err = streamWriter.SetColWidth(len(headers)+i*4+4, len(headers)+i*4+4, 25)
			if err != nil {
				misc.LogError("Error setting column width:", map[string]interface{}{"error": err})
			}
		}
	}

	excelFile.SetPanes(excelFile.GetSheetName(0), &excelize.Panes{
		ActivePane:  "bottomRight",
		XSplit:      3,
		YSplit:      4,
		TopLeftCell: "D5",
		Freeze:      true,
		Split:       false,
	})

	err := streamWriter.SetRow("A1", topHeaderStylizedRow, excelize.RowOpts{
		Height: 25,
	})
	if err != nil {
		misc.LogError("Error setting row A1", map[string]interface{}{"error": err})
	}

	err = streamWriter.SetRow("A2", facilitiesRow)
	if err != nil {
		misc.LogError("Error setting row A2", map[string]interface{}{"error": err})
	}

	err = streamWriter.SetRow("A3", []interface{}{
		excelize.Cell{Value: ""},
	})
	if err != nil {
		misc.LogError("Error setting row A3", map[string]interface{}{"error": err})
	}

	err = streamWriter.MergeCell("A1", "C1")
	if err != nil {
		misc.LogError("Error merging cells", map[string]interface{}{"error": err})
	}

	err = streamWriter.MergeCell("E1", "G1")
	if err != nil {
		misc.LogError("Error merging cells", map[string]interface{}{"error": err})
	}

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

	excelFile.SetColStyle(excelFile.GetSheetName(0), "I:AG", createStyle(excelFile, &excelize.Style{
		NumFmt: 165,
	}))

	for _, header := range headers {
		stylizedHeaders = append(stylizedHeaders, excelize.Cell{
			Value:   header,
			StyleID: headRowStyle,
		})
	}

	if maxNote > 0 {
		if (maxNote > reportMaxNote) && (reportMaxNote != -1) {
			maxNote = reportMaxNote
		}
		for i := 0; i < maxNote; i++ {
			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   fmt.Sprintf("Note %d", i+1),
				StyleID: headRowStyle,
			})

			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   fmt.Sprintf("Note Owner %d", i+1),
				StyleID: headRowStyle,
			})

			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   fmt.Sprintf("Note Type %d", i+1),
				StyleID: headRowStyle,
			})

			stylizedHeaders = append(stylizedHeaders, excelize.Cell{
				Value:   fmt.Sprintf("Note Date %d", i+1),
				StyleID: headRowStyle,
			})
		}
	}

	err = streamWriter.SetRow("A4", stylizedHeaders, excelize.RowOpts{
		Height: 30,
	})
	if err != nil {
		misc.LogError("Error setting row", err)
	}

	maxColumn, err := excelize.ColumnNumberToName(len(stylizedHeaders))
	if err != nil {
		misc.LogError("Error converting column number to name", err)
	}

	err = excelFile.AutoFilter(excelFile.GetSheetName(0), "A4:"+maxColumn+"4", []excelize.AutoFilterOptions{})
	if err != nil {
		misc.LogError("Error setting auto filter", err)
	}

}

func getCurrentTime() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")

	if loc == nil {
		loc = time.UTC
	}

	if err != nil {
		misc.LogError("Error loading location", err)
	}

	formattedTime := currentTime.In(loc).Format("1/2/2006, 3:04pm CST")
	return formattedTime
}

func getCurrentTimeForFileName() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		misc.LogError("Error loading location", err)
	}

	if loc == nil {
		loc = time.UTC
	}

	formattedTime := currentTime.In(loc).Format("01-02-2006 15-04-05")

	return formattedTime
}



func getCSTTimeText(utcTime string) string {
	t, err := time.Parse("1/2/2006 15:04", utcTime)
	if err != nil {
		return "Invalid time format"
	}

	location, err := time.LoadLocation("America/Chicago")
	if err != nil {
		return "Failed to load CST location"
	}

	cstTime := t.In(location)

	return cstTime.Format("1/2/2006, 3:04pm CST")
}