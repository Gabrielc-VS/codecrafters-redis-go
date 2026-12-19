package main

import "net"

func watch(conn net.Conn, args []string) string {
	return EncodeSimpleString("OK")
}
