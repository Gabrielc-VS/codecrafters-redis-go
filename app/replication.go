package main

import (
	"bufio"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"
)

func info(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	switch args[1] {
	case "replication":
		if config.master != nil {
			masterInformation := "role:master\n" +
				fmt.Sprintf("master_replid:%s\n", config.master.MasterReplID) +
				fmt.Sprintf("master_repl_offset:%d\n", config.master.MasterReplOffset)

			return EncodeBulkString(masterInformation)
		} else if config.replica != nil {
			replicaInformation := "role:slave"
			return EncodeBulkString(replicaInformation)
		} else {
			return EncodeSimpleError("Missing Server information")
		}

	default:
		return ErrArgFormat
	}

}

func replconf(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}

	switch args[1] {
	case "listening-port":
		return EncodeSimpleString("OK")
	case "capa":
		return EncodeSimpleString("OK")
	case "GETACK":
		if args[2] == "*" && config.replica != nil {
			fmt.Printf("replconf offset: %d", config.replica.offset)
			return EncodeRESParray([]any{"REPLCONF", "ACK", fmt.Sprintf("%d", config.replica.offset)})
		}

		return ErrArgFormat

	default:
		return ErrArgFormat
	}

}

const EmptyRDB string = "UkVESVMwMDEx+glyZWRpcy12ZXIFNy4yLjD6CnJlZGlzLWJpdHPAQPoFY3RpbWXCbQi8ZfoIdXNlZC1tZW3CsMQQAPoIYW9mLWJhc2XAAP/wbjv+wP9aog=="

func psync(conn net.Conn, args []string) string { //command response, file response
	if len(args) != 3 {
		return ErrNumArgs
	}

	if args[1] == "?" && args[2] == "-1" {

		if config.master == nil {
			return EncodeSimpleError("Err asking for master information from replica")
		}

		binary, err := readRDB()
		if err != nil {
			return EncodeSimpleError("Error Reading RBB file")
		}

		addReplConn(conn)

		return fmt.Sprintf("+FULLRESYNC %s %d\r\n$%d\r\n%s",
			config.master.MasterReplID, config.master.MasterReplOffset,
			len(binary), string(binary)) //file
	}

	return ErrArgFormat

}

func wait(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}

	if config.master == nil {
		return EncodeSimpleError("Invalid server type, must be master")
	}

	start := time.Now()

	numReplicas, err := strconv.Atoi(args[1])
	if err != nil {
		return ErrArgType
	}

	ms, err := strconv.Atoi(args[2])
	if err != nil {
		return ErrArgType
	}

	timeout := start.Add(time.Duration(ms) * time.Millisecond)

	for timeout.After(time.Now()) {
		if len(config.master.replConns) == numReplicas {
			return EncodeRESPint(int64(len(config.master.replConns)))
		}
	}

	return EncodeRESPint(int64(len(config.master.replConns)))
}

func readRDB() ([]byte, error) {
	binary, err := base64.StdEncoding.DecodeString(EmptyRDB)
	if err != nil {
		return nil, err
	}

	return binary, nil
}

func addReplConn(conn net.Conn) {
	config.master.replConnMutex.Lock()
	config.master.replConns = append(config.master.replConns, conn)
	config.master.replConnMutex.Unlock()

	// config.master.MasterReplOffset += 1
}

func createConfig() error {
	port := flag.String("port", "6379", "Port to listen on")
	master := flag.String("replicaof", "", "Master port to listen to")
	flag.Parse()

	config = ServerConfig{
		port: *port,
	}

	var masterConfig *MasterConfig = nil
	var replicaConfig *ReplicaConfig = nil

	if master != nil && *master != "" {
		masterHost, masterPort, ok := strings.Cut(*master, " ")
		if !ok {
			return fmt.Errorf("Invalid master server, must be masterHost masterPort")
		}

		replicaConfig = &ReplicaConfig{
			masterHost: masterHost,
			masterPort: masterPort,
		}

	} else {
		masterConfig = &MasterConfig{
			MasterReplID:     generateRandomHex(40),
			MasterReplOffset: 0,
		}
	}

	config.master = masterConfig
	config.replica = replicaConfig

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

func closeConnection(conn net.Conn) {
	for i, replConn := range config.master.replConns {
		if replConn == conn {
			slices.Delete(config.master.replConns, i, 1)
		}
	}
	conn.Close()
}
