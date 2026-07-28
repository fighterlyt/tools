package helpers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHideString(t *testing.T) {
	type args struct {
		data    string
		replace string
		limit   int
	}

	tests := []struct {
		name string
		want string
		args args
	}{
		{
			name: `长度11,保留前后5`,
			args: args{
				limit:   5,
				data:    "01234567890",
				replace: "*",
			},
			want: `01234*67890`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, HideString(tt.args.limit, tt.args.data, tt.args.replace), tt.want)
		})
	}
}

func TestHideSpecificLength(t *testing.T) {
	type args struct {
		data    string
		replace string
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: `同是奇数`,
			args: args{
				data:    `abcde`,
				replace: `***`,
			},
			want: `a***e`,
		},
		{
			name: `偶数`,
			args: args{
				data:    `abcdef`,
				replace: `****`,
			},
			want: `a****f`,
		},
		{
			name: `原来奇数替换偶数`,
			args: args{
				data:    `abcdefg`,
				replace: `****`,
			},
			want: `a****fg`,
		},
		{
			name: `原来偶数替换奇数`,
			args: args{
				data:    `abcdef`,
				replace: `***`,
			},
			want: `a***ef`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HideSpecificLength(tt.args.data, tt.args.replace)

			require.Equal(t, tt.want, got)
		})
	}
}

func TestHideSpecificLengthWithLength(t *testing.T) {
	t.Log(HideSpecificLengthWithLength(`123456789`, `**`, 4))
}
