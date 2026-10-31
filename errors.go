package xrayclient

import (
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type XrayError struct {
	Code    codes.Code
	Message string
}

func (e *XrayError) Error() string {
	return fmt.Sprintf("xray [%s]: %s", e.Code, e.Message)
}

func wrapGRPCError(err error) error {
	if s, ok := status.FromError(err); ok {
		return &XrayError{Code: s.Code(), Message: s.Message()}
	}
	return err
}

// xray-core returns domain errors (user not found / already exists) as plain
// errors, which arrive over gRPC with code Unknown. Match on the message too.
func IsNotFound(err error) bool {
	e, ok := err.(*XrayError)
	if !ok {
		return false
	}
	return e.Code == codes.NotFound || strings.Contains(e.Message, "not found")
}

func IsAlreadyExists(err error) bool {
	e, ok := err.(*XrayError)
	if !ok {
		return false
	}
	return e.Code == codes.AlreadyExists || strings.Contains(e.Message, "already exists")
}
