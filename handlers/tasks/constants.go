package taskInbox

const inFileName = "Task Inbox"

const excelFileType = "xlsx"
const csvFileType = "csv"
const residentNotes = "Resident Notes"
const workflowNotes = "Workflow Notes"

const AttachedToResident = "Resident"
const AttachedToBalance = "Balance"
const AttachedToBucket = "Bucket"
const AttachedToFacility = "Facility"
const AttachedToPayer = "Payer"
const AttachedToPayerType = "PayerType"
const DueDateFormat = "2006-01-02"

const BucketDateFormat = "1/2/2006"
const sheetName = "Worksheet"
const TipHelpText = "Tip: Hover over cells to see Task Notes, Assigned to, and How to. Click the Task status to open the Task. Searchable notes appear at the far right of this sheet."

var TaskState = map[string]int{
	"STATE_ARCHIVE": 0,
	"STATE_ACTIVE":  1,
}

const TimeZone = "America/Chicago"

var (
	taskState = map[string]int{
		"STATE_ARCHIVE": 0,
		"STATE_ACTIVE":  1,
	}

	noteColumns = [4]string{
		"Note ",
		"Note Owner ",
		"Note Type ",
		"Note Date ",
	}
)
