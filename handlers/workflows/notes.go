package workflows

import (
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func loadBalanceNotes(
	db *sql.DB,
	filters Filters,
	taskIds string,
	balancesIds string,
	residentsIds string,
	taskWorkFlowMap map[string]string,
	residentWorkFlowMap map[string]string,
) (
	workFlowNotes map[int][]CompactNote,
	residentNotes map[int][]CompactNote,
	balanceNotes map[int][]CompactNote,
	taskNotes map[int][]CompactNote,
	maxNotes int,
) {
	var NoteOwner sql.NullString
	var Text sql.NullString
	var Type sql.NullString
	var Date sql.NullString
	maxNotes = 0

	workFlowNotes = make(map[int][]CompactNote)
	residentNotes = make(map[int][]CompactNote)
	balanceNotes = make(map[int][]CompactNote)
	taskNotes = make(map[int][]CompactNote)

	var balanceID int
	var residentID string
	var workflowID sql.NullInt64

	onlyUsers := ""

	if filters.ReportUsers != "" {
		onlyUsers = fmt.Sprintf("  AND users.id IN (%s) ", filters.ReportUsers)
	}

	onlyPositions := ""
	if filters.ReportPositions != "" {
		onlyPositions = fmt.Sprintf("  AND facility_user.position_id IN (%s) ", filters.ReportPositions)
	}

	if strings.Contains(filters.ReportNoteType, "bucket_notes") && balancesIds != "" {

		notesLimit := int(filters.ReportMaxNote)

		whereCondition := "  WHERE balance_notes_count <= %d"
		rowNumber := ""

		if notesLimit > 0 {
			whereCondition = fmt.Sprintf(whereCondition, notesLimit)
			rowNumber = ", ROW_NUMBER() OVER (PARTITION BY bucket_notes.balance_id ORDER BY bucket_notes.created_at DESC) AS balance_notes_count"
		} else {
			whereCondition = ""
		}

		bucketNotesQuery := fmt.Sprintf(`
		WITH RankedNotes AS (
			SELECT
				bucket_notes.balance_id as grouped_id,
				bucket_notes.note as text,
				bucket_notes.bucket_name_current as type,
				DATE_FORMAT(bucket_notes.created_at, '%%c/%%e/%%Y %%H:%%i') AS created_date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner
				%s
			FROM
				bucket_notes
				INNER JOIN (
					SELECT DISTINCT users.id AS id, users.first_name, users.last_name
						FROM users
					LEFT JOIN facility_user ON facility_user.user_id = users.id
					WHERE users.deleted_at IS NULL
					%s
					%s
				) AS users ON users.id = bucket_notes.user_id
			WHERE
				bucket_notes.balance_id IN (%s)
				AND bucket_notes.deleted_at IS NULL
			ORDER BY
				bucket_notes.created_at DESC
		)
			SELECT
				DISTINCT
				grouped_id,
				text,
				type,
				created_date,
				noteOwner
			FROM
				RankedNotes
			%s;
		`, rowNumber, onlyUsers, onlyPositions, balancesIds, whereCondition)

		bucketNotesRows, err := db.Query(bucketNotesQuery)
		if err != nil {
			logError(
				"Error in Loading Balance Notes, Bucket Notes Query",
				map[string]interface{}{
					"Query": bucketNotesQuery,
					"error": err,
				},
			)
			return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
		}
		defer bucketNotesRows.Close()

		for bucketNotesRows.Next() {
			if err := bucketNotesRows.Scan(
				&balanceID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				logError(
					"Error in Loading Balance Notes, Bucket Notes Rows",
					err,
				)
				return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
			}
			bucketType := getBucketColumnMonth(Type.String)

			balanceNotes[balanceID] = append(balanceNotes[balanceID], CompactNote{
				Text:        Text.String,
				NoteOwner:   NoteOwner.String,
				CreatedDate: Date.String,
				Type:        fmt.Sprintf("Bucket Notes (%s)", bucketType),
			})

			if len(balanceNotes[balanceID]) > maxNotes {
				maxNotes = len(balanceNotes[balanceID])
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "task_notes") && taskIds != "" {
		var taskID string

		taskNotesQuery := fmt.Sprintf(`
			SELECT DISTINCT
				tasks.id AS task_id,
				notes.message as text,
				'Task Notes' as type,
				DATE_FORMAT(notes.created_at, '%%c/%%e/%%Y %%H:%%i') AS date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner,
				tasks.workflow_id,
				tasks.resident_id

			FROM
				tasks
				INNER JOIN notes ON tasks.id = notes.notable_id
				INNER JOIN (
					SELECT DISTINCT users.id AS id, users.first_name, users.last_name
					FROM users
					LEFT JOIN facility_user ON facility_user.user_id = users.id
					WHERE users.deleted_at IS NULL
					%s
					%s
				) AS users ON users.id = notes.user_id
			WHERE
				tasks.id IN (%s)
				AND notes.notable_type = 'App\\Models\\Task';
		`, onlyUsers, onlyPositions, taskIds)

		rows, err := db.Query(taskNotesQuery)
		if err != nil {
			logError(
				"Error in Loading Balance Notes, Task Notes Query",
				map[string]interface{}{
					"Query": taskNotesQuery,
					"error": err,
				},
			)
			return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(
				&taskID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
				&workflowID,
				&residentID,
			); err != nil {
				logError(
					"Error in Loading Balance Notes, Task Notes Rows",
					err,
				)
				return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
			}

			workflowId, err := strconv.Atoi(taskWorkFlowMap[taskID])
			if err != nil {
				logError(
					"Error converting workflow ID from string to int",
					err,
				)
			}

			note := CompactNote{
				Text:        Text.String,
				NoteOwner:   NoteOwner.String,
				CreatedDate: Date.String,
				Type:        Type.String,
			}

			taskIDInt, err := strconv.Atoi(taskID)
			if err != nil {
				logError(
					"Error converting task ID from string to int",
					err,
				)
			}
			if taskIDInt != 0 {
				taskNotes[taskIDInt] = append(taskNotes[taskIDInt], note)
			}

			if workflowId != 0 {
				workFlowNotes[workflowId] = append(workFlowNotes[workflowId], note)

				if len(workFlowNotes[workflowId]) > maxNotes {
					maxNotes = len(workFlowNotes[workflowId])
				}
			}

			if residentID != "" {
				residentIDInt, err := strconv.Atoi(residentID)
				if err != nil {
					logError(
						"Error converting resident ID from string to int",
						err,
					)
				}
				if residentIDInt != 0 {
					residentNotes[residentIDInt] = append(residentNotes[residentIDInt], note)

					if len(residentNotes[residentIDInt]) > maxNotes {
						maxNotes = len(residentNotes[residentIDInt])
					}
				}
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "resident_notes") && residentsIds != "" {
		residentNotesQuery := fmt.Sprintf(`
			SELECT DISTINCT
				notes.notable_id AS grouped_id,
				notes.message as text,
				'Resident Notes' as type,
				DATE_FORMAT(notes.created_at, '%%c/%%e/%%Y %%H:%%i') AS date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner
			FROM
				notes
				INNER JOIN (
					SELECT DISTINCT users.id AS id, users.first_name, users.last_name
					FROM users
					LEFT JOIN facility_user ON facility_user.user_id = users.id
					WHERE users.deleted_at IS NULL
					%s
					%s
				) AS users ON users.id = notes.user_id
				INNER JOIN residents ON notes.notable_id = residents.id
			WHERE
				notes.notable_id IN (%s)
				AND notes.notable_type = 'App\\Models\\Resident';
		`, onlyUsers, onlyPositions, residentsIds)

		rows, err := db.Query(residentNotesQuery)
		if err != nil {
			logError(
				"Error in Loading Resident Notes Query",
				err,
			)
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(
				&residentID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				logError(
					"Error in Resident Notes Rows",
					err,
				)
				return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
			}

			if err != nil {
				logError(
					"Error converting resident ID from string to int",
					err,
				)
			}

			workflowId, _ := strconv.Atoi(residentWorkFlowMap[residentID])

			if workflowId != 0 {
				workFlowNotes[workflowId] = append(workFlowNotes[workflowId], CompactNote{
					Text:        Text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: Date.String,
					Type:        Type.String,
				})

				if len(workFlowNotes[workflowId]) > maxNotes {
					maxNotes = len(workFlowNotes[workflowId])
				}
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "emr_notes") {
		notesLimit := int(filters.ReportMaxNote)

		whereCondition := "  WHERE balance_notes <= %d"
		rowNumber := ""

		if filters.IsDataRelay && balancesIds != "" {
			if notesLimit > 0 {
				whereCondition = fmt.Sprintf(whereCondition, notesLimit)
				rowNumber = ", ROW_NUMBER() OVER (PARTITION BY data_relay_notes.balance_id ORDER BY data_relay_notes.activity_created_by ASC) AS balance_notes"
			} else {
				whereCondition = ""
			}

			dataRelayNotesQuery := fmt.Sprintf(`
				WITH RankedNotes AS (
					SELECT
						data_relay_notes.notes AS note,
						data_relay_notes.activity_created_by AS created_by,
						DATE_FORMAT(data_relay_notes.activity_date, '%%c/%%e/%%Y %%H:%%i') AS date,
						'EMR Notes' AS type,
						data_relay_notes.balance_id as balance_id
						%s
					FROM
						data_relay_notes
					WHERE data_relay_notes.balance_id IN (%s)
				)
				SELECT
					COALESCE(balance_id, 0) AS balance_id,
					note,
					type,
					date,
					created_by
				FROM
					RankedNotes
				%s;
			`, rowNumber, balancesIds, whereCondition,
			)

			dataRelayNotesRows, err := db.Query(dataRelayNotesQuery)
			if err != nil {
				logError(
					"Error in Loading Balance Notes, Data Relay Notes Query",
					map[string]interface{}{
						"Query": dataRelayNotesQuery,
						"error": err,
					},
				)
				return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
			}
			defer dataRelayNotesRows.Close()

			for dataRelayNotesRows.Next() {
				if err := dataRelayNotesRows.Scan(
					&balanceID,
					&Text,
					&Type,
					&Date,
					&NoteOwner,
				); err != nil {
					logError(
						"Error in Loading Balance Notes, Data Relay Notes Rows",
						err,
					)
					return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
				}

				balanceNotes[balanceID] = append(balanceNotes[balanceID], CompactNote{
					Text:        Text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: Date.String,
					Type:        Type.String,
				})

				if len(balanceNotes[balanceID]) > maxNotes {
					maxNotes = len(balanceNotes[balanceID])
				}
			}
		}

		if !filters.IsDataRelay && residentsIds != "" {
			if notesLimit > 0 {
				whereCondition = fmt.Sprintf(whereCondition, notesLimit)
				rowNumber = ", ROW_NUMBER() OVER (PARTITION BY notes_emr.resident_id ORDER BY date ASC) AS balance_notes"
			} else {
				whereCondition = ""
			}

			emrNotesQuery := fmt.Sprintf(`
				WITH RankedNotes AS (
					SELECT
						notes_emr.balance_id AS grouped_id,
						notes_emr.note as note,
						'EMR Notes' as type,
						DATE_FORMAT(notes_emr.date, '%%c/%%e/%%Y %%H:%%i') AS date,
						notes_emr.created_by AS created_by
						%s
					FROM
						notes_emr
					WHERE notes_emr.resident_id IN (%s)
				)
				SELECT
					COALESCE(grouped_id, 0) AS grouped_id,
					note,
					type,
					date,
					created_by
				FROM
					RankedNotes
				%s
				;
			`, rowNumber, residentsIds, whereCondition,
			)
			emrNotesRows, err := db.Query(emrNotesQuery)
			if err != nil {
				logError(
					"Error in Loading Balance Notes, EMR Notes Query",
					map[string]interface{}{
						"Query": emrNotesQuery,
						"error": err,
					},
				)
				return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
			}

			defer emrNotesRows.Close()
			for emrNotesRows.Next() {
				if err := emrNotesRows.Scan(
					&residentID,
					&Text,
					&Type,
					&Date,
					&NoteOwner,
				); err != nil {
					logError(
						"Error in Loading Balance Notes, EMR Notes Rows",
						err,
					)
					return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
				}

				balanceNotes[balanceID] = append(balanceNotes[balanceID], CompactNote{
					Text:        Text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: Date.String,
					Type:        Type.String,
				})

				if len(balanceNotes[balanceID]) > maxNotes {
					maxNotes = len(balanceNotes[balanceID])
				}
			}
		}
	}
	return workFlowNotes, residentNotes, balanceNotes, taskNotes, maxNotes
}

func processNotes(
	workflow int,
	workflows []WorkFlow,
	row []interface{},
	filters Filters,
	balanceNotes map[int][]CompactNote,
	residentNotes map[int][]CompactNote,
	fileType string,
	dateTimeStyleID int,
) []interface{} {
	workflowID, _ := strconv.Atoi(workflows[workflow].WorkflowID)
	residentID, _ := strconv.Atoi(workflows[workflow].ResidentID)
	balanceId, _ := strconv.Atoi(workflows[workflow].BalanceID)

	count := 0
	user_notes_counter := map[string]int{}

	allNotes := balanceNotes[residentID]
	workFlowNotes := balanceNotes[workflowID]

	allNotes = append(allNotes, workFlowNotes...)
	allNotes = append(allNotes, residentNotes[residentID]...)

	if balanceId != 0 {
		allNotes = append(allNotes, balanceNotes[balanceId]...)
	}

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

		cleanedNote := ""
		if note.Text != "" {
			cleanedNote = removeTags(note.Text)
		}
		if fileType == "csv" {
			row = append(row, cleanedNote)
			row = append(row, note.NoteOwner)
			row = append(row, note.Type)
			row = append(row, note.CreatedDate)
		} else {
			row = append(row, excelize.Cell{Value: cleanedNote})
			row = append(row, excelize.Cell{Value: note.NoteOwner})
			row = append(row, excelize.Cell{Value: note.Type})

			noteDateTimeStamp := ConvertDateStringToTimestamp(note.CreatedDate, "1/2/2006 15:04")

			row = append(row, excelize.Cell{
				Value: func() interface{} {
					if noteDateTimeStamp != 0 {
						return noteDateTimeStamp
					}
					return ""
				}(),
				StyleID: dateTimeStyleID,
			})
		}

		count++
	}

	return row

}
