package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConnection(conn net.Conn) {
	var commandQueue Queue[[]string]
	queueCommands := false //per connection

	for {
		buffer := make([]byte, 1024)
		_, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error reading from client: ", err.Error())
			continue
		}

		args, err := RESP_Parser(string(bytes.ReplaceAll(buffer, []byte{0}, []byte{})))
		if err != nil {
			fmt.Println("Parser error: ", err.Error())
			continue
		}

		if len(args) < 1 {
			continue
		}

		output := HandleCommand(args, &queueCommands, &commandQueue)
		fmt.Println("output:", output)

		_, err = conn.Write([]byte(output))
		if err != nil {
			fmt.Println("Error Writing to client: ", err.Error())
		}

	}
}

type ServerConfig struct {
	port    string
	master  *MasterConfig
	replica *ReplicaConfig
}

type MasterConfig struct {
	MasterReplID     string
	MasterReplOffset int
}

type ReplicaConfig struct {
	masterHost string
	masterPort string
}

var config ServerConfig

func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes) //can return error but never does
	return hex.EncodeToString(bytes)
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

	err := createConfig()
	if err != nil {
		fmt.Println("Config error: ", err.Error())
		os.Exit(1)
	}

	l, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", config.port))
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	if config.replica != nil {
		err := handleReplica()
		if err != nil {
			fmt.Println("Replica error:", err.Error())
			os.Exit(1)
		}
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
