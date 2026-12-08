package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConnection(conn net.Conn) {
	for {
		buffer := make([]byte, 1024)
		_, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error reading from client: ", err.Error())
			continue
		}

		fmt.Printf("buffer: %s\n", string(buffer))

		pos := 0
		array, ok := RESP_Parser(string(bytes.ReplaceAll(buffer, []byte{0}, []byte{})), &pos)
		if !ok {
			fmt.Println("Parser Error")
			continue
		}

		if len(array) < 1 {
			continue
		}

		for i := 0; i < len(array); i++ {
			fmt.Printf("array item %d: %v\n", i, array[i])
		}

		command, ok := array[0].(string)
		if !ok {
			fmt.Println("First argument must be a string")
			continue
		}
		if command == "PING" {
			err = ping(conn, array)
			if err != nil {
				fmt.Println("Error Pinging client: ", err.Error())
				continue
			}
		} else if command == "ECHO" {
			err = echo(conn, array)
			if err != nil {
				fmt.Println("Error ECHO-ing: ", err.Error())
				continue
			}
		} else if command == "SET" {
			err = set(conn, array)
			if err != nil {
				fmt.Println("Error Set-ing: ", err.Error())
				continue
			}
		} else if command == "GET" {
			err = get(conn, array)
			if err != nil {
				fmt.Println("Error GET-ing: ", err.Error())
				continue
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	// fmt.Println("Logs from your program will appear here!")
	// pos := 0
	// array, ok := RESP_Parser("*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n", &pos)
	// if !ok {
	// 	fmt.Println("Test parser error")
	// }

	// for i := 0; i < len(array); i++ {
	// 	fmt.Printf("array value %d: %v\n", i, array[i])
	// }

	// echo(nil, array)
	// return

	// Uncomment the code below to pass the first stage

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}

}
