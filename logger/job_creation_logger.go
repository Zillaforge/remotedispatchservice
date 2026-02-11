package logger

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
	"github.com/Zillaforge/toolkits/mviper"
)

var _jobCreationLogger *lumberjack.Logger

func NewJobCreationParams() *JobCreationFormatterParams {
	j := new(JobCreationFormatterParams)
	j.CloudInfraLogType = "json"
	j.Action.Time = time.Now().Format(RFC3339Milli)
	return j
}

func InitJobCreationLogger(fileName string) {
	_jobCreationLogger = &lumberjack.Logger{
		Filename:   filepath.Join(mviper.GetString("RemoteDispatchService.logger.job_creation_log.path"), fileName),
		MaxSize:    mviper.GetInt("RemoteDispatchService.logger.job_creation_log.max_size"),    // MB
		MaxBackups: mviper.GetInt("RemoteDispatchService.logger.job_creation_log.max_backups"), // how many backup for log file.
		MaxAge:     mviper.GetInt("RemoteDispatchService.logger.job_creation_log.max_age"),
		Compress:   mviper.GetBool("RemoteDispatchService.logger.job_creation_log.compress"),
	}
}

func (j *JobCreationFormatterParams) writer() {
	accessMarshal, _ := json.Marshal(j)
	go _jobCreationLogger.Write([]byte(fmt.Sprintf("%s\n", accessMarshal)))
}
