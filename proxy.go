package xrayclient

import (
	"context"

	handlerCommand "github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"
	trojanAccount "github.com/xtls/xray-core/proxy/trojan"
	vlessAccount "github.com/xtls/xray-core/proxy/vless"
	vmessAccount "github.com/xtls/xray-core/proxy/vmess"
	"google.golang.org/protobuf/proto"
)

func (c *XrayClient) addUser(inboundTag, email string, level uint32, account proto.Message) error {
	stub := handlerCommand.NewHandlerServiceClient(c.conn)
	_, err := stub.AlterInbound(context.Background(), &handlerCommand.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(&handlerCommand.AddUserOperation{
			User: &protocol.User{
				Email:   email,
				Level:   level,
				Account: serial.ToTypedMessage(account),
			},
		}),
	})
	if err != nil {
		return wrapGRPCError(err)
	}
	return nil
}

func (c *XrayClient) AddVMessUser(inboundTag, email string, level uint32, cfg VMESSConfig) error {
	return c.addUser(inboundTag, email, level, &vmessAccount.Account{
		Id: cfg.UserID,
		SecuritySettings: &protocol.SecurityConfig{
			Type: cfg.Security,
		},
	})
}

func (c *XrayClient) AddVLESSUser(inboundTag, email string, level uint32, cfg VLESSConfig) error {
	return c.addUser(inboundTag, email, level, &vlessAccount.Account{
		Id:         cfg.UserID,
		Flow:       cfg.Flow,
		Encryption: cfg.Encryption,
	})
}

func (c *XrayClient) AddTrojanUser(inboundTag, email string, level uint32, cfg TrojanConfig) error {
	return c.addUser(inboundTag, email, level, &trojanAccount.Account{
		Password: cfg.Password,
	})
}

func (c *XrayClient) RemoveUser(inboundTag, email string) error {
	stub := handlerCommand.NewHandlerServiceClient(c.conn)
	_, err := stub.AlterInbound(context.Background(), &handlerCommand.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(&handlerCommand.RemoveUserOperation{
			Email: email,
		}),
	})
	if err != nil {
		return wrapGRPCError(err)
	}
	return nil
}
