package main

import "net"

func incr(conn net.Conn, args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	key := args[2]

	mapValue, ok := ReadFromMap(key)
	if !ok {
		WriteToMap(key, Int(1))
		return EncodeRESPint(1)
	}

	value, ok := mapValue.(Int)
	if !ok {
		return ErrMapType
	}

	return EncodeRESPint(int64(value))
}
