package websocket

import (
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

var _ net.Conn = (*WebsocketConn)(nil)

// controlTimeout is the timeout for writing a control message.
const controlTimeout = 5 * time.Second

type WebsocketConn struct {
	conn *websocket.Conn

	r        io.Reader
	in, out  sync.Mutex
	isClosed atomic.Bool
}

func New(c *websocket.Conn) *WebsocketConn {
	return &WebsocketConn{conn: c}
}

func (c *WebsocketConn) next() error {
	_, r, err := c.conn.NextReader()
	switch err {
	case nil:
		c.r = r
		return nil
	default:
		c.r = nil
		return err
	}
}

func (c *WebsocketConn) Read(b []byte) (n int, err error) {
	if c.isClosed.Load() {
		return 0, net.ErrClosed
	}

	c.in.Lock()
	defer c.in.Unlock()

	if c.r == nil {
		goto next
	}

read:
	n, err = c.r.Read(b)
	if err != io.EOF {
		return n, err
	}
	if n != 0 {
		return n, nil
	}

next:
	if c.isClosed.Load() {
		return 0, net.ErrClosed
	}

	err = c.next()
	if err != nil {
		return 0, err
	}
	goto read
}

func (c *WebsocketConn) Write(b []byte) (int, error) {
	if c.isClosed.Load() {
		return 0, net.ErrClosed
	}

	c.out.Lock()
	defer c.out.Unlock()

	if c.isClosed.Load() {
		return 0, net.ErrClosed
	}

	err := c.conn.WriteMessage(websocket.BinaryMessage, b)
	if err != nil {
		return 0, err
	}

	return len(b), nil
}

func (c *WebsocketConn) Ping() error {
	if c.isClosed.Load() {
		return net.ErrClosed
	}

	return c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(controlTimeout))
}

func (c *WebsocketConn) Close() error {
	if c.isClosed.Swap(true) {
		return net.ErrClosed
	}

	if !c.out.TryLock() {
		return c.conn.Close()
	}
	defer c.out.Unlock()

	c.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(controlTimeout))
	return c.conn.Close()
}

func (c *WebsocketConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *WebsocketConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *WebsocketConn) SetDeadline(t time.Time) error {
	if err := c.SetReadDeadline(t); err != nil {
		return err
	}

	return c.SetWriteDeadline(t)
}

func (c *WebsocketConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *WebsocketConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}
