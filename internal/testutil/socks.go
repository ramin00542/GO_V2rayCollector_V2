// Package testutil holds helpers shared by tests; production code never
// imports it.
package testutil

import (
	"encoding/binary"
	"io"
	"net"
	"strconv"
)

// ServeSOCKS5 answers one minimal, unauthenticated SOCKS5 CONNECT on conn
// and relays it. Tests use it to stand in for a proxy client process.
func ServeSOCKS5(conn net.Conn) {
	defer conn.Close()
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return
	}
	methods := make([]byte, header[1])
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}
	conn.Write([]byte{5, 0})
	request := make([]byte, 4)
	if _, err := io.ReadFull(conn, request); err != nil {
		return
	}
	host := ""
	switch request[3] {
	case 1:
		ip := make([]byte, 4)
		io.ReadFull(conn, ip)
		host = net.IP(ip).String()
	case 3:
		size := make([]byte, 1)
		io.ReadFull(conn, size)
		name := make([]byte, size[0])
		io.ReadFull(conn, name)
		host = string(name)
	default:
		return
	}
	portBytes := make([]byte, 2)
	io.ReadFull(conn, portBytes)
	target, err := net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(portBytes)))))
	if err != nil {
		conn.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer target.Close()
	conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	go io.Copy(target, conn)
	io.Copy(conn, target)
}
