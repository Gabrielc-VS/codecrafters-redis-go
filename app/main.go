package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"sync"
)

func handleConnection(conn net.Conn, reader *bufio.Reader, fromMaster bool) {
	defer conn.Close()

	var commandQueue Queue[[]string]
	queueCommands := false //per connection

	for {
		args, bytes, err := Parser(reader)
		fmt.Printf("Bytes read:%d\n", bytes)
		if err != nil {
			fmt.Println("Parser error: ", err.Error())
			return
		}

		if len(args) == 0 {
			continue
		}

		isGetAck := len(args) == 3 && args[1] == "GETACK"

		output := HandleCommand(conn, args, &queueCommands, &commandQueue)

		if !fromMaster || isGetAck {
			_, err = conn.Write([]byte(output))
			if err != nil {
				fmt.Println("Error Writing to client: ", err.Error())
			}
		}

		if config.replica != nil && !isGetAck {
			config.replica.offset += bytes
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

	replConnMutex sync.Mutex
	replConns     []net.Conn
}

type ReplicaConfig struct {
	masterHost string
	masterPort string

	offset uint64 //count of command bytes
}

var config ServerConfig

func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes) //can return error but never does
	return hex.EncodeToString(bytes)
}

func main() {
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
		conn, err := net.Dial("tcp", net.JoinHostPort(config.replica.masterHost, config.replica.masterPort))
		if err != nil {
			fmt.Println("Failed to bind to master")
			os.Exit(1)
		}

		reader, err := configureReplica(conn)
		if err != nil {
			fmt.Println("Replica error:", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn, reader, true)

	} else if config.master != nil {

	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn, bufio.NewReader(conn), false)
	}
}
