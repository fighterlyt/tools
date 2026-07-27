package gorm

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/fighterlyt/tools/helpers"
	"gorm.io/gorm"
)

// 这里是Base中各个字段的名称
const (
	DeletedField  = `deleted`
	CodeField     = `code`
	StatusField   = `status`
	CreateAtField = `create_at`
	UpdateAtField = `update_at`
)

// Base 基础类型
type Base struct {
	Code        string       `gorm:"column:code;uniqueIndex:code_delete,priority:1;type:varchar(64);comment:代码" json:"code"`
	VersionInfo string       `gorm:"column:version;type:varchar(64);index:comment:版本号" json:"-"`
	ID          int64        `gorm:"primaryKey;column:id;autoIncrement" json:"id"`
	UpdateAt    helpers.Time `gorm:"column:update_at;type:bigint(16);autoUpdateTime:mill;comment:更新时间毫秒" json:"updateAt"`
	CreateAt    helpers.Time `gorm:"column:create_at;type:bigint(16);autoCreateTime:mill;comment:生成时间毫秒" json:"createAt"`
	DeleteAt    helpers.Time `gorm:"column:deleted;uniqueIndex:code_delete,priority:2;index;comment:是否删除" json:"deleteAt"`
	Status      bool         `gorm:"column:status;index;comment:启用状态,1启用，0禁用" json:"status"`
}

func NewBase(code, version string) *Base {
	return &Base{Code: code,
		DeleteAt:    0,
		VersionInfo: version,
	}
}

func (b Base) MarshalBinary() ([]byte, error) {
	return json.Marshal(b)
}

func (b *Base) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, b)
}

/*
DeleteScope 构建是否删除的查询
参数:
*	prefix 	string	字段前缀，用于连表时的表名，不需要.
*	deleted	bool  	是否删除
返回值:
*	Scope  	Scope 	条件
*/
func DeleteScope(prefix string, deleted bool) Scope {
	field := addPrefix(prefix, DeletedField)

	if deleted {
		return GenericScope(field, 0, nil, OperatorNE)
	}

	return GenericScope(field, 0, nil, OperatorEQ)
}

func StatusScope(prefix string, enabled bool) Scope {
	field := addPrefix(prefix, StatusField)

	if enabled {
		return GenericScope(field, true, nil, OperatorEQ)
	}

	return GenericScope(field, true, nil, OperatorNE)
}

/*
ScopeCode 基于code的查询
参数:
*	prefix       	string	字段前缀，用于连表时的表名，不需要.
*	code         	string  code 值
*	includeDelete	bool  	是否包含已删除的
返回值:
*	Scope        	Scope 	查询条件
*/
func ScopeCode(prefix, code string, includeDelete bool) Scope {
	var (
		codeScope Scope
		field     = addPrefix(prefix, CodeField)
	)

	codeScope = GenericScope(field, code, nil, OperatorEQ)

	if includeDelete {
		return codeScope
	}

	return ChainScope(codeScope, DeleteScope(prefix, false))
}

func ScopeBool(prefix string, field string, value *bool) Scope {
	return func(db *gorm.DB) *gorm.DB {
		if value == nil {
			return db
		}

		field = addPrefix(prefix, field)

		if *value {
			return GenericScope(field, true, nil, OperatorEQ)(db)
		}

		return GenericScope(field, true, nil, OperatorNE)(db)
	}
}

/*
GenericScope 通用的查询条件构建
参数:
*	field   	string      	数据库字段名
*	data    	T           	值
*	need    	NeedFunc[T]	  是否需要进行查询(比如空值)，为空表示永远需要
*	operator	string      	操作符，为空表示=
返回值:
*	Scope   	Scope       	查询条件
*/
func GenericScope[T any](field string, data T, need NeedFunc[T], operator Operator) Scope {
	return GenericScopeWithTran[T, int](field, data, need, operator, nil)
}

func GenericScopeNotDefault[T comparable](field string, data T, operator Operator) Scope {
	return GenericScopeWithTran[T, int](field, data, func(t T) bool {
		var (
			defaultValue T
		)

		return t != defaultValue
	}, operator, nil)
}

func GenericScopeNotDefaultEqual[T comparable](field string, data T) Scope {
	return GenericScopeNotDefault(field, data, OperatorEQ)
}

func GenericScopeNotDefaultSlice[T any](field string, data []T) Scope {
	return GenericScopeWithTran[[]T, int](field, data, func(t []T) bool {
		return len(t) != 0
	}, OperatorIN, nil)
}

func GenericScopeJSON[T any](field, innerField string, data T, need NeedFunc[T], operator Operator) Scope {
	var (
		finalField = fmt.Sprintf(`%s->"$.%s"`, field, innerField)
	)

	return GenericScopeWithTran[T, int](finalField, data, need, operator, nil)
}

/*
GenericScopeWithTran 通用的查询条件构建,添加了一个值的转换方法
参数:
*	field   	string      	数据库字段名
*	data    	T           	值
*	need    	NeedFunc[T]   是否需要进行查询(比如空值)，为空表示永远需要
*	operator	string      	操作符，为空表示=
* tran      func(T)V      值转换方法,为空表示不转换
返回值:
*	Scope   	Scope       	查询条件
*/
func GenericScopeWithTran[T, V any](field string, data T, need func(T) bool, operator Operator, tran func(T) V) Scope {
	return func(db *gorm.DB) *gorm.DB {
		if operator == `` {
			operator = OperatorEQ
		}

		var (
			value any = data
		)

		if need == nil {
			need = AlwaysNeed[T]
		}

		if need(data) {
			if tran != nil {
				value = tran(data)
			}

			return db.Where(fmt.Sprintf(`%s %s ?`, field, operator), value)
		}

		return db
	}
}

func ScopeID[T ~int64](id T) Scope {
	return GenericScope(`ID`, id, nil, OperatorEQ)
}

func ScopeIDs[T ~int64](ids ...T) Scope {
	return GenericScope(`ID`, ids, nil, OperatorIN)
}

func ScopeCodes(prefix string, codes ...string) Scope {
	var (
		field = addPrefix(prefix, CodeField)
	)

	return GenericScope(field, codes, nil, OperatorIN)
}

func EnableUpdates(enable bool) map[string]any {
	return map[string]any{
		StatusField: enable,
	}
}

func ScopeLike(field, value string) Scope {
	if value != "" {
		return GenericScope(field, `%`+value+`%`, nil, OperatorLIKE)
	}

	return nil
}
func Deference[T any](ptr *T) T {
	return *ptr
}

//revive:disable:confusing-naming
/*
Delete 删除
参数:
*	updates       	map[string]any	额外操作字段
返回值:
*	map[string]any	map[string]any	最终操作
*/
func Delete(updates map[string]any) map[string]any {
	var (
		value = time.Now().UnixMilli()
	)

	if updates == nil {
		return map[string]any{
			DeletedField: value,
		}
	}

	updates[DeletedField] = value

	return updates
}

//revive:enable:confusing-naming

var (
	NoPageScope = func(db *gorm.DB) *gorm.DB {
		return db.Offset(-1).Limit(-1)
	}
)

var (
	DefaultScope = func(db *gorm.DB) *gorm.DB {
		return db
	}
)
