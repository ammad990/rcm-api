package misc

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func SanitizeInput(input string) string {
	pattern := `(?i)\b(DELETE|DROP|TRUNCATE|ALTER|INSERT|UPDATE|EXEC|UNION|SELECT\s+.*\s+FROM|MERGE|CALL|GRANT|REVOKE)\b`

	dangerousSQLRegex := regexp.MustCompile(pattern)
	sanitized := dangerousSQLRegex.ReplaceAllString(input, "[REMOVED]")

	return strings.TrimSpace(sanitized)
}

func GenerateBucketColumns(fileType string, hiddenColumns []string) map[string]string {
	last24Months := generateLast24Months(24)
	var lineBreak string
	if fileType == csvFileType {
		lineBreak = "\n"
	} else {
		lineBreak = "\r\n"
	}
	bucketColumns := map[string]string{}

	if !Contains(hiddenColumns, "current") {
		bucketColumns["current"] = "Current " + lineBreak + last24Months[0]
	}

	for i := 1; i < len(last24Months); i++ {
		days := i * 30

		if Contains(hiddenColumns, fmt.Sprintf("%d", days)) {
			continue
		}

		if i == len(last24Months)-1 {
			bucketColumns[fmt.Sprintf("bucket_%d", days)] = fmt.Sprintf("Bucket %d+ %s%s", days, lineBreak, last24Months[len(last24Months)-1])

		} else {
			bucketColumns[fmt.Sprintf("bucket_%d", days)] = fmt.Sprintf("Bucket %d %s%s", days, lineBreak, last24Months[i])
		}
	}
	return bucketColumns
}

func generateLast24Months(count int) []string {
	months := make([]string, 0, count)
	for i := 0; i < count; i++ {
		months = append(months, time.Now().AddDate(0, -i, 0).Format("Jan`06"))
	}
	return months
}

func GetBucketColumnMonth(bucket string) string {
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

func removeSpaces(str string) string {
	toRemove := []string{"&nbsp;", "\x08"}

	for _, remove := range toRemove {
		str = strings.ReplaceAll(str, remove, " ")
	}

	str = strings.ReplaceAll(str, "\n", " ")
	str = strings.ReplaceAll(str, "\r", " ")

	return str
}

func RemoveByValue(slice []string, value string) []string {
	for i, v := range slice {
		if v == value {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}
