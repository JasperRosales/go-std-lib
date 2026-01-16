package listener

import (
	"errors"
	"net"
)

func LimitedListener(ln net.Listener, maxConns int) net.Listener {
	connLimit := make(chan struct{}, maxConns)

	return &limitedListener{Listener: ln, connLimit: connLimit}
}

type limitedListener struct {
	net.Listener
	connLimit chan struct{}
}

func (l *limitedListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	select {
	case l.connLimit <- struct{}{}:
		return &limitedConn{Conn: conn, release: l.connLimit}, nil
	default:
		conn.Close()
		return nil, errors.New("too many connections")
	}
}

type limitedConn struct {
	net.Conn
	release chan struct{}
}

func (c *limitedConn) Close() error {
	<-c.release
	return c.Conn.Close()
}
