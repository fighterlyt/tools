package helpers_test

import (
	"testing"

	"github.com/fighterlyt/tools/helpers"
)

func TestEnsureMapElement(t *testing.T) {
	var (
		m = map[string]*testEnsureMapElement{}
	)

	m = helpers.EnsureMapElement(m, `a`)

	m[`a`].A = 1

	t.Log(m[`a`].A)

	m = helpers.EnsureMapElement(m, `b`)

	m[`b`].A = m[`a`].A + 1

	t.Log(m[`b`].A)
}

type testEnsureMapElement struct {
	A int
}
