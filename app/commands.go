package main

import (
	"fmt"
	"net"
)

func HandleCommand(conn net.Conn, array []any) error {
	command, ok := array[0].(string)
	if !ok {
		return fmt.Errorf("First argument must be a string")
	}

	var err error
	switch command {
	case "PING":
		err = ping(conn, array)
		if err != nil {
			return err
		}
		break

	case "ECHO":
		err = echo(conn, array)
		if err != nil {
			return err
		}
		break

	case "SET":
		err = set(conn, array)
		if err != nil {
			return err
		}
		break

	case "GET":
		err = get(conn, array)
		if err != nil {
			return err
		}
		break

	case "RPUSH":
		err = rpush(conn, array)
		if err != nil {
			return err
		}
		break

	case "LPUSH":
		err = lpush(conn, array)
		if err != nil {
			return err
		}
		break

	case "LRANGE":
		err = lrange(conn, array)
		if err != nil {
			return err
		}
		break

	case "LLEN":
		err = llen(conn, array)
		if err != nil {
			return err
		}
		break

	case "LPOP":
		err = lpop(conn, array)
		if err != nil {
			return err
		}
		break

	case "BLPOP":
		err = blpop(conn, array)
		if err != nil {
			return err
		}
		break

	case "TYPE":
		err = typeCommand(conn, array)
		if err != nil {
			return err
		}
		break

	case "XADD":
		err = xadd(conn, array)
		if err != nil {
			return err
		}
		break

	default:
		return fmt.Errorf("Unknown command")
	}

	return nil
}

func ping(conn net.Conn, array []any) error {
	_, err := conn.Write(EncodeSimpleString("PONG"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func echo(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	word, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	_, err := conn.Write(EncodeBulkString(word))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
