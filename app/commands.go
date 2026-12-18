package main

import (
	"net"
)

func HandleCommand(conn net.Conn, array []string) string {
	command := array[0]

	switch command {
	case "PING":
		return ping(conn, array)

	case "ECHO":
		return echo(conn, array)

	case "SET":
		return set(conn, array)

	case "GET":
		return get(conn, array)

	case "RPUSH":
		return rpush(conn, array)

	case "LPUSH":
		return lpush(conn, array)

	case "LRANGE":
		return lrange(conn, array)

	case "LLEN":
		return llen(conn, array)

	case "LPOP":
		return lpop(conn, array)

	case "BLPOP":
		return blpop(conn, array)

	case "TYPE":
		return typeCommand(conn, array)

	case "XADD":
		return xadd(conn, array)

	case "XRANGE":
		return xrange(conn, array)

	case "XREAD":
		return xread(conn, array)

	case "INCR":
		return incr(conn, array)

	case "MULTI":
		return multi(conn, array)

	default:
		return EncodeSimpleError("ERR unknown Command")
	}

}

func ping(conn net.Conn, array []string) string {
	return EncodeSimpleString("PONG")
}

func echo(conn net.Conn, array []string) string {
	if len(array) != 2 {
		return ErrNumArgs
	}

	return EncodeBulkString(array[1])
}
