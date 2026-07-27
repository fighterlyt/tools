package gorm

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	dbServ *DBServ
	err    error
	dsn    = "root:@tcp(rocky:4000)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db     *gorm.DB
	ctx    = context.Background()
)

func TestMapQuery(t *testing.T) {
	TestDB(t)

	var (
		count int64
	)

	query := map[string]string{
		`大写`: `ABC`,
		`小写`: `abc`,
		`混杂`: `aBC`,
	}

	for k, v := range query {
		t.Run(k, func(t *testing.T) {
			scope := func(db *gorm.DB) *gorm.DB {
				db.Where(fmt.Sprintf("STRCMP(table_name,'%s' COLLATE utf8mb4_0900_ai_ci) =?", v), 0)

				return db
			}

			require.NoError(t, db.Model(upgradeLog{}).Scopes(scope).Count(&count).Error)

			require.EqualValues(t, 1, count)
		})
	}
}
func TestDB(t *testing.T) {
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	require.NoError(t, err)
}

func TestNewDBServ(t *testing.T) {
	var (
		records []Test1
	)

	TestDB(t)

	dbServ = NewDBServ(db, Test{}, `upgrade`)

	// dbServ.skipUpgrade = true

	require.NoError(t, dbServ.AutoMigrate(ctx))

	_, err = dbServ.List(context.TODO(), nil, nil, false, &records)

	require.NoError(t, err)

	t.Log(len(records))
}

func TestFillData(t *testing.T) {
	TestNewDBServ(t)

	for i := 0; i < 10; i++ {
		test := &Test{
			Base: NewBase(fmt.Sprintf(`%d`, i), `1.0`),
			A:    int64(i),
		}

		_, err = dbServ.CreateInBatch(context.TODO(), nil, test, 1)

		require.NoError(t, err)
	}
}

type Test struct {
	*Base
	Embed
	C Embed   `gorm:"column:c;comment:c"`
	D Decimal `gorm:"column:d"`
	A int64   `gorm:"column:a;comment:a"`
	B int64   `gorm:"column:b;comment:b"`
}

func (t Test) Version() string {
	return `1.3`
}

func (t Test) UpgradeData(ctx context.Context) (code string, result map[string]any, err error) {
	return t.Code, map[string]any{
		`a`: fmt.Sprintf(`%d*`, t.A),
		`d`: Map[string, Decimal]{
			`A`: t.D,
		},
	}, nil
}

func (t Test) UpgradeType() UpgradeType {
	return Test1{}
}

type Decimal struct {
	decimal.Decimal
}

type Test1 struct {
	*Base
	D Map[string, Decimal] `gorm:"column:d"`
	Embed
	C Embed  `gorm:"column:c;comment:c"`
	A string `gorm:"column:a"`
	B int64  `gorm:"column:b;comment:b"`
}

func (Test1) TableName() string {
	return `upgrade`
}
func (Test1) Wrap() schema.Tabler {
	return Test2{}
}
func (Test) TableName() string {
	return `upgrade`
}

type Test2 Test1

func (t Test2) TableName() string {
	return UpgradeTemp
}

type Embed struct {
	D string
	C int
}

func TestCopyDifferent(t *testing.T) {
	var (
		a = &Test1{
			Base: &Base{},
		}
		b = Test{
			Base: NewBase(`1`, `1.0`),
			A:    1,
			B:    2,
			Embed: Embed{
				C: 3,
				D: "4",
			},
			C: Embed{
				C: 5,
				D: "6",
			},
			D: Decimal{Decimal: decimal.New(7, 0)},
		}
	)

	copyDifferent(reflect.ValueOf(b), reflect.ValueOf(a), map[string]any{`a`: `1`, `d`: Map[string, Decimal]{
		`A`: b.D,
	}})

	t.Log(a.Base, a)
}
