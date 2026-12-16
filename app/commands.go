package main

import (
	"fmt"
	"net"
)

func HandleCommand(conn net.Conn, array []string) error {
	command := array[0]

	var err error = nil
	switch command {
	case "PING":
		err = ping(conn, array)
		break

	case "ECHO":
		err = echo(conn, array)
		break

	case "SET":
		err = set(conn, array)
		break

	case "GET":
		err = get(conn, array)
		break

	case "RPUSH":
		err = rpush(conn, array)
		break

	case "LPUSH":
		err = lpush(conn, array)
		break

	case "LRANGE":
		err = lrange(conn, array)
		break

	case "LLEN":
		err = llen(conn, array)
		break

	case "LPOP":
		err = lpop(conn, array)
		break

	case "BLPOP":
		err = blpop(conn, array)
		break

	case "TYPE":
		err = typeCommand(conn, array)
		break

	case "XADD":
		err = xadd(conn, array)
		break

	case "XRANGE":
		err = xrange(conn, array)
		break

	case "XREAD":
		err = xread(conn, array)
		break

	default:
		return fmt.Errorf("Unknown command")
	}

	return err
}

func ping(conn net.Conn, array []string) error {
	_, err := conn.Write(EncodeSimpleString("PONG"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func echo(conn net.Conn, array []string) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	word := array[1]
	_, err := conn.Write(EncodeBulkString(word))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
