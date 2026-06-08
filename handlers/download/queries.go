package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/AR-Proactive/workflows-api/handlers/misc"
)

func removeElement(slice []string, element string) []string {
	for i, v := range slice {
		if v == element {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}

func getBalanceResidentIds(db *sql.DB, companyId string, filters string, bucketJoin string, mainFilter Filters) (residentsIds string, balancesIds string, residentBalanceMap map[string]string) {
	residentBalanceMap = make(map[string]string)

	txOptions := &sql.TxOptions{
		ReadOnly:  true,
		Isolation: sql.LevelRepeatableRead,
	}

	ctx := context.Background()

	tx, err := db.BeginTx(ctx, txOptions)
	if err != nil {
		misc.LogError(
			"Failed to begin transaction",
			err,
		)
		return "", "", residentBalanceMap
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	balanceSubTotalsColumns := getBalanceSubTotalsColumns(mainFilter)

	query := fmt.Sprintf(`
		SELECT
			DISTINCT
			balances.id AS balance_id,
			balances.resident_id AS resident_id
		FROM
			(
		  		SELECT
					balances.*,
					%s AS bucket_subTotal
				FROM balances
			) AS balances
		INNER JOIN residents ON balances.resident_id = residents.id
		LEFT JOIN facilities ON residents.facility_id = facilities.id
		LEFT JOIN payers ON balances.payer_id = payers.id
		LEFT JOIN payer_types ON payers.type_id = payer_types.id
		%s
		WHERE
			balances.deleted_at IS NULL
			AND facilities.enabled = ?
			AND residents.company_id = ? 
		%s;`, balanceSubTotalsColumns, bucketJoin, filters)

	rows, err := tx.QueryContext(ctx, query, 1, companyId)
	if err != nil {
		misc.LogError(
			"Failed to get balance and resident ids",
			map[string]interface{}{
				"error": err,
				"Query": query,
			},
		)
		return "", "", residentBalanceMap
	}
	var balancesBuilder strings.Builder
	var residentsBuilder strings.Builder

	for rows.Next() {
		var balanceId string
		var residentId string
		err = rows.Scan(&balanceId, &residentId)
		if err != nil {
			misc.LogError(
				"Failed to scan balance and resident ids",
				map[string]interface{}{
					"error": err,
				},
			)
		}
		if balancesBuilder.Len() > 0 {
			balancesBuilder.WriteString(",")
		}
		balancesBuilder.WriteString(balanceId)

		if residentsBuilder.Len() > 0 {
			residentsBuilder.WriteString(",")
		}
		residentsBuilder.WriteString(residentId)

		residentBalanceMap[residentId] = balanceId
	}

	balancesIds = balancesBuilder.String()
	residentsIds = residentsBuilder.String()

	return balancesIds, residentsIds, residentBalanceMap
}

func getModifiedQuery(balancesIds string, orderBySQL string, filters Filters) string {
	balanceSubTotalsColumns := getBalanceSubTotalsColumns(filters)

	query := fmt.Sprintf(`
		SELECT
			balances.id AS balance_id,
			balances.total AS balance_total,
			%s as bucket_subTotal,
			balances.current AS balance_current,
			balances.bucket_30 AS balance_bucket_30,
			balances.bucket_60 AS balance_bucket_60,
			balances.bucket_90 AS balance_bucket_90,
			balances.bucket_120 AS balance_bucket_120,
			balances.bucket_150 AS balance_bucket_150,
			balances.bucket_180 AS balance_bucket_180,
			balances.bucket_210 AS balance_bucket_210,
			balances.bucket_240 AS balance_bucket_240,
			balances.bucket_270 AS balance_bucket_270,
			balances.bucket_300 AS balance_bucket_300,
			balances.bucket_330 AS balance_bucket_330,
			balances.bucket_360 AS balance_bucket_360,
			balances.bucket_390 AS balance_bucket_390,
			balances.bucket_420 AS balance_bucket_420,
			balances.bucket_450 AS balance_bucket_450,
			balances.bucket_480 AS balance_bucket_480,
			balances.bucket_510 AS balance_bucket_510,
			balances.bucket_540 AS balance_bucket_540,
			balances.bucket_570 AS balance_bucket_570,
			balances.bucket_600 AS balance_bucket_600,
			balances.bucket_630 AS balance_bucket_630,
			balances.bucket_660 AS balance_bucket_660,
			balances.bucket_690 AS balance_bucket_690,
			balances.insurance_co AS balances_insurance_co,
			balances.insurance_company_id AS balance_insurance_company_id,
			balances.policy_number AS balances_policy_number,
			balances.count_emr_notes AS balance_count_emr_notes,
			facilities.id AS facility_id,
			COALESCE( facilities.name, '') AS facility_name,
			residents.id AS resident_id,
			residents.first_name AS resident_first_name,
			residents.last_name AS resident_last_name,
			residents.resident_id AS import_resident_id,
			DATE_FORMAT(residents.birth_date, '%%m/%%d/%%Y') AS resident_birth_date,
			DATE_FORMAT(residents.discharged_date, '%%m/%%d/%%Y') AS resident_discharged_date,
			DATE_FORMAT(residents.admit, '%%m/%%d/%%Y') AS resident_admit,
			COALESCE(residents.contact_first_name,'') AS contact_first_name,
			COALESCE(residents.contact_last_name, '') AS contact_last_name,
			COALESCE(residents.contact_number, '') AS contact_number,
			payers.id AS payer_id,
			COALESCE(payers.desc, '') AS payer_desc,
			payers.code AS payer_code,
			payers.code2 AS payer_code2,
			payer_types.id AS payer_type_id,
			payer_types.name AS payer_type_name
		FROM balances
			INNER JOIN residents ON balances.resident_id = residents.id
			LEFT JOIN facilities ON residents.facility_id = facilities.id
			LEFT JOIN payers ON balances.payer_id = payers.id
			LEFT JOIN payer_types ON payers.type_id = payer_types.id
		WHERE balances.id IN (%s)
		ORDER BY %s;
	`, balanceSubTotalsColumns, balancesIds, orderBySQL)
	return query
}

func getBalanceSubTotalsColumns(filters Filters) string {
	balanceSubTotals := []string{
		"0",
		"balances.current",
		"balances.bucket_30",
		"balances.bucket_60",
		"balances.bucket_90",
		"balances.bucket_120",
		"balances.bucket_150",
		"balances.bucket_180",
		"balances.bucket_210",
		"balances.bucket_240",
		"balances.bucket_270",
		"balances.bucket_300",
		"balances.bucket_330",
		"balances.bucket_360",
		"balances.bucket_390",
		"balances.bucket_420",
		"balances.bucket_450",
		"balances.bucket_480",
		"balances.bucket_510",
		"balances.bucket_540",
		"balances.bucket_570",
		"balances.bucket_600",
		"balances.bucket_630",
		"balances.bucket_660",
		"balances.bucket_690",
	}

	if filters.HiddenBuckets != "" {
		hiddenBuckets := strings.Split(filters.HiddenBuckets, ",")

		if len(hiddenBuckets) > 0 {
			for _, bucket := range hiddenBuckets {
				if bucket == "current" {
					balanceSubTotals = removeElement(balanceSubTotals, "balances.current")
				} else {
					balanceSubTotals = removeElement(balanceSubTotals, fmt.Sprintf("balances.bucket_%s", bucket))
				}
			}
		}
	}

	balanceSubTotalsColumns := strings.Join(balanceSubTotals, " + ")
	return balanceSubTotalsColumns
}

func getColorsByCompany(db *sql.DB, companyId string, colorsHexs []string) ([]Color, error) {
	if len(colorsHexs) == 0 {
		return nil, nil
	}

	colorsHexs = GetUniqueValues(colorsHexs)
	placeholders := make([]string, len(colorsHexs))
	args := make([]interface{}, len(colorsHexs)+1)
	args[0] = companyId
	for i, hex := range colorsHexs {
		placeholders[i] = "?"
		args[i+1] = hex
	}

	query := fmt.Sprintf(`
		SELECT hex_color, label
		FROM color_labels
		WHERE company_id = ? AND hex_color IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	resultMap := make(map[string]Color)
	for rows.Next() {
		var c Color
		if err := rows.Scan(&c.HexColor, &c.Label); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		if c.HexColor.Valid && c.HexColor.String != "" {
			resultMap[c.HexColor.String] = c
		}
	}

	var ordered []Color
	for _, hex := range colorsHexs {
		if c, ok := resultMap[hex]; ok {
			ordered = append(ordered, c)
		}
	}

	return ordered, nil
}
