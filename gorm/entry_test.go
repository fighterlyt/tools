package gorm

import (
	"os"
	"testing"

	"git.aaaahhj.cn/xg/base.git/tracing"
)

func TestMain(m *testing.M) {
	tracing.Init(tracing.NewInitArgument(`dbServ`, `dev`))

	os.Exit(m.Run())
}
