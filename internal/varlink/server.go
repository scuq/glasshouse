package varlink

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// writeTimeout limits the write of one reply. A client that does not read
// for this time loses its connection.
const writeTimeout = 10 * time.Second

// Peer is the process at the other end of a connection, from the kernel at
// connect time. A caller cannot change these values.
type Peer struct {
	PID    int32
	UID    uint32
	GID    uint32
	Groups []uint32
}

// InGroup reports whether the peer has gid as its group or as one of its
// supplementary groups.
func (p Peer) InGroup(gid uint32) bool {
	return p.GID == gid || slices.Contains(p.Groups, gid)
}

// Call is one method call.
type Call struct {
	// Method is the name without the interface, for example "Subjects".
	Method string
	Peer   Peer
	More   bool

	params json.RawMessage
	oneway bool
	conn   *conn
	ended  bool
}

// Decode reads the parameters of the call into v. A call without
// parameters leaves v unchanged.
func (c *Call) Decode(v any) error {
	if len(c.params) == 0 || string(c.params) == "null" {
		return nil
	}
	return json.Unmarshal(c.params, v)
}

// Reply sends a reply. If continues is true, more replies follow, which is
// permitted only for a call with More.
func (c *Call) Reply(params any, continues bool) error {
	if c.ended {
		return errors.New("varlink: reply after the last reply")
	}
	if continues && !c.More {
		return errors.New("varlink: continues on a call without more")
	}
	c.ended = !continues
	if c.oneway {
		return nil
	}
	if params == nil {
		params = struct{}{}
	}
	return c.conn.send(reply{Parameters: params, Continues: continues})
}

// Fail sends an error reply with the qualified name of the error.
func (c *Call) Fail(name string, params any) error {
	if c.ended {
		return errors.New("varlink: reply after the last reply")
	}
	c.ended = true
	if c.oneway {
		return nil
	}
	if params == nil {
		params = struct{}{}
	}
	return c.conn.send(reply{Parameters: params, Error: name})
}

// Handler does one method. ctx ends when the connection closes or the
// server stops. A handler that returns without a reply gets an error reply
// of the type MethodNotImplemented.
type Handler func(ctx context.Context, c *Call) error

// Interface is one interface of a service.
type Interface struct {
	// Name is the qualified name, for example "io.glasshouse.Hub".
	Name string
	// Description is the interface description in the Varlink IDL.
	Description string
	Methods     map[string]Handler
}

// Service is a Varlink server with the interface org.varlink.service.
type Service struct {
	Vendor, Product, Version, URL string

	// MaxConns limits the open connections, and MaxConnsPerUID the open
	// connections of one user. Zero means 256 and 16.
	MaxConns, MaxConnsPerUID int

	ifaces map[string]Interface

	mu    sync.Mutex
	open  int
	byUID map[uint32]int
}

// Add adds an interface. It panics if the name is in use.
func (s *Service) Add(i Interface) {
	if s.ifaces == nil {
		s.ifaces = map[string]Interface{}
	}
	if _, ok := s.ifaces[i.Name]; ok {
		panic("varlink: interface " + i.Name + " added twice")
	}
	s.ifaces[i.Name] = i
}

// Listen makes the socket at path, with the permission bits mode. It
// removes a socket that is left from an earlier run.
func Listen(path string, mode os.FileMode) (*net.UnixListener, error) {
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSocket != 0 {
		_ = os.Remove(path)
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	l.SetUnlinkOnClose(true)
	if err := os.Chmod(path, mode); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// Serve accepts connections on l until ctx ends. It closes l.
func (s *Service) Serve(ctx context.Context, l *net.UnixListener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		<-ctx.Done()
		l.Close()
	}()
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		uc, err := l.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		peer, err := peerOf(uc)
		if err != nil {
			uc.Close()
			continue
		}
		if !s.admit(peer.UID) {
			uc.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer s.release(peer.UID)
			s.serveConn(ctx, uc, peer)
		}()
	}
}

func (s *Service) admit(uid uint32) bool {
	maxAll, maxUID := s.MaxConns, s.MaxConnsPerUID
	if maxAll == 0 {
		maxAll = 256
	}
	if maxUID == 0 {
		maxUID = 16
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byUID == nil {
		s.byUID = map[uint32]int{}
	}
	if s.open >= maxAll || s.byUID[uid] >= maxUID {
		return false
	}
	s.open++
	s.byUID[uid]++
	return true
}

func (s *Service) release(uid uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open--
	if s.byUID[uid]--; s.byUID[uid] == 0 {
		delete(s.byUID, uid)
	}
}

type conn struct {
	c  *net.UnixConn
	mu sync.Mutex
}

func (c *conn) send(r reply) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.c.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err = c.c.Write(append(b, 0))
	return err
}

func (s *Service) serveConn(ctx context.Context, uc *net.UnixConn, peer Peer) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer uc.Close()
	cn := &conn{c: uc}

	// The reader ends ctx when the peer closes, thus a stream of replies
	// stops when its client goes.
	calls := make(chan call)
	go func() {
		defer cancel()
		defer close(calls)
		r := bufio.NewReaderSize(uc, 64<<10)
		for {
			msg, err := readMessage(r)
			if err != nil {
				return
			}
			var m call
			if err := json.Unmarshal(msg, &m); err != nil {
				return
			}
			select {
			case calls <- m:
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-calls:
			if !ok {
				return
			}
			if err := s.dispatch(ctx, cn, peer, m); err != nil {
				return
			}
		}
	}
}

// readMessage reads one message up to the NUL byte, at most maxMessage bytes.
func readMessage(r *bufio.Reader) ([]byte, error) {
	var buf []byte
	for {
		part, err := r.ReadSlice(0)
		buf = append(buf, part...)
		if len(buf) > maxMessage {
			return nil, errors.New("varlink: message too large")
		}
		if err == nil {
			return buf[:len(buf)-1], nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return nil, err
		}
	}
}

func (s *Service) dispatch(ctx context.Context, cn *conn, peer Peer, m call) error {
	c := &Call{Peer: peer, More: m.More, params: m.Parameters, oneway: m.Oneway, conn: cn}
	dot := strings.LastIndexByte(m.Method, '.')
	if dot <= 0 {
		return c.Fail(ErrInterfaceNotFound, map[string]string{"interface": m.Method})
	}
	iname, method := m.Method[:dot], m.Method[dot+1:]
	c.Method = method
	if iname == "org.varlink.service" {
		return s.builtin(c)
	}
	iface, ok := s.ifaces[iname]
	if !ok {
		return c.Fail(ErrInterfaceNotFound, map[string]string{"interface": iname})
	}
	h, ok := iface.Methods[method]
	if !ok {
		return c.Fail(ErrMethodNotFound, map[string]string{"method": m.Method})
	}
	err := h(ctx, c)
	if err == nil && !c.ended {
		err = c.Fail(ErrMethodNotImplemented, map[string]string{"method": m.Method})
	}
	return err
}

func (s *Service) builtin(c *Call) error {
	switch c.Method {
	case "GetInfo":
		names := make([]string, 0, len(s.ifaces)+1)
		names = append(names, "org.varlink.service")
		for n := range s.ifaces {
			names = append(names, n)
		}
		slices.Sort(names[1:])
		return c.Reply(map[string]any{
			"vendor": s.Vendor, "product": s.Product, "version": s.Version,
			"url": s.URL, "interfaces": names,
		}, false)
	case "GetInterfaceDescription":
		var in struct {
			Interface string `json:"interface"`
		}
		if err := c.Decode(&in); err != nil {
			return c.Fail(ErrInvalidParameter, map[string]string{"parameter": "interface"})
		}
		if in.Interface == "org.varlink.service" {
			return c.Reply(map[string]string{"description": serviceDescription}, false)
		}
		i, ok := s.ifaces[in.Interface]
		if !ok {
			return c.Fail(ErrInterfaceNotFound, map[string]string{"interface": in.Interface})
		}
		return c.Reply(map[string]string{"description": i.Description}, false)
	}
	return c.Fail(ErrMethodNotFound, map[string]string{"method": "org.varlink.service." + c.Method})
}

// peerOf reads the credentials of the process that connected uc.
func peerOf(uc *net.UnixConn) (Peer, error) {
	raw, err := uc.SyscallConn()
	if err != nil {
		return Peer{}, err
	}
	var p Peer
	var serr error
	err = raw.Control(func(fd uintptr) {
		var cred *unix.Ucred
		cred, serr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		if serr != nil {
			return
		}
		p.PID, p.UID, p.GID = cred.Pid, cred.Uid, cred.Gid
		p.Groups, serr = peerGroups(int(fd))
	})
	if err != nil {
		return Peer{}, err
	}
	if serr != nil {
		return Peer{}, fmt.Errorf("varlink: peer credentials: %w", serr)
	}
	return p, nil
}

// peerGroups reads SO_PEERGROUPS (Linux 4.13), the supplementary groups of
// the peer at connect time. unix.GetsockoptString cannot read it, because a
// group ID can contain a zero byte.
func peerGroups(fd int) ([]uint32, error) {
	size := 64 * 4
	for range 3 {
		buf := make([]byte, size)
		n := uint32(size)
		_, _, e := unix.Syscall6(unix.SYS_GETSOCKOPT, uintptr(fd), unix.SOL_SOCKET, unix.SO_PEERGROUPS,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0)
		if e == unix.ERANGE {
			size = int(n)
			continue
		}
		if e != 0 {
			return nil, e
		}
		groups := make([]uint32, n/4)
		_ = binary.Read(bytes.NewReader(buf[:n]), binary.NativeEndian, groups)
		return groups, nil
	}
	return nil, unix.ERANGE
}

// serviceDescription is the interface org.varlink.service from varlink.org.
const serviceDescription = `# The Varlink Service Interface is provided by every varlink service. It
# describes the service and the interfaces it implements.
interface org.varlink.service

# Get a list of all the interfaces a service provides and information
# about the implementation.
method GetInfo() -> (
  vendor: string,
  product: string,
  version: string,
  url: string,
  interfaces: []string
)

# Get the description of an interface that is implemented by this service.
method GetInterfaceDescription(interface: string) -> (description: string)

# The requested interface was not found.
error InterfaceNotFound (interface: string)

# The requested method was not found
error MethodNotFound (method: string)

# The interface defines the requested method, but the service does not
# implement it.
error MethodNotImplemented (method: string)

# One of the passed parameters is invalid.
error InvalidParameter (parameter: string)

# Client is denied access
error PermissionDenied ()

# Method is expected to be called with 'more' set to true, but wasn't
error ExpectedMore ()
`
