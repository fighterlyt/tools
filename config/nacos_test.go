package config

import (
	"testing"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/fighterlyt/log"
	"github.com/fighterlyt/tools/viper/nacos"
	"github.com/stretchr/testify/require"
)

func TestNewBaseResource(t *testing.T) {
	baseCfg := &log.Config{}
	specificCfg := &log.Config{}

	nacosDebug = true

	n := NewNacos(nacos.Option{
		URL:         `127.0.0.1`,                            // nacos server 多地址需要地址用;号隔开，如 Url: "loc1;loc2;loc3"
		Port:        8848,                                   // nacos server端口号
		NameSpaceID: `569085b4-27dd-411b-9c32-64d0c9765bb2`, // nacos namespace
		GroupName:   `Movie`,
		LogDir:      "",
		LogLevel:    "",
		TimeoutMs:   0,
		FileType:    nacos.Toml,
	}, &nacos.Section{
		Title: "base",
		Name:  `logger`,
		Value: baseCfg,
	},
		&nacos.Section{
			Title: "specific",
			Name:  "logger",
			Value: specificCfg,
		},
	)

	require.NoError(t, n.Build())

	for {
		t.Log(`specific`, specificCfg)
		t.Log(`base`, baseCfg)
		time.Sleep(time.Second)
	}
}

func TestNacosMap(t *testing.T) {
	specificCfg := map[string]map[string]string{}

	nacosDebug = true

	n := NewNacos(nacos.Option{
		URL:         `nacos.test-env.net`,                   // nacos server 多地址需要地址用;号隔开，如 Url: "loc1;loc2;loc3"
		Port:        8848,                                   // nacos server端口号
		NameSpaceID: `7f5ce185-5c1d-4c4b-99b4-281e4c8e457f`, // nacos namespace
		GroupName:   `MOVIE`,
		LogDir:      "",
		LogLevel:    "",
		TimeoutMs:   0,
		FileType:    nacos.Toml,
	},
		&nacos.Section{
			Title: "mobile",
			Name:  "template-api",
			Value: &specificCfg,
		},
	)

	require.NoError(t, n.Build())

	spew.Dump(specificCfg)
}
