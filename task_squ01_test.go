package squirrel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTaskSQU01JoinClauseSubqueryDollarPlaceholderNumbering covers the task-31
// defect: when a JOIN clause embeds a subquery with bound parameters and the
// outer query uses Dollar placeholders, the subquery and the outer query each
// numbered their placeholders independently starting from 1, producing
// duplicated numbers. The final SQL must use globally consecutive placeholders.
func TestTaskSQU01JoinClauseSubqueryDollarPlaceholderNumbering(t *testing.T) {
	subquery := Select("a").
		Where(Eq{"b": 2, "c": 3}).
		PlaceholderFormat(Dollar)

	sql, args, err := Select("t1.a").
		From("t1").
		Where(Eq{"a": 1}).
		JoinClause(subquery.Prefix("JOIN (").Suffix(") t2 ON (t1.a = t2.a)")).
		PlaceholderFormat(Dollar).
		ToSql()
	assert.NoError(t, err)

	expectedSql := "SELECT t1.a FROM t1 JOIN ( SELECT a WHERE b = $1 AND c = $2 ) t2 ON (t1.a = t2.a) WHERE a = $3"
	assert.Equal(t, expectedSql, sql)
	assert.Equal(t, []interface{}{2, 3, 1}, args)
}
