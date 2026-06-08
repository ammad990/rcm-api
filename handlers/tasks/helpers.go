package taskInbox

import (
	"fmt"
	"html"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

var columns = map[string]string{
	"facility": "Facility",
	"workflow": "Workflow",
	// "createdby":   "Created By",
	"owner":                   "Assigned to",
	"resident":                "Patient",
	"resident_birth_date":     "Patient \n DOB",
	"resident_id":             "Patient ID",
	"admit_date":              "Admit Date",
	"discharged_date":         "Discharge Date",
	"medicaid_id":             "Medicaid ID",
	"medicare_beneficiary_id": "MBI",
	"detail":                  "Detail",
	"task":                    "Task \r\n (click below to open the Task)",
	"description":             "How to do this Task",
	"status_code":             "Status",
	"due_date":                "Due Date",
	"create_date":             "Create Date",
	"association":             "Associated with",
	"total":                   "AR ($)",
	"current":                 "Current",
	"bucket_30":               "Bucket 30",
	"bucket_60":               "Bucket 60",
	"bucket_90":               "Bucket 90",
	"bucket_120":              "Bucket 120",
	"bucket_150":              "Bucket 150",
	"bucket_180":              "Bucket 180",
	"bucket_210":              "Bucket 210",
	"bucket_240":              "Bucket 240",
	"bucket_270":              "Bucket 270",
	"bucket_300":              "Bucket 300",
	"bucket_330":              "Bucket 330",
	"bucket_360":              "Bucket 360",
	"bucket_390":              "Bucket 390",
	"bucket_420":              "Bucket 420",
	"bucket_450":              "Bucket 450",
	"bucket_480":              "Bucket 480",
	"bucket_510":              "Bucket 510",
	"bucket_540":              "Bucket 540",
	"bucket_570":              "Bucket 570",
	"bucket_600":              "Bucket 600",
	"bucket_630":              "Bucket 630",
	"bucket_660":              "Bucket 660",
	"bucket_690":              "Bucket 690",
}

var orderColumns = []string{
	"facility",
	"workflow",
	"owner",
	"resident",
	"detail",
	"task",
	"description",
	"status_code",
	"inbox_bulkUpdate",
	"due_date",
	"create_date",
	"association",
	"total",
	"current",
	"bucket_30",
	"bucket_60",
	"bucket_90",
	"bucket_120",
	"bucket_150",
	"bucket_180",
	"bucket_210",
	"bucket_240",
	"bucket_270",
	"bucket_300",
	"bucket_330",
	"bucket_360",
	"bucket_390",
	"bucket_420",
	"bucket_450",
	"bucket_480",
	"bucket_510",
	"bucket_540",
	"bucket_570",
	"bucket_600",
	"bucket_630",
	"bucket_660",
	"bucket_690",
}

var columnsWidth = map[string]float64{
	"facility":                30,
	"workflow":                30,
	"owner":                   30,
	"resident":                15,
	"resident_birth_date":     20,
	"resident_id":             20,
	"admit_date":              20,
	"discharged_date":         20,
	"medicaid_id":             20,
	"medicare_beneficiary_id": 20,
	"detail":                  40,
	"task":                    35,
	"description":             50,
	"status_code":             20,
	"due_date":                20,
	"create_date":             20,
	"association":             20,

	"total":      20,
	"current":    20,
	"bucket_30":  20,
	"bucket_60":  20,
	"bucket_90":  20,
	"bucket_120": 20,
	"bucket_150": 20,
	"bucket_180": 20,
	"bucket_210": 20,
	"bucket_240": 20,
	"bucket_270": 20,
	"bucket_300": 20,
	"bucket_330": 20,
	"bucket_360": 20,
	"bucket_390": 20,
	"bucket_420": 20,
	"bucket_450": 20,
	"bucket_480": 20,
	"bucket_510": 20,
	"bucket_540": 20,
	"bucket_570": 20,
	"bucket_600": 20,
	"bucket_630": 20,
	"bucket_660": 20,
	"bucket_690": 20,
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
	orderColumns := filters.VisibleColumns

	bucketColumns := misc.GenerateBucketColumns(misc.ExcelFileType, []string{})
	for _, column := range orderColumns {
		if columns[column] == "" {
			continue
		}

		if strings.Contains(column, "bucket") || column == "current" {
			rootColumns = append(rootColumns, bucketColumns[column])
			continue
		}

		if column == "resident" {
			rootColumns = append(rootColumns, columns["resident"])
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

func adjustTaskColor(taskColor string) string {
	r := int(255 - float64(255-hexToDec(taskColor[1:3]))*0.12)
	g := int(255 - float64(255-hexToDec(taskColor[3:5]))*0.12)
	b := int(255 - float64(255-hexToDec(taskColor[5:7]))*0.12)

	r = clamp(r, 0, 255)
	g = clamp(g, 0, 255)
	b = clamp(b, 0, 255)

	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func getTaskColor(taskColor string, ownerID string, currentUserId string) (color string) {
	color = "#ffffff"

	if taskColor != "" {
		color = taskColor
	}

	return color
}
