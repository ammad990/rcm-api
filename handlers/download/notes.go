package handlers

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

func loadBalanceNotes(
	db *sql.DB,
	balancesIds string,
	filters Filters,
	maxNotes int,
	residentsIds string,
	residentBalanceMap map[string]string,
) (
	map[int][]CompactNote, int, error) {
	balancesNotes := make(map[int][]CompactNote)

	var NoteOwner sql.NullString
	var Text sql.NullString
	var Type sql.NullString
	var Date sql.NullString
	var text sql.NullString
	var activityType sql.NullString
	var activityDate sql.NullString
	var balanceID int
	var residentID int

	if balancesIds == "" {
		return balancesNotes, maxNotes, nil
	}
	onlyUsers := ""

	if filters.ReportUsers != "" {
		onlyUsers = fmt.Sprintf("  AND users.id IN (%s) ", filters.ReportUsers)
	}

	onlyPositions := ""
	if filters.ReportPositions != "" {
		onlyPositions = fmt.Sprintf("  AND facility_user.position_id IN (%s) ", filters.ReportPositions)
	}

	if strings.Contains(filters.ReportNoteType, "bucket_notes") {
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
				%s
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
		`, rowNumber, onlyUsers, onlyPositions, balancesIds, noteDateFilter(filters, "bucket_notes.created_at"), whereCondition)

		bucketNotesRows, err := db.Query(bucketNotesQuery)
		if err != nil {
			misc.LogError(
				"Error in Loading Balance Notes, Bucket Notes Query",
				map[string]interface{}{
					"Query": bucketNotesQuery,
					"error": err,
				},
			)
			return balancesNotes, maxNotes, nil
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
				misc.LogError(
					"Error in Loading Balance Notes, Bucket Notes Rows",
					err,
				)
				return balancesNotes, maxNotes, nil
			}
			bucketType := getBucketColumnMonth(Type.String)

			balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
				Text:        Text.String,
				NoteOwner:   NoteOwner.String,
				CreatedDate: Date.String,
				Type:        fmt.Sprintf("Bucket Notes (%s)", bucketType),
			})

			if len(balancesNotes[balanceID]) > maxNotes {
				maxNotes = len(balancesNotes[balanceID])
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "task_notes") {
		taskNotesQuery := fmt.Sprintf(`
			SELECT DISTINCT
				COALESCE(tasks.balance_id, 0) AS grouped_id,
				notes.message as text,
				'Task Notes' as type,
				DATE_FORMAT(notes.created_at, '%%c/%%e/%%Y %%H:%%i') AS date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner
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
				tasks.balance_id IN (%s)
				AND notes.notable_type = 'App\\Models\\Task'
				%s;
		`, onlyUsers, onlyPositions, balancesIds, noteDateFilter(filters, "notes.created_at"))

		rows, err := db.Query(taskNotesQuery)
		if err != nil {
			misc.LogError(
				"Error in Loading Balance Notes, Task Notes Query",
				err,
			)
			return balancesNotes, maxNotes, nil
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(
				&balanceID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				misc.LogError(
					"Error in Loading Balance Notes, Task Notes Rows",
					err,
				)
				return balancesNotes, maxNotes, nil
			}
			balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
				Text:        Text.String,
				NoteOwner:   NoteOwner.String,
				CreatedDate: Date.String,
				Type:        Type.String,
			})

			if len(balancesNotes[balanceID]) > maxNotes {
				maxNotes = len(balancesNotes[balanceID])
			}
		}

		residentTaskNotesQuery := fmt.Sprintf(`
			SELECT DISTINCT
				COALESCE(tasks.resident_id, 0) AS grouped_id,
				notes.message as text,
				'Task Notes' as type,
				DATE_FORMAT(notes.created_at, '%%c/%%e/%%Y %%H:%%i') AS date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner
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
				tasks.resident_id IN (%s)
				AND notes.notable_type = 'App\\Models\\Task'
				%s	
			;
		`, onlyUsers, onlyPositions, residentsIds, noteDateFilter(filters, "notes.created_at"))

		residentRows, err := db.Query(residentTaskNotesQuery)
		if err != nil {
			misc.LogError(
				"Error in Loading Balance Notes, Task Notes Query",
				err,
			)
			return balancesNotes, maxNotes, nil
		}
		defer residentRows.Close()

		for residentRows.Next() {
			if err := residentRows.Scan(
				&residentID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				misc.LogError(
					"Error in Loading Balance Notes, Task Notes Rows",
					err,
				)
				return balancesNotes, maxNotes, nil
			}
			balanceID, err = strconv.Atoi(residentBalanceMap[fmt.Sprintf("%d", residentID)])
			if err == nil {
				balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
					Text:        Text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: Date.String,
					Type:        Type.String,
				})

				if len(balancesNotes[balanceID]) > maxNotes {
					maxNotes = len(balancesNotes[balanceID])
				}
			} else {
				misc.LogError(
					"Error converting resident ID from string to int",
					err,
				)
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "balance_notes") {
		balanceNotesQuery := fmt.Sprintf(`
			SELECT DISTINCT
				notes.notable_id AS grouped_id,
				notes.message as text,
				'Balance Notes' as type,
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
				INNER JOIN balances ON notes.notable_id = balances.id
			WHERE
				notes.notable_id IN (%s)
				AND notes.notable_type = 'App\\Models\\Balance'
				%s;
		`, onlyUsers, onlyPositions, balancesIds, noteDateFilter(filters, "notes.created_at"))

		rows, err := db.Query(balanceNotesQuery)
		if err != nil {
			misc.LogError(
				"Error in Loading Balance Notes, Balance Notes Query",
				err,
			)
			return balancesNotes, maxNotes, nil
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(
				&balanceID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				misc.LogError(
					"Error in Loading Balance Notes, Balance Notes Rows",
					err,
				)
				return balancesNotes, maxNotes, nil
			}
			balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
				Text:        Text.String,
				NoteOwner:   NoteOwner.String,
				CreatedDate: Date.String,
				Type:        Type.String,
			})

			if len(balancesNotes[balanceID]) > maxNotes {
				maxNotes = len(balancesNotes[balanceID])
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "emr_notes") {
		notesLimit := int(filters.ReportMaxNote)

		whereCondition := "  WHERE balance_notes <= %d"
		rowNumber := ""

		if filters.IsDataRelay {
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
					%s
				)
				SELECT
					note,
					created_by,
					date,
					type,
					COALESCE(balance_id, 0) AS balance_id
				FROM
					RankedNotes
				%s;
			`, rowNumber, balancesIds, noteDateFilter(filters, "data_relay_notes.activity_date"), whereCondition,
			)

			dataRelayNotesRows, err := db.Query(dataRelayNotesQuery)
			if err != nil {
				misc.LogError(
					"Error in Loading Balance Notes, Data Relay Notes Query",
					map[string]interface{}{
						"Query": dataRelayNotesQuery,
						"error": err,
					},
				)
				return balancesNotes, maxNotes, nil
			}
			defer dataRelayNotesRows.Close()

			for dataRelayNotesRows.Next() {
				if err := dataRelayNotesRows.Scan(
					&text,
					&NoteOwner,
					&activityDate,
					&activityType,
					&balanceID,
				); err != nil {
					misc.LogError(
						"Error in Loading Balance Notes, Data Relay Notes Rows",
						err,
					)
					return balancesNotes, maxNotes, nil
				}

				balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
					Text:        text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: activityDate.String,
					Type:        activityType.String,
				})

				if len(balancesNotes[balanceID]) > maxNotes {
					maxNotes = len(balancesNotes[balanceID])
				}
			}
		}

		if !filters.IsDataRelay {
			if notesLimit > 0 {
				whereCondition = fmt.Sprintf(whereCondition, notesLimit)
				rowNumber = ", ROW_NUMBER() OVER (PARTITION BY notes_emr.resident_id ORDER BY date ASC) AS balance_notes"
			} else {
				whereCondition = ""
			}

			emrNotesQuery := fmt.Sprintf(`
				WITH RankedNotes AS (
					SELECT
						notes_emr.resident_id AS grouped_id,
						notes_emr.note as text,
						'EMR Notes' as type,
						DATE_FORMAT(notes_emr.date, '%%c/%%e/%%Y %%H:%%i') AS created_at,
						notes_emr.created_by AS noteOwner
						%s
					FROM
						notes_emr
					WHERE notes_emr.resident_id IN (%s)
					%s
				)
				SELECT
					text,
					noteOwner,
					created_at,
					type,
					COALESCE(grouped_id, 0) AS grouped_id
				FROM
					RankedNotes
				%s
				;
			`, rowNumber, residentsIds,

				noteDateFilter(filters, "notes_emr.date"),
				whereCondition,
			)
			emrNotesRows, err := db.Query(emrNotesQuery)
			if err != nil {
				misc.LogError(
					"Error in Loading Balance Notes, EMR Notes Query",
					map[string]interface{}{
						"Query": emrNotesQuery,
						"error": err,
					},
				)

				return balancesNotes, maxNotes, nil
			}
			defer emrNotesRows.Close()

			for emrNotesRows.Next() {
				if err := emrNotesRows.Scan(
					&text,
					&NoteOwner,
					&activityDate,
					&activityType,
					&residentID,
				); err != nil {
					misc.LogError(
						"Error in Loading Balance Notes, EMR Notes Rows",
						err,
					)
					return balancesNotes, maxNotes, nil
				}

				balanceID, err = strconv.Atoi(residentBalanceMap[fmt.Sprintf("%d", residentID)])
				if err == nil {
					balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
						Text:        text.String,
						NoteOwner:   NoteOwner.String,
						CreatedDate: activityDate.String,
						Type:        activityType.String,
					})

					if len(balancesNotes[balanceID]) > maxNotes {
						maxNotes = len(balancesNotes[balanceID])
					}
				} else {
					misc.LogError(
						"Error converting resident ID from string to int",
						err,
					)
				}
			}
		}
	}

	if strings.Contains(filters.ReportNoteType, "resident_notes") {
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
				AND notes.notable_type = 'App\\Models\\Resident'
				%s;
		`,
			onlyUsers,
			onlyPositions,
			residentsIds,
			noteDateFilter(filters, "notes.created_at"),
		)

		rows, err := db.Query(residentNotesQuery)
		if err != nil {
			misc.LogError(
				"Error in Loading Balance Notes, Resident Notes Query",
				map[string]interface{}{
					"Query": residentNotesQuery,
					"error": err,
				},
			)
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(
				&balanceID,
				&Text,
				&Type,
				&Date,
				&NoteOwner,
			); err != nil {
				misc.LogError(
					"Error in Resident Notes Rows",
					err,
				)
				return balancesNotes, maxNotes, nil
			}

			balanceID, err = strconv.Atoi(residentBalanceMap[fmt.Sprintf("%d", balanceID)])
			if err == nil {
				balancesNotes[balanceID] = append(balancesNotes[balanceID], CompactNote{
					Text:        Text.String,
					NoteOwner:   NoteOwner.String,
					CreatedDate: Date.String,
					Type:        Type.String,
				})

				if len(balancesNotes[balanceID]) > maxNotes {
					maxNotes = len(balancesNotes[balanceID])
				}

			} else {
				misc.LogError(
					"Error converting balance ID from string to int",
					err,
				)
			}

		}
	}

	return balancesNotes, maxNotes, nil
}

func noteDateFilter(filters Filters, column string) string {
	notesDate := ""

	intervals := map[string]string{
		"today":          "= UTC_DATE()",
		"yesterday":      "= DATE_SUB(UTC_DATE(), INTERVAL 1 DAY)",
		"last_7_days":    ">= DATE_SUB(UTC_DATE(), INTERVAL 7 DAY)",
		"last_30_days":   ">= DATE_SUB(UTC_DATE(), INTERVAL 30 DAY)",
		"last_3_months":  ">= DATE_SUB(UTC_DATE(), INTERVAL 3 MONTH)",
		"last_12_months": ">= DATE_SUB(UTC_DATE(), INTERVAL 12 MONTH)",
	}

	if filters.NotesDate != "" {
		admit := strings.Split(filters.NotesDate, ",")
		if cond, ok := intervals[admit[0]]; ok {
			notesDate += fmt.Sprintf(" AND DATE(%s) %s", column, cond)
		}

		if admit[0] == "between"  && len(admit) >= 3 {
			if len(admit) >= 3 {
				notesDate += fmt.Sprintf(" AND %s >= '%s' AND %s < DATE_ADD('%s', INTERVAL 1 DAY)", column, admit[2], column, admit[1])
			}
		}
	}
	return notesDate
}

func loadLatestBalanceBucketNotes(
	db *sql.DB,
	balancesIds string,
	notesLimit int,
) (map[int]map[string][]CompactNote, error) {
	balancesNotes := make(map[int]map[string][]CompactNote)

	if balancesIds == "" {
		return balancesNotes, nil
	}

	var (
		NoteOwner sql.NullString
		Text      sql.NullString
		Type      sql.NullString
		Date      sql.NullString
		balanceID int
	)

	// -------- Bucket Notes Query --------
	bucketNotesQuery := fmt.Sprintf(`
		WITH RankedNotes AS (
			SELECT
				bucket_notes.balance_id AS grouped_id,
				bucket_notes.note AS text,
				bucket_notes.bucket_name_current AS type,
				DATE_FORMAT(bucket_notes.created_at, '%%c/%%e/%%y %%h:%%i %%p') AS created_date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner,
				ROW_NUMBER() OVER (
					PARTITION BY bucket_notes.balance_id, bucket_notes.bucket_name_current
					ORDER BY bucket_notes.created_at DESC
				) AS bucket_note_rank
			FROM
				bucket_notes
				INNER JOIN (
					SELECT DISTINCT users.id, users.first_name, users.last_name
					FROM users
					LEFT JOIN facility_user ON facility_user.user_id = users.id
					WHERE users.deleted_at IS NULL
				) AS users ON users.id = bucket_notes.user_id
			WHERE
				bucket_notes.balance_id IN (%s)
				AND bucket_notes.deleted_at IS NULL
		)
		SELECT
			grouped_id,
			text,
			type,
			created_date,
			noteOwner
		FROM
			RankedNotes
		WHERE
			bucket_note_rank <= %d;
	`, balancesIds, notesLimit)

	bucketNotesRows, err := db.Query(bucketNotesQuery)
	if err != nil {
		misc.LogError("Error in Loading Bucket Notes", map[string]interface{}{
			"Query": bucketNotesQuery,
			"error": err,
		})
		return balancesNotes, err
	}
	defer bucketNotesRows.Close()

	for bucketNotesRows.Next() {
		if err := bucketNotesRows.Scan(&balanceID, &Text, &Type, &Date, &NoteOwner); err != nil {
			misc.LogError("Error scanning Bucket Notes row", err)
			return balancesNotes, err
		}

		if _, exists := balancesNotes[balanceID]; !exists {
			balancesNotes[balanceID] = make(map[string][]CompactNote)
		}

		noteType := Type.String
		balancesNotes[balanceID][noteType] = append(balancesNotes[balanceID][noteType], CompactNote{
			Text:        Text.String,
			NoteOwner:   NoteOwner.String,
			CreatedDate: Date.String,
			Type:        noteType,
		})
	}

	// -------- Balance Notes Query --------
	balanceNotesQuery := fmt.Sprintf(`
		WITH RankedBalanceNotes AS (
			SELECT
				notes.notable_id AS grouped_id,
				notes.message AS text,
				'Balance Notes' AS type,
				DATE_FORMAT(notes.created_at, '%%c/%%e/%%y %%h:%%i %%p') AS created_date,
				CONCAT(users.first_name, ' ', users.last_name) AS noteOwner,
				ROW_NUMBER() OVER (
					PARTITION BY notes.notable_id
					ORDER BY notes.created_at DESC
				) AS note_rank
			FROM
				notes
				INNER JOIN (
					SELECT DISTINCT users.id, users.first_name, users.last_name
					FROM users
					LEFT JOIN facility_user ON facility_user.user_id = users.id
					WHERE users.deleted_at IS NULL
				) AS users ON users.id = notes.user_id
				INNER JOIN balances ON notes.notable_id = balances.id
			WHERE
				notes.notable_id IN (%s)
				AND notes.notable_type = 'App\\Models\\Balance'
		)
		SELECT
			grouped_id,
			text,
			type,
			created_date,
			noteOwner
		FROM
			RankedBalanceNotes
		WHERE note_rank <= %d;
	`, balancesIds, notesLimit)

	rows, err := db.Query(balanceNotesQuery)
	if err != nil {
		misc.LogError("Error in Loading Balance Notes", err)
		return balancesNotes, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&balanceID, &Text, &Type, &Date, &NoteOwner); err != nil {
			misc.LogError("Error scanning Balance Notes row", err)
			return balancesNotes, err
		}

		if _, exists := balancesNotes[balanceID]; !exists {
			balancesNotes[balanceID] = make(map[string][]CompactNote)
		}

		noteType := "balance_notes"
		balancesNotes[balanceID][noteType] = append(balancesNotes[balanceID][noteType], CompactNote{
			Text:        Text.String,
			NoteOwner:   NoteOwner.String,
			CreatedDate: Date.String,
			Type:        noteType,
		})
	}

	return balancesNotes, nil
}
