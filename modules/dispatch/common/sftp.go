package common

type SFTP struct {
	Name     string
	Host     string
	Username string
	KeyFile  string
	Path     string
	_        struct{}
}

const SFTPType string = "sftp"
