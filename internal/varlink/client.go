package varlink

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
)

// Client is a connection to a Varlink service. It does one call at a time.
type Client struct {
	c net.Conn
	r *bufio.Reader
}

// Dial connects to the socket at path.
func Dial(path string) (*Client, error) {
	c, err := net.Dial("unix", path)
	if err != nil {
		return nil, err
	}
	return &Client{c: c, r: bufio.NewReaderSize(c, 64<<10)}, nil
}

// Close closes the connection.
func (c *Client) Close() error { return c.c.Close() }

// Call calls method, the qualified name, with params and reads the one reply
// into out. An error reply returns an *Error.
func (c *Client) Call(method string, params, out any) error {
	if err := c.send(method, params, false); err != nil {
		return err
	}
	_, err := c.read(out)
	return err
}

// Stream calls method with "more" and gives each reply to fn until the
// service sends the last reply, fn returns an error, or the connection ends.
func (c *Client) Stream(method string, params any, fn func(json.RawMessage) error) error {
	if err := c.send(method, params, true); err != nil {
		return err
	}
	for {
		var raw json.RawMessage
		continues, err := c.read(&raw)
		if err != nil {
			return err
		}
		if err := fn(raw); err != nil {
			return err
		}
		if !continues {
			return nil
		}
	}
}

func (c *Client) send(method string, params any, more bool) error {
	var p json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return err
		}
		p = b
	}
	b, err := json.Marshal(call{Method: method, Parameters: p, More: more})
	if err != nil {
		return err
	}
	_, err = c.c.Write(append(b, 0))
	return err
}

func (c *Client) read(out any) (bool, error) {
	msg, err := readMessage(c.r)
	if err != nil {
		return false, err
	}
	var r struct {
		Parameters json.RawMessage `json:"parameters"`
		Continues  bool            `json:"continues"`
		Error      string          `json:"error"`
	}
	if err := json.Unmarshal(msg, &r); err != nil {
		return false, err
	}
	if r.Error != "" {
		return false, &Error{Name: r.Error, Parameters: r.Parameters}
	}
	if out != nil && len(r.Parameters) > 0 {
		if err := json.Unmarshal(r.Parameters, out); err != nil {
			return false, err
		}
	}
	return r.Continues, nil
}

// IsError reports whether err is an error reply with the qualified name.
func IsError(err error, name string) bool {
	var e *Error
	return errors.As(err, &e) && e.Name == name
}
