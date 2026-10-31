package xrayclient

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type XrayClient struct {
	conn *grpc.ClientConn
}

func NewClient(address string, port int) (*XrayClient, error) {
	conn, err := grpc.NewClient(
		fmt.Sprintf("%s:%d", address, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return &XrayClient{conn: conn}, nil
}

func (c *XrayClient) Close() error {
	return c.conn.Close()
}
