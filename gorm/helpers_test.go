package gorm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBuildGormExpr(t *testing.T) {
	type args struct {
		prefix   string
		field    map[string]interface{}
		operator string
	}
	tests := []struct {
		name string
		args args
		want map[string]interface{}
	}{
		{
			name: `没有前缀,操作符号为-`,
			args: args{
				prefix: ``,
				field: map[string]any{
					`a`: 10,
					`b`: 20,
				},
				operator: `-`,
			},
			want: map[string]interface{}{
				`a`: gorm.Expr(`a - ?`, 10),
				`b`: gorm.Expr(`b - ?`, 20),
			},
		},
		{
			name: `有前缀,操作符号为空`,
			args: args{
				prefix: `team_`,
				field: map[string]any{
					`a`: 10,
					`b`: 20,
				},
			},
			want: map[string]interface{}{
				`team_a`: gorm.Expr(`team_a + ?`, 10),
				`team_b`: gorm.Expr(`team_b + ?`, 20),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildGormExpr(tt.args.prefix, tt.args.field, tt.args.operator)

			require.EqualValues(t, tt.want, got)
		})
	}
}
