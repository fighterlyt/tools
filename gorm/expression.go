package gorm

import (
	"fmt"

	"gorm.io/gorm"
)

func Inc(field string, value any, updates map[string]any) map[string]any {
	return GetUpdates(field, MathAdd, value, updates)
}

func Dec(field string, value any, updates map[string]any) map[string]any {
	return GetUpdates(field, MathSubtract, value, updates)
}

func GetUpdates(field string, operator MathOperator, value any, updates map[string]any) map[string]any {
	if updates == nil {
		updates = make(map[string]any, 1)
	}

	updates[field] = gorm.Expr(fmt.Sprintf(`%s %s ?`, field, operator), value)

	return updates
}
