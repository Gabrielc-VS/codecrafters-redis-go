package main

import (
	"fmt"
	"net"
)

func typeCommand(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	value, ok := ReadFromMap(key)
	if !ok {
		_, err := conn.Write(EncodeSimpleString("none"))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	_, err := conn.Write(EncodeSimpleString(value.Type().String()))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
