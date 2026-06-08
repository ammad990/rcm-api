package handlers

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
	"github.com/xuri/excelize/v2"
)

func getHeaders(fileType string) map[string][]string {
	var patientIDHeader string
	if fileType == csvFileType {
		patientIDHeader = "Patient \n ID"
	} else {
		patientIDHeader = "Patient \r\n ID"
	}
	return map[string][]string{
		"facility":        {"Facility Name"},
		"resident":        {"Patient", patientIDHeader},
		"payer_desc":      {"Payer Name"},
		"payer_type":      {"Payer Type"},
		"insurance":       {"Insurance"},
		"admit_date":      {"Admit Date"},
		"discharged_date": {"DC Date"},
	}
}

func getExcelHeader(fileType string, is24Bucket bool, visibleColumns []string) []string {
	months := 13
	if is24Bucket {
		months = 24
	}
	last24Months := generateLast24Months(months)

	columnKeyToLabels := getHeaders(fileType)

	// Final reordered column headers
	var finalHeaders []string

	// Just use order of visibleColumns (ignore __1/__0 values)
	for _, col := range visibleColumns {
		parts := strings.SplitN(col, "__", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		if labels, ok := columnKeyToLabels[key]; ok {
			finalHeaders = append(finalHeaders, labels...)
		}
	}

	rootColumns := append(finalHeaders, "Balance")

	subtotalColumn := []string{"Buckets \r\n Subtotal"}

	bucketColumns := generateBucketColumns(last24Months, fileType)

	rootColumns = append(rootColumns, subtotalColumn...)

	return append(rootColumns, bucketColumns...)
}

func getCsvHeader(filetype string, isSubtotalVisible bool, hiddenColumns []string, is24Bucket bool, visibleColumns []string) []string {
	months := 13
	if is24Bucket {
		months = 24
	}
	last24Months := generateLast24Months(months)

	columnKeyToLabels := getHeaders(filetype)

	var finalHeaders []string
	for _, col := range visibleColumns {
		if labels, ok := columnKeyToLabels[col]; ok {
			finalHeaders = append(finalHeaders, labels...)
		}
	}

	rootColumns := finalHeaders

	if contains(visibleColumns, "total") {
		rootColumns = append(rootColumns, "Balance")
	}

	var subtotalColumn []string

	if contains(visibleColumns, "bucket_subTotal") {
		subtotalColumn = []string{"Buckets \n Subtotal"}
	}

	bucketColumns := generateCSVBucketColumns(last24Months, hiddenColumns, visibleColumns)

	if isSubtotalVisible && contains(visibleColumns, "bucket_subTotal") {
		rootColumns = append(rootColumns, subtotalColumn...)
	}

	rootColumns = append(rootColumns, bucketColumns...)
	return rootColumns
}

func generateCSVBucketColumns(last24Months []string, hiddenColumns []string, visibleColumns []string) []string {
	lineBreak := "\n"
	bucketColumns := []string{}

	if !contains(hiddenColumns, "current") {
		bucketColumns = append(bucketColumns, "Current "+lineBreak+last24Months[0])
	}

	for i := 1; i < len(last24Months); i++ {
		days := i * 30
		if !contains(visibleColumns, fmt.Sprintf("bucket_%d", days)) {
			continue
		}

		if i == len(last24Months)-1 {
			bucketColumns = append(bucketColumns, fmt.Sprintf("Bucket %d+ ", days)+lineBreak+last24Months[len(last24Months)-1])
		} else {
			bucketColumns = append(bucketColumns, fmt.Sprintf("Bucket %d %s%s", days, lineBreak, last24Months[i]))
		}
	}
	return bucketColumns
}

func generateLast24Months(count int) []string {
	var months []string
	for i := 0; i < count; i++ {
		months = append(months, time.Now().AddDate(0, -i, 0).Format("Jan`06"))
	}
	return months
}

func getBucketColumnMonth(bucket string) string {
	if bucket == "" {
		return ""
	}

	months := generateLast24Months(24)
	if bucket == "current" {
		return months[0]
	}
	bucketInt := strings.Split(bucket, "_")[1]

	bucketIntValue, err := strconv.Atoi(bucketInt)
	if err != nil {
		return ""
	}

	return months[bucketIntValue/30]
}

func generateBucketColumns(last24Months []string, fileType string) []string {
	var lineBreak string
	if fileType == csvFileType {
		lineBreak = "\n"
	} else {
		lineBreak = "\r\n"
	}
	bucketColumns := []string{}

	bucketColumns = append(bucketColumns, "Current "+lineBreak+last24Months[0])

	for i := 1; i < len(last24Months); i++ {
		days := i * 30

		if i == len(last24Months)-1 {
			bucketColumns = append(bucketColumns, fmt.Sprintf("Bucket %d+ ", days)+lineBreak+last24Months[len(last24Months)-1])
		} else {
			bucketColumns = append(bucketColumns, fmt.Sprintf("Bucket %d %s%s", days, lineBreak, last24Months[i]))
		}
	}
	return bucketColumns
}

func ConvertStringToIntSlice(input string) []int {
	if input == "" {
		return make([]int, 0)
	}

	strArray := strings.Split(input, ",")
	intArray := make([]int, 0, len(strArray))

	for _, s := range strArray {
		trimmed := strings.TrimSpace(s)

		num, err := strconv.Atoi(trimmed)
		if err != nil {
			return make([]int, 0)
		}

		intArray = append(intArray, num)
	}

	return intArray
}

func ConvertStringToDateSlice(input string) []string {
	if input == "" {
		return make([]string, 0)
	}

	dateArray := strings.Split(input, ",")

	return dateArray
}

func ConvertUint8ToString(input interface{}) (string, error) {
	if bytes, ok := input.([]uint8); ok {
		return string(bytes), nil
	}

	if input == nil {
		return "", nil
	}

	if t, ok := input.(time.Time); ok {
		return t.Format("2006-01-02"), nil
	}

	if i, ok := input.(int); ok {
		return strconv.Itoa(i), nil
	}

	return "", fmt.Errorf("input is not of type []uint8, but %T", input)
}

func hexToRGB(hex string) (float64, float64, float64, error) {
	hex = strings.TrimPrefix(hex, "#")

	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return 0, 0, 0, err
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return 0, 0, 0, err
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return 0, 0, 0, err
	}

	return float64(r) / 255, float64(g) / 255, float64(b) / 255, nil
}

func luminance(r, g, b float64) float64 {
	adjust := func(c float64) float64 {
		if c <= 0.03928 {
			return c / 12.92
		}
		return ((c + 0.055) / 1.055) * ((c + 0.055) / 1.055) * ((c + 0.055) / 1.055)
	}

	return 0.2126*adjust(r) + 0.7152*adjust(g) + 0.0722*adjust(b)
}

func bestTextColorForBackground(hex string) string {
	r, g, b, err := hexToRGB(hex)
	if err != nil {
		return "#000000"
	}

	lum := luminance(r, g, b)

	if lum >= 0.5 {
		return "#000000"
	}
	return "#ffffff"
}

func ConvertDateStringToTimestamp(dateString string, format string) float64 {
	if dateString == "" {
		return 0
	}

	t, err := time.Parse(format, dateString)
	if err != nil {
		misc.LogError("Error in parsing date string to timestamp", err)
		return 0
	}

	return float64(t.Unix())/86400 + 25569
}

func GetUniqueValues(input []string) []string {
	seen := make(map[string]bool)
	res := make([]string, 0, len(input))

	for _, v := range input {
		if !seen[v] {
			seen[v] = true
			res = append(res, v)
		}
	}
	return res
}

func ConvertDateStringToTimestampWithTimezone(dateString string, format string, timezone string) string {
	if dateString == "" {
		return ""
	}

	t, err := time.ParseInLocation(format, dateString, time.UTC)
	if err != nil {
		misc.LogError("Error parsing date string in UTC", err)
		return ""
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		misc.LogError("Invalid timezone", err)
		return ""
	}

	localTime := t.In(loc)

	timestamp := fmt.Sprintf("%s %s", localTime.Format("1/2/2006 3:04 pm"), getCSTDiff(timezone))

	return timestamp
}

func getCSTDiff(timezone string) string {
	providedTZ, err := time.LoadLocation(timezone)
	if err != nil {
		panic(err)
	}

	cst, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}

	now := time.Now()

	_, offsetProvided := now.In(providedTZ).Zone()
	_, offsetCST := now.In(cst).Zone()

	diff := (offsetProvided - offsetCST) / 3600

	if diff > 0 {
		return fmt.Sprintf("CST+%d", diff)
	} else if diff < 0 {
		return fmt.Sprintf("CST%d", diff)
	}
	return "CST"
}

func addNotesAsCommentOnCell(
	f *excelize.File,
	cell string,
	notes []CompactNote,
) {
	sheetName := f.GetSheetName(0)
	baseWidth := 300

	if len(notes) > 0 {
		text := "Notes:\n\n"
		richText := []excelize.RichTextRun{
			{
				Text: text,
				Font: &excelize.Font{
					Color: "#000000",
					Size:  12,
				},
			},
		}
		for noteIndex := range notes {
			note := notes[noteIndex]
			message := removeTags(note.Text)
			richText = append(richText,
				excelize.RichTextRun{
					Text: message,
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
						Size:  10,
					},
				},
				excelize.RichTextRun{Text: "\n"},
			)
			text += fmt.Sprintf("%s\n(%s, %s)\n", message, note.NoteOwner, note.CreatedDate)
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

func removeTags(str string) string {
	decodedStr := html.UnescapeString(str)
	toRemove := []string{"&nbsp;", "\x08"}
	for _, remove := range toRemove {
		decodedStr = strings.ReplaceAll(decodedStr, remove, " ")
	}
	re := regexp.MustCompile(`<.*?>`)
	cleanedStr := re.ReplaceAllString(decodedStr, "")
	cleanedStr = strings.ReplaceAll(cleanedStr, "\n", " ")
	cleanedStr = strings.ReplaceAll(cleanedStr, "\r", " ")
	cleanedStr = regexp.MustCompile(`\s+`).ReplaceAllString(cleanedStr, " ")
	cleanedStr = strings.TrimSpace(cleanedStr)
	cleanedStr = strings.ReplaceAll(cleanedStr, `"`, `""`)
	cleanedStr = insertSoftBreaks(cleanedStr, 80)
	return cleanedStr
}

func insertSoftBreaks(s string, maxLen int) string {
	var result strings.Builder
	for len(s) > maxLen {
		result.WriteString(s[:maxLen] + "\n")
		s = s[maxLen:]
	}
	result.WriteString(s)
	return result.String()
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

func getExcelCellByHeaderKey(columns []ExcelColumnMapping, key string) string {
	for _, col := range columns {
		if col.HeaderKey == key {
			return col.ExcelCol
		}
	}
	return ""
}
