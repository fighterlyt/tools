package gorm

import (
	"os"
	"testing"

	"github.com/fighterlyt/tools/tracing"
)

func TestMain(m *testing.M) {
	_ = tracing.Init(tracing.NewInitArgument(`dbServ`, `dev`, ``, false))

	os.Exit(m.Run())
}
