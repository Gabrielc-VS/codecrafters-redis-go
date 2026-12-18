package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
)

var queueCommands bool = false

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConnection(conn net.Conn) {
	commandStack := CommandStack{make([][]string, 0)}
	for {
		buffer := make([]byte, 1024)
		_, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error reading from client: ", err.Error())
			continue
		}

		array, err := RESP_Parser(string(bytes.ReplaceAll(buffer, []byte{0}, []byte{})))
		if err != nil {
			fmt.Println("Parser error: ", err.Error())
			continue
		}

		if len(array) < 1 {
			continue
		}

		if array[0] == "EXEC" {
			fmt.Println("EXEC")
			if queueCommands == true {
				fmt.Println("GOOD EXEC")
				queueCommands = false
			} else {
				fmt.Println("BAD EXEC")
				_, err = conn.Write([]byte(EncodeSimpleError("ERR EXEC without MULTI")))
				if err != nil {
					fmt.Println("Error Writing to client: ", err.Error())
				}
				continue
			}
		} else {
			commandStack.Push(array)
		}

		if !queueCommands { //execute immediately
			if commandStack.isEmpty() {
				_, err := conn.Write([]byte(EncodeRESParray([]any{})))
				if err != nil {
					fmt.Println("Error Writing to client: ", err.Error())
				}
				continue
			}

			for !commandStack.isEmpty() {
				args, ok := commandStack.Pop()
				if !ok {
					break
				}

				output := HandleCommand(conn, args)
				_, err := conn.Write([]byte(output))
				if err != nil {
					fmt.Println("Error Writing to client: ", err.Error())
				}
			}
		} else { //don't execute
			_, err := conn.Write([]byte(EncodeSimpleString("Queued")))
			if err != nil {
				fmt.Println("Error Writing to client: ", err.Error())
			}
		}
	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	// fmt.Println("Logs from your program will appear here!")
	// array, err := RESP_Parser("*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n")
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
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
