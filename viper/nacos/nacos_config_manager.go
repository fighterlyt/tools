package nacos

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"

	"github.com/spf13/viper"
)

type nacosConfigManager struct {
	client config_client.IConfigClient
	option *Option
	files  map[string][]*Section
	l      sync.RWMutex
}

func (cm *nacosConfigManager) Register(section *Section) {
	cm.l.Lock()
	defer cm.l.Unlock()
	cm.files[section.Name] = append(cm.files[section.Name], section)
}

func NewNacosConfigManager(option *Option) (*nacosConfigManager, error) {
	var serverConfigs []constant.ServerConfig

	urls := strings.Split(option.URL, ";")

	for _, url := range urls {
		serverConfigs = append(serverConfigs, constant.ServerConfig{
			IpAddr: url,
			Port:   option.Port,
		})
	}

	clientConfig := constant.ClientConfig{
		NamespaceId:         option.NameSpaceID,
		LogDir:              option.LogDir,
		LogLevel:            option.LogLevel,
		TimeoutMs:           option.TimeoutMs,
		NotLoadCacheAtStart: true,
		Username:            option.Username,
		Password:            option.Password,
		CacheDir:            `.`,
	}

	client, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig:  &clientConfig,
		ServerConfigs: serverConfigs,
	})
	if err != nil {
		return nil, err
	}

	manager := &nacosConfigManager{
		client: client,
		option: option,
		files:  make(map[string][]*Section, 10),
	}

	return manager, nil
}

func (cm *nacosConfigManager) Get(key string) ([]byte, error) {
	content, err := cm.client.GetConfig(vo.ConfigParam{
		DataId: key,
		Group:  cm.option.GroupName,
	})

	if len(content) == 0 {
		return nil, errors.New("Fetch config failed with DataId: " + key)
	}

	return []byte(content), err
}

func (cm *nacosConfigManager) getSectionData(section *Section, data string) string {
	start := fmt.Sprintf(`[%s]`, section.Title)
	startIndex := strings.Index(data, start)

	if startIndex == -1 {
		return ``
	}

	endIndex := strings.Index(data[startIndex+len(start):], `[`)

	if endIndex != -1 { // 非最后一个
		endIndex += startIndex + len(start)
	} else {
		endIndex = len(data) - 1
	}

	pureData := data[startIndex:endIndex]
	// 去掉空白(包括换行)
	pureData = strings.TrimPrefix(pureData, start)
	pureData = strings.TrimSpace(pureData)

	return pureData
}

func (cm *nacosConfigManager) getRemoteResponse(dataID string, data string) *viper.RemoteResponse {
	var (
		decodeFunc func([]byte, interface{}) error
		fallback   = &viper.RemoteResponse{
			Value: []byte(data),
			Error: nil,
		}
	)

	if decodeFunc = cm.getDecode(); decodeFunc == nil {
		return fallback
	}

	cm.l.RLock()
	defer cm.l.RUnlock()

	for _, value := range cm.files[dataID] {
		// 需要找到对应的章节section
		pureData := cm.getSectionData(value, dataID)

		if pureData == `` {
			continue
		}

		if err := decodeFunc([]byte(pureData), value.Value); err != nil {
			return &viper.RemoteResponse{
				Value: []byte(data),
				Error: err,
			}
		}

		return fallback
	}

	return fallback
}
func (cm *nacosConfigManager) Watch(key string, stop chan bool) <-chan *viper.RemoteResponse {
	resp := make(chan *viper.RemoteResponse)

	configParams := vo.ConfigParam{
		DataId: key,
		Group:  cm.option.GroupName,
		OnChange: func(namespace, group, dataId, data string) {
			resp <- cm.getRemoteResponse(dataId, data)
		},
	}

	err := cm.client.ListenConfig(configParams)
	if err != nil {
		log.Println("ListenConfig error occurred, msg: ", err)

		return nil
	}

	go func() {
		for range stop {
			_ = cm.client.CancelListenConfig(configParams)
			return
		}
	}()

	return resp
}

func (cm *nacosConfigManager) getDecode() func([]byte, interface{}) error {
	return GetDecode(cm.option.FileType)
}

func tomlMarshal(data interface{}) ([]byte, error) {
	if data == nil {
		return nil, nil
	}

	var (
		buf = new(bytes.Buffer)
	)

	if err := toml.NewEncoder(buf).Encode(data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

var (
	decodeFunc = map[string]func([]byte, interface{}) error{
		Toml: toml.Unmarshal,
	}
	encodeFunc = map[string]func(interface{}) ([]byte, error){
		Toml: tomlMarshal,
	}
)

func GetDecode(key string) func([]byte, interface{}) error {
	return decodeFunc[key]
}

func GetEncode(key string) func(interface{}) ([]byte, error) {
	return encodeFunc[key]
}

type Section struct {
	Value interface{}
	Title string
	Name  string
}
