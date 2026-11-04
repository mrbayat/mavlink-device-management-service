package identifiercounter

const (
	sqlIdentifierCounterBump = `
UPDATE identifier_counters
SET value = value + 1
WHERE type = $1
RETURNING value`
)
