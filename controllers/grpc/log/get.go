package job

import (
	cnt "RemoteDispatchService/constants"
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

/*
GetLog 以串流方式回傳 Log 資訊。

errors:
- 14000000(internal server error)
- 14090001(log file %s not found)
*/
func (m *Method) GetLog(input *pb.GetLogInput, stream pb.LogCRUDController_GetLogServer) (err error) {
	name := filepath.Join(mviper.GetString("dispatch.system_path"), "logs", input.Path)
	zap.L().Info(fmt.Sprintf("Reading %s ...", name))
	if _, statErr := os.Stat(name); statErr != nil {
		if os.IsNotExist(statErr) {
			return tkErr.New(cCnt.GRPCLogFileNotFoundErr, input.Path)
		}
		zap.L().With(
			zap.String(cnt.GRPC, "os.Stat(...)"),
			zap.String("name", name),
		).Error(statErr.Error())
		return tkErr.New(cCnt.GRPCInternalServerErr).WithInner(statErr)
	}

	// 開啟檔案
	file, openErr := os.Open(name)
	if openErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "os.Open(...)"),
			zap.String("name", name),
		).Error(openErr.Error())
		return tkErr.New(cCnt.GRPCInternalServerErr).WithInner(openErr)
	}
	defer file.Close()

	// 以一行為單位，讀完一行以串流方式將內容送出
	fileScanner := bufio.NewScanner(file)
	fileScanner.Split(bufio.ScanLines)
	for fileScanner.Scan() {
		stream.Send(&pb.GetLogOutput{
			Content: fileScanner.Text(),
		})
	}
	return nil
}
