package xrayclient

import "github.com/xtls/xray-core/common/protocol"

type SecurityType = protocol.SecurityType

const (
	SecurityAuto   = protocol.SecurityType_AUTO
	SecurityAES128 = protocol.SecurityType_AES128_GCM
	SecurityChaCha = protocol.SecurityType_CHACHA20_POLY1305
	SecurityNone   = protocol.SecurityType_NONE
	SecurityZero   = protocol.SecurityType_ZERO
)

const (
	VLESSFlowNone            = ""
	VLESSFlowXtlsRprxVision  = "xtls-rprx-vision"
	VLESSEncryptionNone      = "none"
)

type VMESSConfig struct {
	UserID   string
	Security SecurityType
}

type VLESSConfig struct {
	UserID     string
	Flow       string
	Encryption string
}

type TrojanConfig struct {
	Password string
}
