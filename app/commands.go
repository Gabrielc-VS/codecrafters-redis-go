package main

import (
	"fmt"
	"net"
)

func ping(conn net.Conn, array []any) error {
	_, err := conn.Write([]byte("+PONG\r\n"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func echo(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments: ")
	}

	word, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd arugment type, must be string")
	}

	fmt.Printf("Word: %s\n", word)

	_, err := conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(word), word)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
