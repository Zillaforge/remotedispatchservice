package utility

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
)

func UploadFile(sftpClient *sftp.Client, localPath, remotePath string) error {
	localFile, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer localFile.Close()

	remoteFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return err
	}
	defer remoteFile.Close()

	_, err = io.Copy(remoteFile, localFile)
	return err
}

func UploadFolder(sftpClient *sftp.Client, localFolder, remoteFolder string) error {
	return filepath.Walk(localFolder, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(localFolder, path)
		if err != nil {
			return err
		}

		remotePath := filepath.Join(remoteFolder, relPath)

		if info.IsDir() {
			return sftpClient.MkdirAll(remotePath)
		}

		return UploadFile(sftpClient, path, remotePath)
	})
}
