package main

import (
	"fmt"
	"net"
	"strconv"
)

func incr(conn net.Conn, args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	key := args[1]

	mapValue, ok := ReadFromMap(key)
	if !ok {
		WriteToMap(key, String{"1", nil, nil})
		return EncodeRESPint(1)
	}

	value, ok := mapValue.(String)
	if !ok {
		return ErrMapType
	}

	intValue, err := strconv.ParseInt(value.value, 10, 64)
	if err != nil {
		return EncodeSimpleError("ERR value is not an integer or out of range")
	}

	WriteToMap(key, String{fmt.Sprintf("%d", intValue+1), nil, nil})
	return EncodeRESPint(int64(intValue + 1))
}

func multi(conn net.Conn, args []string) string {
	queueCommands = true

	return EncodeSimpleString("OK")
}
