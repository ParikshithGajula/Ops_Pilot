package main

import "strings"

// Keep the expression identical in the GIN index and the query. All four
// fields are populated by ticket creation, including the unassigned owner.
const searchText = `lower(id::text || ' ' || coalesce(body->>'Subject','') || ' ' ||
 coalesce(body->>'Customer','') || ' ' || coalesce(body->>'Owner',''))`

// Project private fields out only after OFFSET/LIMIT. Otherwise PostgreSQL
// builds and discards a redacted JSON object for each skipped row.
const inboxSQL = `SELECT body-'Key'-'Rule' FROM (
 SELECT id,body FROM tickets
 WHERE tenant=$1
 AND ($2::text='' OR ticket_status=$2)
 AND ($3::text='' OR ` + searchText + ` LIKE lower($3) ESCAPE '!')
 AND ($4::bigint=0 OR id=$4)
 ORDER BY id DESC LIMIT 100 OFFSET $5
) page ORDER BY id DESC`

var escapeSearch = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func searchPattern(q string) string {
	if q == "" {
		return ""
	}
	return "%" + escapeSearch.Replace(q) + "%"
}
