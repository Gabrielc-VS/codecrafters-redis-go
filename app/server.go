package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
)

type ServerConfig struct {
	port   string
	offset uint64

	master  *Master
	replica *Replica
}

type Master struct {
	MasterReplID     string
	MasterReplOffset int

	replicaMutex sync.Mutex
	replicas     []net.Conn
}

type Replica struct {
	masterHost string
	masterPort string
}

var config ServerConfig

func createConfig() error {
	port := flag.String("port", "6379", "Port to listen on")
	master := flag.String("replicaof", "", "Master port to listen to")
	flag.Parse()

	config = ServerConfig{
		port: *port,
	}

	if master != nil && *master != "" {
		masterHost, masterPort, ok := strings.Cut(*master, " ")
		if !ok {
			return fmt.Errorf("Invalid master server, must be masterHost masterPort")
		}

		//attempt to bind to master
		conn, err := net.Dial("tcp", net.JoinHostPort(masterHost, masterPort))
		if err != nil {
			fmt.Println("Failed to bind to master")
			os.Exit(1)
		}

		reader, err := configureReplica(conn)
		if err != nil {
			fmt.Println("Replica error:", err.Error())
			os.Exit(1)
		}

		//set config
		config.master = nil
		config.replica = &Replica{
			masterHost: masterHost,
			masterPort: masterPort,
		}

		//create connection for master propagation
		go handleConnection(conn, reader, true)

	} else {
		config.master = &Master{
			MasterReplID:     generateRandomHex(40),
			MasterReplOffset: 0,
		}
		config.replica = nil
	}

	return nil
}

func configureReplica(conn net.Conn) (*bufio.Reader, error) {
	reader := bufio.NewReader(conn)

	sendCommand := func(args []any, expectedResponse string) error {
		if _, err := conn.Write([]byte(EncodeRESParray(args))); err != nil {
			return err
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		if !strings.HasPrefix(line, expectedResponse) {
			return fmt.Errorf("Unexpected response")
		}

		return nil
	}

	if err := sendCommand([]any{"PING"}, "+PONG"); err != nil {
		return nil, err
	}

	if err := sendCommand([]any{"REPLCONF", "listening-port", config.port}, "+OK"); err != nil {
		return nil, err
	}

	if err := sendCommand([]any{"REPLCONF", "capa", "psync2"}, "+OK"); err != nil {
		return nil, err
	}

	if err := sendCommand([]any{"PSYNC", "?", "-1"}, "+FULLRESYNC"); err != nil {
		return nil, err
	}

	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if line[0] != '$' {
		return nil, fmt.Errorf("Invalid prefix")
	}

	length, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if _, err := io.CopyN(io.Discard, reader, int64(length)); err != nil {
		return nil, err
	}

	return reader, nil
}

func addReplica(conn net.Conn) {
	if config.master == nil {
		return
	}

	config.master.replicaMutex.Lock()
	config.master.replicas = append(config.master.replicas, conn)
	config.master.replicaMutex.Unlock()
}
