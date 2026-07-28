package config

import (
	"fmt"
	"time"

	"github.com/fighterlyt/tools/viper/nacos"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

var (
	nacosDebug     = false
	staticSections = make(map[string]struct{}, 10)
)

func SetStaticSection(sectionNames ...string) {
	for _, sectionName := range sectionNames {
		staticSections[sectionName] = struct{}{}
	}
}

func debugPrintln(value ...interface{}) {
	if !nacosDebug {
		return
	}

	fmt.Println(value...)
}

type Nacos struct {
	link map[string][]*nacos.Section
	nacos.Option
}

func NewNacos(option nacos.Option, sections ...*nacos.Section) *Nacos {
	result := &Nacos{Option: option, link: make(map[string][]*nacos.Section, len(sections))}

	for i := range sections {
		result.link[sections[i].Name] = append(result.link[sections[i].Name], sections[i])
	}

	return result
}

func (n Nacos) ToOption() *nacos.Option {
	return &n.Option
}

func (n Nacos) Build() error {
	nacos.SetOptions(n.ToOption())

	var (
		err error
	)

	for name := range n.link {
		if err = n.buildSingleLink(name); err != nil {
			return errors.Wrapf(err, `构建章节[%s]`, name)
		}
	}

	return nil
}

func (n Nacos) decode(name string, temp *viper.Viper) error {
	var (
		err           error
		marshaledData []byte
	)

	for i := range n.link[name] {
		section := n.link[name][i]
		nacos.Register(section)

		if marshaledData, err = nacos.GetEncode(n.FileType)(temp.Get(section.Title)); err != nil {
			return errors.Wrapf(err, `序列化[%s][%s]`, name, section.Title)
		}

		debugPrintln(temp.Get(section.Title), string(marshaledData), section.Title)

		if err = nacos.GetDecode(n.FileType)(marshaledData, section.Value); err != nil { // 读取
			return errors.Wrapf(err, `反序列化[%s][%s]`, name, section.Title)
		}
	}

	return nil
}

func (n Nacos) buildPrepare(name string) (temp *viper.Viper, err error) {
	temp = viper.New()

	if err = temp.AddRemoteProvider(`nacos`, n.URL, name); err != nil {
		return nil, errors.Wrapf(err, `AddRemoteProvider[%s]`, name)
	}

	temp.SetConfigType(n.FileType)

	if err = temp.ReadRemoteConfig(); err != nil {
		return nil, errors.Wrapf(err, `ReadRemoteConfig[%s]`, name)
	}

	return temp, nil
}

func (n Nacos) buildSingleLink(name string) error {
	var (
		temp *viper.Viper
		err  error
	)

	if temp, err = n.buildPrepare(name); err != nil {
		return err
	}

	if err = n.decode(name, temp); err != nil {
		return err
	}

	go n.loopDecode(name, temp)

	if _, exist := staticSections[name]; !exist {
		if err = temp.WatchRemoteConfigOnChannel(); err != nil {
			return errors.Wrapf(err, `WatchRemoteConfigOnChannel[%s]`, name)
		}
	}

	return nil
}

func (n Nacos) loopDecode(name string, temp *viper.Viper) {
	defer func() {
		if x := recover(); x != nil {
			println(`panic`, x)
		}
	}()

	for {
		if err := n.decode(name, temp); err != nil {
			println(`decode`, err.Error())
		}

		time.Sleep(time.Minute)
	}
}
