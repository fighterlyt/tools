package config_test

import (
	"context"
	"testing"

	"github.com/davecgh/go-spew/spew"
	"github.com/fighterlyt/tools/config"
	"github.com/stretchr/testify/require"
)

func TestBuild(t *testing.T) {
	type args struct {
		ctx       context.Context
		name      string
		nacosName string
	}

	tests := []struct {
		wantCfg      *config.Config
		wantResource *config.Resource
		args         args
		name         string
		wantErr      bool
	}{
		{
			name: `正确的`,
			args: args{
				ctx:       context.TODO(),
				name:      "base.toml",
				nacosName: "agent",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testCon := &testConfig{}

			cfg, resource, err := config.Build(tt.args.ctx, tt.args.name, tt.args.nacosName, map[string]any{
				`test`: testCon,
			}, nil)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				spew.Dump(cfg)
				require.NotNil(t, resource.Engine())
			}
		})
	}
}

type testConfig struct {
	B string `toml:"b"`
	A int    `toml:"a"`
}
