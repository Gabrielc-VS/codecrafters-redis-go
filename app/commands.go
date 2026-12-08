package main

import (
	"fmt"
	"net"
)

// might have to make byte
var globalMap = make(map[string]string)

func ping(conn net.Conn, array []any) error {
	_, err := conn.Write([]byte("+PONG\r\n"))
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

	fmt.Printf("Word: %s\n", word)

	_, err := conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(word), word)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func set(conn net.Conn, array []any) error {
	if len(array) != 3 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}
	value, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	globalMap[key] = value

	_, err := conn.Write([]byte("+OK\r\n"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func get(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	value := globalMap[key]

	_, err := conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value), value)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}
