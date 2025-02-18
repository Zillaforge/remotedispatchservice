package common

type Registry struct {
	Name                   string
	Host                   string
	Username               string
	Password               string
	DockerDaemonSocketPath string
	// Path 為放置 Image .tar 的目錄
	Path string
	_    struct{}
}

const RegistryType string = "registry"
