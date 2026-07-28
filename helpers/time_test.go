package helpers

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDataCal(t *testing.T) {
	type args struct {
		date int
		add  int
	}

	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: `加负值`,
			args: args{
				date: 20210918,
				add:  -1,
			},
			want: 20210917,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DataCal(tt.args.date, tt.args.add); got != tt.want {
				t.Errorf("DataCal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBeginningOfDay(t *testing.T) {
	tests := []struct {
		want time.Time
		name string
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BeginningOfDay(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BeginningOfDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRange_UnMarshal(t *testing.T) {
	data := `{
	"a":{
		"min":1,
		"max":2
	},
	"b":{
		"min":3,
		"max":4
	}
	}
`

	type temp struct {
		A Range `json:"a"`
		B Range `json:"b"`
	}

	result := &temp{}

	require.NoError(t, json.Unmarshal([]byte(data), result))

	require.EqualValues(t, 1, result.A.Min)
	require.EqualValues(t, 2, result.A.Max)

	require.EqualValues(t, 3, result.B.Min)
	require.EqualValues(t, 4, result.B.Max)
}

func TestTime_UnmarshalJSON(t *testing.T) {
	var (
		expected Time
	)

	SetTimeZone(time.UTC)

	tests := []struct {
		name    string
		args    string
		t       int64
		wantErr bool
	}{
		{
			name:    `空字符串`,
			args:    ``,
			wantErr: false,
			t:       0,
		},

		{
			name:    `起点年月日19700101`,
			args:    `19700101`,
			wantErr: false,
			t:       0,
		},
		{
			name:    `起点年月日第二天19700102`,
			args:    `19700102`,
			wantErr: false,
			t:       86400,
		},
		{
			name:    `时间戳`,
			args:    `1717495934`,
			wantErr: false,
			t:       1717495934,
		},
		{
			name:    `完整到日`,
			args:    `1717495934`,
			wantErr: false,
			t:       1717495934,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := expected.UnmarshalJSON([]byte(tt.args))

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			t.Log(expected.Unix())

			require.EqualValues(t, tt.t, expected.Unix())
		})
	}
}

func TestBeginningOfDayInDefaultWithTime(t *testing.T) {
	type args struct {
		t time.Time
	}

	var (
		err error
	)

	defaultOffset = time.Hour * 5

	beijing, err = time.LoadLocation(beijingLocation)

	require.NoError(t, err)

	type testCase struct {
		args args
		want time.Time
		name string
	}

	var tests []testCase

	for i := 0; i < 23; i++ {
		if i < 19 {
			tests = append(tests, testCase{
				name: fmt.Sprintf(`北京时间20240628[%d]00`, 0),
				args: args{t: time.Date(2024, 6, 28, i, 00, 0, 0, beijing)},
				want: time.Date(2024, 6, 28, 00, 00, 0, 0, beijing),
			})
			tests = append(tests, testCase{
				name: fmt.Sprintf(`北京时间20240628[%d]5959`, 0),
				args: args{t: time.Date(2024, 6, 28, i, 59, 59, 0, beijing)},
				want: time.Date(2024, 6, 28, 00, 00, 0, 0, beijing),
			})
		} else {
			tests = append(tests, testCase{
				name: fmt.Sprintf(`北京时间20240628[%d]00`, 0),
				args: args{t: time.Date(2024, 6, 28, i, 00, 0, 0, beijing)},
				want: time.Date(2024, 6, 29, 00, 00, 0, 0, beijing),
			},
			)

			tests = append(tests, testCase{
				name: fmt.Sprintf(`北京时间20240628[%d]5959`, 0),
				args: args{t: time.Date(2024, 6, 28, i, 59, 59, 0, beijing)},
				want: time.Date(2024, 6, 29, 00, 00, 0, 0, beijing),
			},
			)
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BeginningOfDayInDefaultWithTime(tt.args.t); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BeginningOfDayInDefaultWithTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDST(t *testing.T) {
	location, err := time.LoadLocation(`America/New_York`)
	require.NoError(t, err)

	now := time.Date(2025, 3, 8, 0, 0, 0, 0, location)

	for i := -24; i < 24; i++ {
		now = now.Add(time.Hour)
		t.Log(now.String(), now.IsDST())
	}
}
