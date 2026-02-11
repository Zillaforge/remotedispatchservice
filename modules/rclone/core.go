package rclone

import (
	cnt "RemoteDispatchService/constants"
	"math/rand"

	tkErr "github.com/Zillaforge/toolkits/errors"
)

const _syncURL = "http://%s/sync/sync"
const _copyURL = "http://%s/sync/copy"
const _getStateURL = "http://%s/core/stats"
const _jobStatusURL = "http://%s/job/status"
const _purgeURL = "http://%s/operations/purge"
const _copyFileURL = "http://%s/operations/copyfile"
const _deleteFileURL = "http://%s/operations/deletefile"
const _getCapacityURL = "http://%s/operations/size"
const _listURL = "http://%s/operations/list"

var _hosts []string

func Init(hosts []string) (err error) {
	if len(hosts) == 0 {
		return tkErr.New(cnt.ModuleInternalServerErr)
	}
	_hosts = hosts
	return nil
}

func GetRandHost() (host string) {
	return _hosts[rand.Intn(len(_hosts))]
}
