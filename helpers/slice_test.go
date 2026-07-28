package helpers

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/fighterlyt/log"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	testLogger, _ = log.NewEasyLogger(true, false, ``, `test`)
)

func TestRemoveDuplicate(t *testing.T) {
	type args[T comparable] struct {
		slice []T
	}

	type testCase[T comparable] struct {
		name string
		args args[T]
		want []T
	}

	tests := []testCase[int64]{
		{
			name: `整数数组`,
			args: args[int64]{
				slice: []int64{1, 2, 3, 2, 1},
			},
			want: []int64{1, 2, 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RemoveDuplicate(tt.args.slice); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveDuplicate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRemoveDuplicateString(t *testing.T) {
	type args[T comparable] struct {
		slice []T
	}

	type testCase[T comparable] struct {
		name string
		args args[T]
		want []T
	}

	tests := []testCase[string]{
		{
			name: `整数数组`,
			args: args[string]{
				slice: []string{`1`, `2`, `3`, `2`, `1`},
			},
			want: []string{`1`, `2`, `3`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RemoveDuplicate(tt.args.slice); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveDuplicate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTaken(t *testing.T) {
	data := []int64{1, 2, 3, 4}

	taken, left := Take(data, func(i int64) bool {
		return i%2 == 0
	})

	t.Log(`taken`, taken)
	t.Log(`left`, left)
}

func TestSlice_Slice(t *testing.T) {
	var (
		a *Slice[int]
		b = NewSlice[int](2)
	)

	b.Append(1)

	t.Log(a.Slice())

	t.Log(b.Slice())
}

type testStruct struct {
	b string
	a int
}

func TestRemoveDuplicateGeneric(t *testing.T) {
	slice := []testStruct{
		{
			a: 1,
			b: "a",
		},
		{
			a: 2,
			b: "a",
		},
	}

	result := RemoveDuplicateGeneric(slice, func(a testStruct) string {
		return a.b
	})

	require.Len(t, result, 1)

	t.Log(result[0])
}

func TestEqualSlice(t *testing.T) {
	type args[T comparable] struct {
		one     []T
		another []T
	}

	type testCase[T comparable] struct {
		name string
		args args[T]
		want bool
	}

	tests := []testCase[int]{
		{
			name: `整数，无重复，相等`,
			args: args[int]{
				one:     []int{1, 2, 3},
				another: []int{1, 2, 3},
			},
			want: true,
		},
		{
			name: `整数，无重复，多`,
			args: args[int]{
				one:     []int{1, 2, 3, 4},
				another: []int{1, 2, 3},
			},
			want: false,
		},
		{
			name: `整数，无重复，少`,
			args: args[int]{
				one:     []int{1, 2},
				another: []int{1, 2, 3},
			},
			want: false,
		},
		{
			name: `整数，无重复，数量相同，不等`,
			args: args[int]{
				one:     []int{1, 2, 4},
				another: []int{1, 2, 3},
			},
			want: false,
		},
		{
			name: `整数，有重复，相等`,
			args: args[int]{
				one:     []int{1, 2, 3, 3},
				another: []int{1, 2, 3, 3},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EqualSlice(tt.args.one, tt.args.another); got != tt.want {
				t.Errorf("EqualSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMyEqualSliceUpdate(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{
		DryRun: true,
		// Logger: gormlogger.NewLogger(testLogger.AddCallerSkip(2), 1, nil),
	})

	require.NoErrorf(t, err, `opening gorm database`)

	testStruct := TestStruct{Slice: []string{`a`, `b`, `c`}}

	require.NoError(t, db.Model(&testStruct).Where("id = ?", 1).Updates(testStruct.Slice.UpdateAdd(``, `slice`, true)).Error)
}

func NewMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoErrorf(t, err, `opening a stub database connection`)

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})

	require.NoErrorf(t, err, `opening gorm database`)

	return gormDB, mock
}

var (
	testDB *gorm.DB
	dsn    = `root:@tcp(127.0.0.1:4000)/test?charset=utf8mb4&parseTime=True&loc=Local`
	err    error
)

type TestStruct struct {
	Slice Slice[string] `gorm:"column:slice" json:"slice"`
	ID    int64         `gorm:"primaryKey"`
}

func (TestStruct) TableName() string {
	return `test_update_slice`
}

func (t TestStruct) MarshalBinary() ([]byte, error) {
	return json.Marshal(t)
}

func (t *TestStruct) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, t)
}

func TestNewUpdateDB(t *testing.T) {
	// logger, _ := log.NewEasyLogger(true, false, ``, `testSlice`)

	testDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		// Logger: gormlogger.NewLogger(logger.Derive(`mysql`).SetLevel(zapcore.DebugLevel), 1, nil),
	})

	require.NoErrorf(t, err, `opening gorm database`)

	require.NoError(t, testDB.AutoMigrate(TestStruct{}), `创建表`)
}

func AddTestSliceData(t *testing.T) int64 {
	testData := TestStruct{Slice: Slice[string]{"aod123", "data456", "test789"}}

	err := testDB.Create(&testData).Error

	require.NoError(t, err, `添加slice测试数据`)

	return testData.ID
}

func TestSliceUpdateSet(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)

	testStruct := TestStruct{Slice: []string{`a`, `b`, `c`}}

	err := testDB.Model(&testStruct).Where("id = ?", id).Updates(testStruct.Slice.UpdateSet(``, `slice`)).Error

	require.NoError(t, err, `更新:用参数替换数据库当前值`)
}

func TestSliceUpdateAdd(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)

	testStruct := TestStruct{Slice: []string{`d`, `e`, `f`}}

	err := testDB.Model(&testStruct).Where("id = ?", id).Updates(testStruct.Slice.UpdateAdd(``, `slice`, true)).Error

	require.NoError(t, err, `更新:参数添加到数据库当前值`)
}

func TestSliceUpdateReset(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)

	testStruct := TestStruct{Slice: []string{`d`, `e`, `f`}}

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Updates(testStruct.Slice.UpdateReset(``, `slice`)).Error

	require.NoError(t, err, `删除:清空数据库当前值`)
}

func TestSliceUpdateRemove(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)

	removedTags := Slice[string]{"aod123"}

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Updates(removedTags.UpdateRemove(``, `slice`)).Error

	require.NoError(t, err, `删除:从数据库当前值中移除参数`)
}

func TestSliceQueryHasAny(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)
	ctx := context.TODO()

	result := &TestStruct{}

	queryHasTags := Slice[string]{"aod123", "temp"}

	ctx, scope := queryHasTags.QueryHasAny(ctx, ``, `slice`)
	require.NoError(t, GetQueryError(ctx), `查询:只要有其中任意一个就ok条件错误`)

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Scopes(scope).Find(&result).Error

	require.NoError(t, err, `查询:只要有其中任意一个就ok了`)

	t.Log(result)
}

func TestSliceQueryHasAll(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)
	ctx := context.TODO()

	result := &TestStruct{}

	queryHasAllTags := Slice[string]{"aod123", "data456"}

	ctx, scope := queryHasAllTags.QueryHasAll(ctx, ``, `slice`)
	require.NoError(t, GetQueryError(ctx), `查询:必须具备其中全部值条件错误`)

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Scopes(scope).Find(&result).Error

	require.NoError(t, err, `查询:必须具备其中全部值`)

	t.Log(result)
}

func TestSliceQueryNotHaveAny(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)
	ctx := context.TODO()

	result := &TestStruct{}

	queryNotHaveTags := Slice[string]{"aod123", "123123"}

	ctx, scope := queryNotHaveTags.QueryNotHaveAny(ctx, ``, `slice`)
	require.NoError(t, GetQueryError(ctx), `查询:必须没有其中任意一个值条件错误`)

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Scopes(scope).Find(&result).Error

	require.NoError(t, err, `查询:必须没有其中任意一个值`)

	t.Log(result)
}

func TestSliceQueryError(t *testing.T) {
	TestNewUpdateDB(t)
	id := AddTestSliceData(t)
	ctx := context.TODO()

	result := &TestStruct{}

	// 模拟错误情况：Slice 中包含一个无法被序列化的值
	type UnsupportedType struct {
		Func func() // JSON 序列化无法处理函数类型
	}

	queryTags := Slice[UnsupportedType]{
		{Func: func() {}},
	}

	ctx, scope := queryTags.QueryHasAny(ctx, ``, `slice`)
	require.NoError(t, GetQueryError(ctx), `查询:条件错误的情况`)

	err := testDB.Model(&TestStruct{}).Where("id = ?", id).Scopes(scope).Find(&result).Error

	require.NoError(t, err, `查询:条件错误的情况`)

	t.Log(result)
}

func TestCappedSlice_Append(t *testing.T) {
	slice := NewCappedSlice[int](10)

	for i := 0; i < 20; i++ {
		slice.Append(i)

		t.Logf(`after append %d:%v`, i, slice.Slice())
	}
}

func TestCappedSlice_AppendWithFill(t *testing.T) {
	var (
		slice = NewCappedSlice[int](10)
	)

	for i := 0; i < 20; i++ {
		slice.AppendWithFill(i*3, func(previous, current int) ([]int, bool) {
			if current == 0 {
				return nil, false
			}

			return []int{current - 2, current - 1}, true
		})

		t.Logf(`after append %d:%v`, i, slice.Slice())
	}
}

func TestFillSlice(t *testing.T) {
	data := []int{1, 3, 5, 7}

	t.Log(FillSlice(data, func(i int) (int, bool) {
		return i + 1, true
	}))
}

func TestSortSliceBySlice(t *testing.T) {
	type args[T any, V comparable] struct {
		data     []T
		getField func(T) V
		orders   []V
		lack     bool
	}
	type testCase[T any, V comparable] struct {
		name     string
		args     args[T, V]
		expected []T
	}

	var (
		first  = sliceSort{A: 1}
		forth  = sliceSort{A: 4}
		seven  = sliceSort{A: 7}
		toSort = []sliceSort{
			first, forth, seven,
		}
		getField = func(sort sliceSort) int {
			return sort.A
		}
	)
	tests := []testCase[sliceSort, int]{
		{
			name: `排序字段都有,增序`,
			args: args[sliceSort, int]{
				data:     toSort,
				getField: getField,
				orders:   []int{1, 4, 7},
			},
			expected: []sliceSort{first, forth, seven},
		},

		{
			name: `排序字段都有,降序`,
			args: args[sliceSort, int]{
				data:     toSort,
				getField: getField,
				orders:   []int{7, 4, 1},
			},
			expected: []sliceSort{seven, forth, first},
		},
		{
			name: `排序字段没有则靠后,降序`,
			args: args[sliceSort, int]{
				data:     toSort,
				getField: getField,
				orders:   []int{7, 1},
				lack:     false,
			},
			expected: []sliceSort{seven, first, forth},
		},
		{
			name: `排序字段没有则靠前,降序`,
			args: args[sliceSort, int]{
				data:     toSort,
				getField: getField,
				orders:   []int{7, 1},
				lack:     true,
			},
			expected: []sliceSort{forth, seven, first},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortSliceBySlice(tt.args.data, tt.args.getField, tt.args.orders, tt.args.lack)

			require.Len(t, tt.args.data, len(tt.expected))

			for i := range tt.expected {
				require.Equal(t, tt.expected[i], tt.args.data[i])
			}
		})
	}
}

type sliceSort struct {
	A int
}

func (s sliceSort) Equal(another sliceSort) bool {
	return s.A == another.A
}

func TestCount(t *testing.T) {
	type args[T any] struct {
		slice  []T
		filter func(T) bool
	}
	type testCase[T any] struct {
		name string
		args args[T]
		want int
	}
	tests := []testCase[int]{
		{
			name: `没有过滤器`,
			args: args[int]{
				slice: []int{1, 2, 3},
			},
			want: 3,
		},
		{
			name: `有过滤器,只算偶数`,
			args: args[int]{
				slice: []int{1, 2, 3},
				filter: func(i int) bool {
					return i%2 == 0
				},
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Count(tt.args.slice, tt.args.filter); got != tt.want {
				t.Errorf("Count() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	type args[T any] struct {
		slice  []T
		remove func(T) bool
	}
	type testCase[T any] struct {
		name string
		args args[T]
		want []T
	}
	tests := []testCase[testStruct]{
		{
			name: `移出.b==b的`,
			args: args[testStruct]{
				slice: []testStruct{
					{
						a: 1,
						b: `b`,
					},
					{
						a: 2,
						b: `a`,
					},
				},
				remove: func(t testStruct) bool {
					return t.b == `b`
				},
			},
			want: []testStruct{{
				a: 2, b: `a`,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Remove(tt.args.slice, tt.args.remove); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Remove() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	type args[T any] struct {
		slice  []T
		remove func(T) bool
	}
	type testCase[T any] struct {
		name string
		args args[T]
		want []T
	}
	tests := []testCase[testStruct]{
		{
			name: `筛选.b!=b的`,
			args: args[testStruct]{
				slice: []testStruct{
					{
						a: 1,
						b: `b`,
					},
					{
						a: 2,
						b: `a`,
					},
				},
				remove: func(t testStruct) bool {
					return t.b != `b`
				},
			},
			want: []testStruct{{
				a: 2, b: `a`,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Filter(tt.args.slice, tt.args.remove); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Remove() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFirst(t *testing.T) {
	type args[T any] struct {
		slice  []T
		filter func(T) bool
	}
	type testCase[T any] struct {
		name       string
		args       args[T]
		wantResult T
		wantFound  bool
	}
	tests := []testCase[int]{
		{
			name: `返回第一个偶数`,
			args: args[int]{
				slice: []int{1, 2, 3},
				filter: func(i int) bool {
					return i%2 == 0
				},
			},
			wantFound:  true,
			wantResult: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResult, gotFound := First(tt.args.slice, tt.args.filter)
			require.Equal(t, tt.wantResult, gotResult)
			require.Equal(t, tt.wantFound, gotFound)
		})
	}
}

func TestExtract(t *testing.T) {
	type args[T any, V any] struct {
		slice   []T
		extract func(T) V
	}
	type testCase[T any, V any] struct {
		name string
		args args[T, V]
		want []V
	}
	tests := []testCase[testStruct, int]{
		{
			name: `提取struct`,
			args: args[testStruct, int]{
				slice: []testStruct{
					{
						a: 1,
						b: `b`,
					},
					{
						a: 2,
						b: `a`,
					},
				},
				extract: func(t testStruct) int {
					return t.a
				},
			},
			want: []int{1, 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Extract(tt.args.slice, tt.args.extract); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Extract() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFillInt(t *testing.T) {
	type args[T int, V int] struct {
		slice    []T
		getIndex func(T) V
		minOrder *V
		maxOrder *V
		next     func(V) (V, error)
		compare  func(V, V) bool
		newT     func(V) T
	}
	type testCase[T int, V int] struct {
		name       string
		args       args[T, V]
		wantResult []T
		wantErr    bool
	}

	var (
		minOrder = -10
		maxOrder = 15
	)
	tests := []testCase[int, int]{
		{
			name: `只补充中间`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 1, nil
				},
			},
			wantErr:    false,
			wantResult: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			name: `只补充中间,间隔 2`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				compare: func(i int, i2 int) bool {
					return i < i2
				},
				next: func(i int) (v int, err error) {
					return i + 2, nil
				},
			},
			wantErr:    false,
			wantResult: []int{1, 3, 5, 7, 9, 10},
		},

		{
			name: `只补充中间和前`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				minOrder: &minOrder,
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 1, nil
				},
			},
			wantErr:    false,
			wantResult: []int{-10, -9, -8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			name: `只补充中间和前,+2`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				minOrder: &minOrder,
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 2, nil
				},
			},
			wantErr:    false,
			wantResult: []int{-10, -8, -6, -4, -2, 0, 1, 3, 5, 7, 9, 10},
		},
		{
			name: `完全补充,+2`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				minOrder: &minOrder,
				maxOrder: &maxOrder,
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 2, nil
				},
			},
			wantErr:    false,
			wantResult: []int{-10, -8, -6, -4, -2, 0, 1, 3, 5, 7, 9, 10, 12, 14, 15},
		},
		{
			name: `完全补充,+1`,
			args: args[int, int]{
				slice: []int{1, 10},
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				minOrder: &minOrder,
				maxOrder: &maxOrder,
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 1, nil
				},
			},
			wantErr:    false,
			wantResult: []int{-10, -9, -8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		},

		{
			name: `完全补充,+1,原始数据为 nil`,
			args: args[int, int]{
				slice: nil,
				getIndex: func(i int) int {
					return i
				},
				newT: func(i int) int {
					return i
				},
				minOrder: &minOrder,
				maxOrder: &maxOrder,
				compare: func(i int, i2 int) bool {
					return i < i2
				},

				next: func(i int) (v int, err error) {
					return i + 1, nil
				},
			},
			wantErr:    false,
			wantResult: []int{-10, -9, -8, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResult, err := Fill(tt.args.slice, tt.args.getIndex, tt.args.minOrder, tt.args.maxOrder, tt.args.next, tt.args.compare, tt.args.newT)
			if (err != nil) != tt.wantErr {
				t.Errorf("Fill() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotResult, tt.wantResult) {
				t.Errorf("Fill() gotResult = %v, want %v", gotResult, tt.wantResult)
			}
		})
	}
}

func TestSlice_ForRange(t *testing.T) {
	var (
		count = 10
		slice = NewSlice[int64](count)
		ctx   = context.Background()
		r     = rand.New(rand.NewSource(time.Now().UnixNano()))
	)

	for i := 0; i < count; i++ {
		slice.Append(int64(i))
	}

	err = slice.ForRange(ctx, true, func(ctx context.Context, value int64) error {
		t.Log(value)

		switch reminder := r.Int() % 3; reminder {
		case 0:
			return nil
		case 1:
			return fmt.Errorf(`%d`, value)
		default:
			panic(`强项`)
		}

	}, false)

	require.Error(t, err)

	t.Log(err.Error())
}
