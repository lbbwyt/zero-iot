package gateway

import (
	"bytes"
	log "github.com/sirupsen/logrus"
	"net"
	"zeroiot/internal/registry"
)

type TcpTransport struct {
	fd         *FrameDecoder
	addr       string
	protocolId string
}

func NewTcpTransport(addr string, protocolId string) *TcpTransport {
	return &TcpTransport{
		fd: &FrameDecoder{
			buf: bytes.Buffer{},
		},
		addr:       addr,
		protocolId: protocolId,
	}
}

func (m *TcpTransport) Listen() error {
	ln, err := net.Listen("tcp", m.addr)
	if err != nil {
		return err
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Errorf("Tcp gateway Accept conn error, err : %s", err.Error())
			continue
		}

		var c = &TcpClient{session: &registry.Session{
			Meta: registry.SessionMeta{
				Network: registry.NetWorkTcp,
				Remote:  conn.RemoteAddr().String(),
			},
			Client: conn,
		}}
		go c.HandlerConn(m)
	}

}

func (m *TcpTransport) Close() error {
	return nil
}
