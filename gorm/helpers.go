package gorm

import (
	"fmt"
	"strings"

	"github.com/fighterlyt/tools/helpers"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

func SliceToSliceAny[T any](data []T) []any {
	result := make([]any, 0, len(data))

	for i := range data {
		result = append(result, data[i])
	}

	return result
}

func Limit(limit int) Scope {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit)
	}
}

func Offset(offset int) Scope {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset)
	}
}
func OrderBy(fields ...string) Scope {
	return func(db *gorm.DB) *gorm.DB {
		for _, field := range fields {
			if strings.HasPrefix(field, `-`) {
				db = db.Order(strings.TrimPrefix(field, `-`) + ` desc`)
			} else {
				db = db.Order(field + ` asc`)
			}
		}

		return db
	}
}

func OrderByStmt(fields ...string) string {
	var (
		statements = make([]string, 0, len(fields))
	)

	for _, field := range fields {
		if strings.HasPrefix(field, `-`) {
			statements = append(statements, strings.TrimPrefix(field, `-`)+` desc`)
		} else {
			statements = append(statements, field+` asc`)
		}
	}

	return strings.Join(statements, ` ,`)
}

const (
	jsonSetLen = 2
)

/*
JSONSetUpdates 用于部分更新mysql的JSON数据
参数:
*	field         	string        	json 数据的字段名
*	items         	map[string]any	需要更新的内部数据
返回值:
*	map[string]any	map[string]any	更新
*/
func JSONSetUpdates(field string, items map[string]any) map[string]any {
	var (
		args      = make([]any, 0, len(items)*jsonSetLen)
		questions = make([]string, 0, len(items)*jsonSetLen)
	)

	for k := range items {
		args = append(args, "$."+k, items[k])
		questions = append(questions, `?`, `?`)
	}

	sql := fmt.Sprintf("JSON_SET(%s,%s)", "`"+field+"`", strings.Join(questions, `,`))
	expr := gorm.Expr(sql, args...)

	expr.WithoutParentheses = true

	return map[string]any{
		field: expr,
	}
}

/*
BuildGormExpr 构建 gorm 表达式
参数:
*	prefix                	string                	msql字段名前缀 可以为空
*	field                 	map[string]interface{}  字段名和值
*	operator              	string                	操作符，默认为+
返回值:
*	map[string]interface{}	map[string]interface{}	最终的更新语句
*/
func BuildGormExpr(prefix string, field map[string]interface{}, operator string) map[string]interface{} {
	if operator == "" {
		operator = `+`
	}

	var (
		result     = make(map[string]interface{}, len(field))
		finalField = func(key string) string {
			return prefix + key
		}
	)

	for k, v := range field {
		result[finalField(k)] = gorm.Expr(fmt.Sprintf(`%s %s ?`, finalField(k), operator), v)
	}

	return result
}

// Sort 排序
type Sort string

// GetDBOrders 生成顺序，模型为 xxx ASC,xxx Desc
func (s *Sort) GetDBOrders(data any, defaultOrder string) (result string, err error) {
	if *s == `` {
		*s = Sort(defaultOrder)
	}

	var (
		fields       = s.fields()
		singleResult = make([]string, 0, len(fields))
		jsonTags     map[string]string
	)

	if len(fields) == 0 {
		return ``, nil
	}

	if jsonTags, err = helpers.JsonTagToField(data, `.`); err != nil {
		return ``, errors.Wrap(err, `获取 json 标签`)
	}

	for _, field := range fields {
		var (
			realField string
			order     string
		)

		if field[:1] == `-` {
			order = `DESC`
			realField = field[1:]
		} else {
			order = `ASC`
			realField = field
		}

		dbField, _ := jsonTags[realField]

		if dbField == `` {
			return ``, newFieldNotFoundError(realField)
		}

		singleResult = append(singleResult, fmt.Sprintf(`%s %s`, dbField, order))
	}

	return strings.Join(singleResult, ","), nil
}

func (s *Sort) GetDBFilter(data any, defaultOrder string) (filter Scope, err error) {
	if *s == `` {
		*s = Sort(defaultOrder)
	}

	var (
		jsonTags map[string]string
		fields   = strings.Split(string(*s), `,`)
	)

	if len(string(*s)) == 0 {
		return nil, nil
	}

	if jsonTags, err = helpers.JsonTagToField(data, `.`); err != nil {
		return nil, errors.Wrap(err, `获取 json 标签`)
	}

	for i := range fields {
		field := fields[i]
		var (
			realField string
		)

		if field[:1] == `-` {
			realField = field[1:]
		} else {
			realField = field
		}

		dbField, _ := jsonTags[realField]

		if dbField == `` {
			return nil, newFieldNotFoundError(realField)
		}

		if field[:1] == `-` {
			fields[i] = `-` + dbField
		} else {
			fields[i] = dbField
		}
	}

	return OrderBy(strings.Join(fields, `,`)), nil
}

func (s Sort) fields() []string {
	var (
		fields = strings.Split(string(s), ",")
		result = make([]string, 0, len(fields))
	)

	for _, field := range fields {
		if field != `` {
			result = append(result, field)
		}
	}

	return result
}

type FieldNotFoundError struct {
	field string
}

func newFieldNotFoundError(field string) *FieldNotFoundError {
	return &FieldNotFoundError{field: field}
}

func (e FieldNotFoundError) Error() string {
	return fmt.Sprintf(`字段[%s]不存在`, e.field)
}
