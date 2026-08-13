package squirrel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// 第35题（sample_id=diagnosi_squirrel_005）隐藏回归测试。
// 目标现象：Where(nil) 或 Where("") 仍追加空条件部件，后续SQL构建可能产生
// 无效条件（残留 " WHERE " 或 " WHERE  AND ..."）或错误参数关系；公开API预期应忽略。
// 通过公开行为验证，不绑定具体实现方式。

func TestTaskSQU05WhereNilIgnored(t *testing.T) {
	sql, args, err := Select("*").From("users").Where(nil).ToSql()
	assert.NoError(t, err)
	assert.Equal(t, "SELECT * FROM users", sql)
	assert.Empty(t, args)
}

func TestTaskSQU05WhereEmptyStringIgnored(t *testing.T) {
	sql, args, err := Select("*").From("users").Where("").ToSql()
	assert.NoError(t, err)
	assert.Equal(t, "SELECT * FROM users", sql)
	assert.Empty(t, args)
}

func TestTaskSQU05WhereNormalPredicateStillWorks(t *testing.T) {
	sql, args, err := Select("*").From("users").Where("id = ?", 1).ToSql()
	assert.NoError(t, err)
	assert.Equal(t, "SELECT * FROM users WHERE id = ?", sql)
	assert.Equal(t, []interface{}{1}, args)
}

func TestTaskSQU05WhereNilThenNormalPredicate(t *testing.T) {
	// 空条件之后追加正常条件，不得产生 "WHERE  AND ..." 的无效SQL
	sql, args, err := Select("*").From("users").Where(nil).Where("id = ?", 1).ToSql()
	assert.NoError(t, err)
	assert.Equal(t, "SELECT * FROM users WHERE id = ?", sql)
	assert.Equal(t, []interface{}{1}, args)
}
