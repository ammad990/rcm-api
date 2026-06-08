package workflows

import (
	"fmt"
	"html"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var columns = map[string]string{
	"employee":        "Employee",
	"company":         "Company",
	"facility":        "Facility",
	"resident":        "Patient",
	"resident_id":     "ID",
	"payer_name":      "Payer Name",
	"payer_type":      "Payer Type",
	"detail":          "Workflow detail",
	"due_date":        "Due Date",
	"total":           "Bucket Amount",
	"workflow_bucket": "Bucket",
	"bucket_date":     "Bucket date",
}

var orderColumns = []string{
	"employee",
	"company",
	"facility",
	"resident",
	"resident_id",
	"detail",
	"due_date",
	"payer_name",
	"payer_type",

	"total",
	"workflow_bucket",
	"bucket_date",
}

func getVisibleColumnsInOrder(visibleColumns []string) []string {
	orderedVisibleColumns := []string{}
	visibleColumnsMap := make(map[string]bool)

	for _, column := range visibleColumns {
		visibleColumnsMap[column] = true
	}

	for _, column := range orderColumns {
		if visibleColumnsMap[column] {
			orderedVisibleColumns = append(orderedVisibleColumns, column)
		}
	}

	return orderedVisibleColumns
}

func getHeader(filters Filters) []string {
	rootColumns := []string{}
	orderColumns := getVisibleColumnsInOrder(filters.VisibleColumns)

	for _, column := range orderColumns {
		if columns[column] == "" {
			continue
		}

		if column == "total" {
			if filters.WorkFlowTemplate.AttachedTo != AttachedToBucket {
				rootColumns = append(rootColumns, "AR Amount ($)")
			} else {
				rootColumns = append(rootColumns, columns["total"])
			}
			continue
		}

		if column == "resident" {
			rootColumns = append(rootColumns, columns["resident"])
			rootColumns = append(rootColumns, columns["resident_id"])
			continue
		} else {
			rootColumns = append(rootColumns, columns[column])
			continue
		}
	}

	return rootColumns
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

func LogData(data interface{}) {
	file, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()
	log.SetOutput(file)

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Printf("Logged Data: %+v\n", data)
}

func logError(message string, data interface{}) {
	file, err := os.OpenFile("error.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()
	log.SetOutput(file)

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Printf("Error: %s\n", message)
	log.Printf("Detail: %+v\n", data)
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

	return cleanedStr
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
		logError("Error in parsing date string to timestamp", err)
		return 0
	}

	return float64(t.Unix())/86400 + 25569
}

func getCurrentTime() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		logError("Error loading location", err)
		loc = time.UTC
	}

	formattedTime := currentTime.In(loc).Format("1/2/2006, 3:04pm CST")
	return formattedTime
}

func getCurrentTimeForFileName() string {
	currentTime := time.Now()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		logError("Error loading location", err)
		loc = time.UTC
	}

	formattedTime := currentTime.In(loc).Format("01-02-2006 15-04-05")
	return formattedTime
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

func unique(intSlice []int) []int {
	keys := make(map[int]bool)
	list := []int{}
	for _, entry := range intSlice {
		if _, exists := keys[entry]; !exists {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}
