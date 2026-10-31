package xrayclient

import (
	"context"

	logCommand "github.com/xtls/xray-core/app/log/command"
)

func (c *XrayClient) RestartLogger() error {
	stub := logCommand.NewLoggerServiceClient(c.conn)
	_, err := stub.RestartLogger(context.Background(), &logCommand.RestartLoggerRequest{})
	if err != nil {
		return wrapGRPCError(err)
	}
	return nil
}
