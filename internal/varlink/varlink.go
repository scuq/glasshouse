// Package varlink implements the Varlink protocol on a Unix socket: a server
// that knows the credentials of each caller, and a client.
//
// A message is one JSON object, followed by a NUL byte. A connection carries
// one call at a time. A call with "more" can get many replies, and each reply
// but the last has "continues". See https://varlink.org.
package varlink

import (
	"encoding/json"
	"fmt"
)

// The errors of the interface org.varlink.service.
const (
	ErrInterfaceNotFound    = "org.varlink.service.InterfaceNotFound"
	ErrMethodNotFound       = "org.varlink.service.MethodNotFound"
	ErrMethodNotImplemented = "org.varlink.service.MethodNotImplemented"
	ErrInvalidParameter     = "org.varlink.service.InvalidParameter"
	ErrExpectedMore         = "org.varlink.service.ExpectedMore"
)

// maxMessage is the largest message that a peer can send. A call of the hub
// has few parameters, and the largest reply, the subjects of a machine with
// some thousand cgroups, has less than 1 MiB.
const maxMessage = 4 << 20

// call is a message from the client.
type call struct {
	Method     string          `json:"method"`
	Parameters json.RawMessage `json:"parameters,omitempty"`
	More       bool            `json:"more,omitempty"`
	Oneway     bool            `json:"oneway,omitempty"`
}

// reply is a message from the server.
type reply struct {
	Parameters any    `json:"parameters"`
	Continues  bool   `json:"continues,omitempty"`
	Error      string `json:"error,omitempty"`
}

// Error is an error reply of a method. Name is the qualified name of the
// error, for example "io.glasshouse.Hub.PermissionDenied".
type Error struct {
	Name       string
	Parameters json.RawMessage
}

func (e *Error) Error() string {
	if len(e.Parameters) == 0 || string(e.Parameters) == "{}" || string(e.Parameters) == "null" {
		return e.Name
	}
	return fmt.Sprintf("%s %s", e.Name, e.Parameters)
}
