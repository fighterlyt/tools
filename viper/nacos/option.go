package nacos

type Option struct {
	URL         string `json:"url" toml:"url" yaml:"url"`
	NameSpaceID string `json:"nameSpaceID" toml:"nameSpaceID" yaml:"nameSpaceID"`
	GroupName   string `json:"groupName" toml:"groupName" yaml:"groupName"`
	LogDir      string `json:"logDir" toml:"logDir" yaml:"logDir"`
	LogLevel    string `json:"logLevel" toml:"logLevel" yaml:"logLevel"`
	FileType    string `json:"fileType"  toml:"fileType" yaml:"fileType"`
	Port        uint64 `json:"port" toml:"port" yaml:"port"`
	TimeoutMs   uint64 `json:"timeoutMs" toml:"timeoutMs" yaml:"timeoutMs"`
	Username    string `json:"username" toml:"username" yaml:"username"`
	Password    string `json:"password" toml:"password" yaml:"password"`
}

const (
	Toml = `toml`
)
