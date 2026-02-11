package grpc

import (
	cnt "RemoteDispatchService/constants"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
)

type StartPluginInput struct {
	Name               string
	Type               string
	SkipRecreateSocket bool
	BinaryPath         string
	ConfigPath         string
	SocketPath         string
	StartCmdArgs       map[string]interface{}
	_                  struct{}
}

var _plugins []*exec.Cmd

/*
StartPlugin ...

errors:
- 99000000(internal server error)
*/
func StartPlugin(input *StartPluginInput) (c *core, err error) {
	c = &core{
		name: input.Name,
		t:    input.Type,
	}
	if !input.SkipRecreateSocket {
		// 清除舊的 eventpublishplugin.sock
		os.Remove(input.SocketPath)

		// 檢查 binary 與 config file 是否都存在
		if _, err := os.Stat(input.BinaryPath); errors.Is(err, os.ErrNotExist) {
			zap.L().Error(fmt.Sprintf(cnt.PluginFileNotFoundErrMsg, input.BinaryPath))
			return nil, tkErr.New(cnt.PluginFileNotFoundErr, input.BinaryPath)
		}
		if _, err := os.Stat(input.ConfigPath); errors.Is(err, os.ErrNotExist) {
			zap.L().Error(fmt.Sprintf(cnt.PluginFileNotFoundErrMsg, input.ConfigPath))
			return nil, tkErr.New(cnt.PluginFileNotFoundErr, input.ConfigPath)
		}

		// 執行 eventpublishplugin 啟動指令
		cmd := exec.Command(input.BinaryPath, cmdArgs(input.ConfigPath, input.StartCmdArgs, "serve")...)
		// 打印執行指令
		zap.L().Info(fmt.Sprintf("eventpublishplugin startup command: %s", cmd.String()))
		if err := cmd.Start(); err != nil {
			zap.L().Error(err.Error())
			return nil, tkErr.New(cnt.PluginInternalServerErr)
		}

		_plugins = append(_plugins, cmd)
		c.cmd = cmd

		// 啟動監控 eventpublishplugin
		defer func() {
			go startMonitor(c)
		}()
	} else {
		// 檢查 socket 是否存在
		if _, err := os.Stat(input.SocketPath); errors.Is(err, os.ErrNotExist) {
			zap.L().Error(fmt.Sprintf(cnt.PluginFileNotFoundErrMsg, input.SocketPath))
			return nil, tkErr.New(cnt.PluginFileNotFoundErr, input.SocketPath)
		}
	}

	// 建立 eventpublishplugin 的 client 與 server 的連線
	newGRPCConnInput := &newGRPCConnInput{
		conn:       5,
		socketPath: input.SocketPath,
	}
	c.handler = newGRPCConn(newGRPCConnInput)
	return c, nil
}

func cmdArgs(configPath string, argMap map[string]interface{}, subCmd string) (args []string) {
	args = append(args, "-c", configPath)

	for key, value := range argMap {
		args = append(args, fmt.Sprintf("%v", key), fmt.Sprintf("%v", value))
	}

	args = append(args, subCmd)
	return
}

func startMonitor(c *core) {
	for {
		if c != nil && c.GetName() == "" {
			zap.L().Warn(fmt.Sprintf("%s plugin has broken ...", c.name))
			if err := c.cmd.Start(); err != nil {
				c.cmd.Process = nil
				zap.L().Warn(fmt.Sprintf("Create %s plugin again. But it's failed ...", c.name))
			} else {
				zap.L().Info(fmt.Sprintf("Create %s plugin is successful", c.name))
			}
		}
		time.Sleep(120 * time.Second)
	}
}

func ClosePlugins() {
	for _, plugin := range _plugins {
		plugin.Wait()
	}
}
