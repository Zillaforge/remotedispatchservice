package slurm_restful

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"go.uber.org/zap"
	"golang.org/x/crypto/ssh"
	"pegasus-cloud.com/aes/toolkits/memkvdb"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

const (
	slurmTokenCacheKeyFormat = "%s_%s_slurm_token"
	SlurmTokenCmd            = "%s scontrol token username=%s lifespan=%d"
)

var (
	handler *Handler
)

func New(config *Handler) *Handler {
	handler = config
	return handler
}

func (h *Handler) getSlurmTokenFromCache(ctx context.Context, input *getSlurmTokenInput) (output *getSlurmTokenOutput, err error) {
	/*
	 *  Token Key Format: providerName_userName_slurm_token
	 *
	 *  Description:
	 *  This format is used to generate the key for storing and retrieving Slurm tokens.
	 *  The key is composed of three parts, separated by underscores:
	 *    - providerName: The name of the service or entity providing the token.
	 *                   (e.g., "TrustAgent1")
	 *    - userName: The name of the user associated with the token.
	 *                   (e.g., "trustagent1")
	 *    - slurm_token: A fixed string literal indicating this is a Slurm token.
	 *                   (e.g., "slurm_token")
	 *
	 *  Example:
	 *    "TrustAgent1_trustagent1_slurm_token"
	 */
	slurmTokenCacheKey := fmt.Sprintf(slurmTokenCacheKeyFormat, h.ProviderName, h.Username)
	if !memkvdb.IsEnableCache() || !memkvdb.Exist(slurmTokenCacheKey) {
		output, err = h.getSlurmToken(ctx, input)
		if err != nil {
			return
		}
		memkvdb.SetTTLString(slurmTokenCacheKey, output.Token, time.Duration(handler.TokenTTL))
	} else {
		output = &getSlurmTokenOutput{
			Token: memkvdb.GetString(slurmTokenCacheKey),
		}
	}
	return
}

func (h *Handler) getSlurmToken(ctx context.Context, input *getSlurmTokenInput) (output *getSlurmTokenOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
		stdout    bytes.Buffer
		stderr    bytes.Buffer
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})
	output = &getSlurmTokenOutput{}

	auth := []ssh.AuthMethod{}
	if h.SSHInfo.CertificatePath != "" {
		privateKey, err := os.ReadFile(h.SSHInfo.CertificatePath)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "os.ReadFile(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("h.SSHInfo.CertificatePath", h.SSHInfo.CertificatePath),
			).Error(err.Error())
			return nil, err
		}
		signer, err := ssh.ParsePrivateKey(privateKey)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "ssh.ParsePrivateKey(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.ByteString("privateKey", privateKey),
			).Error(err.Error())
			return nil, err
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}

	if h.SSHInfo.Password != "" {
		auth = append(auth, ssh.Password(h.SSHInfo.Password))
	}

	config := &ssh.ClientConfig{
		User:            h.SSHInfo.Username,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Second * time.Duration(h.Timeout),
	}
	client, err := ssh.Dial("tcp", h.SSHInfo.Host, config)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "ssh.Dial(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("h.SSHInfo.Host", h.SSHInfo.Host),
			zap.Any("config", config),
		).Error(err.Error())
		return nil, err
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "client.NewSession(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("h.SSHInfo.Host", h.SSHInfo.Host),
			zap.Any("config", config),
		).Error(err.Error())
		return nil, err
	}
	session.Stdout = &stdout
	session.Stderr = &stderr

	su := ""
	if h.SSHInfo.SudoMode {
		su = "sudo"
	}
	cmd := fmt.Sprintf(SlurmTokenCmd, su, h.Username, h.TokenTTL)
	err = session.Run(cmd)
	if err != nil {
		err = fmt.Errorf("%v: %s", err, stderr.String())
		zap.L().With(
			zap.String(cnt.Executor, "session.Run(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("SlurmTokenCmd", cmd),
		).Error(err.Error())
		return nil, err
	}
	defer session.Close()

	// format ex: SLURM_JWT=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3MTk0ODM5OTMsImlhdCI6MTcxOTQ4MjE5Mywic3VuIjoicGVnYXN1cyJ9.Xp77gGZ04jUnkcIxZ9viVvzKjHMqbiCrVYMMxo_5gr
	parts := strings.Split(stdout.String(), "=")
	if len(parts) == 2 && parts[0] == "SLURM_JWT" {
		output.Token = strings.TrimSpace(parts[1])
	} else {
		err = errors.New("SLURM_JWT format invalid")
		zap.L().With(
			zap.String(cnt.Executor, "strings.Split(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("SLURM_JWT", stdout.String()),
		).Error(err.Error())
		return nil, err
	}

	return
}

func (h *Handler) scpNFScriptsToRemote(ctx context.Context, input *scpNFScriptsToRemote) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})

	auth := []ssh.AuthMethod{}
	if h.SSHInfo.CertificatePath != "" {
		privateKey, err := os.ReadFile(h.SSHInfo.CertificatePath)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "os.ReadFile(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("h.SSHInfo.CertificatePath", h.SSHInfo.CertificatePath),
			).Error(err.Error())
			return err
		}
		signer, err := ssh.ParsePrivateKey(privateKey)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "ssh.ParsePrivateKey(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.ByteString("privateKey", privateKey),
			).Error(err.Error())
			return err
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}

	if h.SSHInfo.Password != "" {
		auth = append(auth, ssh.Password(h.SSHInfo.Password))
	}

	config := &ssh.ClientConfig{
		User:            h.SSHInfo.Username,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Second * time.Duration(h.Timeout),
	}
	client, err := ssh.Dial("tcp", h.SSHInfo.Host, config)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "ssh.Dial(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("h.SSHInfo.Host", h.SSHInfo.Host),
			zap.Any("config", config),
		).Error(err.Error())
		return err
	}
	defer client.Close()

	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "sftp.NewClient(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("client", client),
		).Error(err.Error())
		return err
	}
	defer sftpClient.Close()

	if input.NFScriptsFileURI != "" {
		u, err := url.Parse(input.NFScriptsFileURI)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "url.Parse(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("NFScriptsURI", input.NFScriptsFileURI),
			).Error(err.Error())
			return err
		}
		resourceInfo, ok := h.ResourceMap[u.Scheme]
		if !ok {
			err = errors.New("can't find resource")
			zap.L().With(
				zap.String(cnt.Executor, "get ResourceMap"),
				zap.String(cnt.RequestID, requestID),
				zap.String("scheme", u.Scheme),
			).Error(err.Error())
			return err
		}
		// ex:/mnt/exchange/<project-id>/<bucket-path>
		nfScriptsLocalPath := filepath.Join(resourceInfo.Path, u.Host, u.Path)
		if err = utility.UploadFolder(sftpClient, nfScriptsLocalPath, input.RemotePath); err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "utility.UploadFolder(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("localPath", nfScriptsLocalPath),
				zap.String("remotePath", input.RemotePath),
			).Error(err.Error())
			return err
		}
	} else {
		// 創建遠端文件並寫入內容
		remoteFile, sftpCreateErr := sftpClient.Create(input.RemotePath)
		if sftpCreateErr != nil {
			zap.L().With(
				zap.String(cnt.Executor, "sftpClient.Create(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("remotePath", input.RemotePath),
			).Error(sftpCreateErr.Error())
			return sftpCreateErr
		}
		defer remoteFile.Close()

		// 寫入 CustomConfig 內容
		_, err = remoteFile.Write(input.CustomConfig)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "remoteFile.Write(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("customConfig", string(input.CustomConfig)),
			).Error(err.Error())
			return err
		}
	}
	return
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts
// ex:  /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/scripts/
func (h *Handler) formatRemoteScriptsPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(h.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts
// ex:  /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/scripts/efc2b423-39e8-11ef-8eb0-0800275aa132.conf
func (h *Handler) formatRemoteCustomConfigPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	configName := fmt.Sprintf("%s.conf", jobID)
	return filepath.Join(h.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts", configName)
}
