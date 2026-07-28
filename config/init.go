package config

import (
	"context"
	"path/filepath"

	"github.com/fighterlyt/tools/viper/nacos"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

/*
Build 方法说明
参数:
*	ctx      	context.Context 上下文
*	name     	string         	配置文件的名称，包括路径
*	nacosName	string         	nacos名称
*	extend   	map[string]any 	扩展参数
返回值:
*	cfg      	*Config        	参数
*	resource 	*Resource      	资源
*	err      	error          	错误
*/
func Build(ctx context.Context, name, nacosName string, extend map[string]any, modifyConfig func(config *Config)) (cfg *Config, resource *Resource, err error) { //nolint:lll
	var (
		fileName = filepath.Base(name)
		base     *viper.Viper
		viperCfg *viper.Viper
	)

	base = viper.New()
	base.AddConfigPath(filepath.Dir(name))
	base.SetConfigName(fileName)
	base.SetConfigType(nacos.Toml)

	if err = base.ReadInConfig(); err != nil {
		return nil, nil, errors.Wrapf(err, "read base conf[%s]", name)
	}

	nacosOptions := &nacos.Option{
		URL:         base.GetString("nacos.url"),         // nacos server 多地址需要地址用;号隔开，如 Url: "loc1;loc2;loc3"
		Port:        base.GetUint64("nacos.port"),        // nacos server端口号
		NameSpaceID: base.GetString("nacos.namespaceId"), // nacos namespace
		GroupName:   base.GetString("nacos.groupName"),   // nacos group
		LogDir:      base.GetString("nacos.logDir"),
		LogLevel:    base.GetString("nacos.logLevel"),
		TimeoutMs:   base.GetUint64("nacos.timeoutMs"),
		FileType:    nacos.Toml,
	}

	nacos.SetOptions(nacosOptions)

	viperCfg = viper.New()

	if err = viperCfg.AddRemoteProvider("nacos", base.GetString("nacos.url"), nacosName); err != nil {
		return nil, nil, errors.Wrap(err, `AddRemoteProvider`)
	}

	viperCfg.SetConfigType(nacos.Toml)

	if err = viperCfg.ReadRemoteConfig(); err != nil {
		return nil, nil, errors.Wrap(err, `read remote  config`)
	}

	if err = viperCfg.WatchRemoteConfigOnChannel(); err != nil {
		return nil, nil, errors.Wrapf(err, `热更新`)
	}

	cfg = NewConfig(extend)

	if err = cfg.Read(*nacosOptions, nacosName); err != nil {
		return nil, nil, errors.Wrap(err, `读取数据`)
	}

	cfg.Cfg = base
	cfg.Remote = viperCfg

	if modifyConfig != nil {
		modifyConfig(cfg)
	}

	if resource, err = cfg.Build(ctx); err != nil {
		return nil, nil, errors.Wrap(err, `构建`)
	}

	return cfg, resource, nil
}
