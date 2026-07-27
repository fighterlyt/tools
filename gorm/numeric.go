package gorm

import (
	"fmt"

	"gorm.io/gorm"
)

// Change 是用于数值变化的,比如余额
type Change[T ~int64] struct {
	fromFields []string
	toFields   []string
	amount     T
}

/*
NewChange 新建变更
参数:
*	fromFields	[]string  	转出的字段,数据库字段名
*	toFields  	[]string  	转入的字段，数据库字段名
*	amount    	T         	金额
泛型参数:
* T             ~int64    金额类型，只要底层为 int64
返回值:
*	*Change[T]	*Change[T]	记录
*/
func NewChange[T ~int64](fromFields, toFields []string, amount T) *Change[T] {
	return &Change[T]{
		fromFields: fromFields,
		toFields:   toFields,
		amount:     amount,
	}
}

func (c Change[T]) Scope() Scope {
	var (
		filter Scope
	)

	if c.amount < 0 {
		for _, field := range c.fromFields {
			filter = ChainScope(filter, GenericScope(field, c.amount, nil, OperatorGTE))
		}

		return filter
	}

	for _, field := range c.toFields {
		filter = ChainScope(filter, GenericScope(field, c.amount, nil, OperatorGTE))
	}

	return filter
}

func (c Change[T]) Updates() map[string]any {
	result := map[string]interface{}{}

	for _, field := range c.fromFields {
		result[field] = gorm.Expr(fmt.Sprintf(`%s - ?`, field), c.amount)
	}

	for _, field := range c.toFields {
		result[field] = gorm.Expr(fmt.Sprintf(`%s + ?`, field), c.amount)
	}

	return result
}
