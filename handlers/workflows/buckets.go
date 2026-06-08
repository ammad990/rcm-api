package workflows

import (
	"database/sql"
	"fmt"
)

func loadBuckets(
	db *sql.DB,
	balancesIds string,
) (map[int][]CompactBucket, []string, error) {
	balancesBuckets := make(map[int][]CompactBucket)
	var colors []string
	colorMap := make(map[string]struct{})

	if balancesIds == "" {
		return balancesBuckets, colors, nil
	}

	query := fmt.Sprintf(`
		SELECT
			bdc.balance_id,
			bdc.bucket_name_current,
			bdc.color
		FROM
			bucket_details AS bdc
		WHERE
			bdc.balance_id IN (%s) AND
			bdc.color IS NOT NULL AND
			bdc.color != '' AND
			bdc.color NOT IN ('#ffffff', '#fff', '#fffff');
		`, balancesIds,
	)
	rows, err := db.Query(query)
	if err != nil {
		logError(
			"Failed to execute buckets query",
			map[string]interface{}{
				"query": query,
				"err":   err,
			},
		)
		return nil, nil, fmt.Errorf("failed to execute buckets query: %v", err)
	}
	defer rows.Close()

	var balanceID int
	var bucketNameCurrent sql.NullString
	var color sql.NullString

	for rows.Next() {
		if err := rows.Scan(&balanceID, &bucketNameCurrent, &color); err != nil {
			logError(
				"Failed to scan row",
				map[string]interface{}{
					"query": query,
					"err":   err,
				},
			)
			return nil, nil, fmt.Errorf("failed to scan row: %v", err)
		}

		if _, exists := colorMap[color.String]; !exists {
			colorMap[color.String] = struct{}{}
			colors = append(colors, color.String)
		}
		balancesBuckets[balanceID] = append(balancesBuckets[balanceID], CompactBucket{
			BucketNameCurrent: bucketNameCurrent.String,
			Color:             color.String,
		})
	}

	return balancesBuckets, colors, nil
}
