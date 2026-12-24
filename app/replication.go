package main

import (
	"fmt"
	"net"
	"os"
	"strings"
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

	if args[1] != "listening-port" && args[1] != "capa" {
		return ErrArgFormat
	}

	return EncodeSimpleString("OK")
}

func psync(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}

	if args[1] == "?" && args[2] == "-1" {
		if config.master == nil {
			return EncodeSimpleError("Err asking for master information from replica")
		}
		return EncodeSimpleString(fmt.Sprintf("FULLRESYNC %s %d", config.master.MasterReplID, config.master.MasterReplOffset))
	}

	return ErrArgFormat
}

func handleReplice() {
	conn, err := net.Dial("tcp", net.JoinHostPort(config.replica.masterHost, config.replica.masterPort))
	if err != nil {
		fmt.Println("Failed to bind to master")
		os.Exit(1)
	}
	defer conn.Close()

	conn.Write([]byte(EncodeRESParray([]any{"PING"})))

	buffer := make([]byte, 1024)

	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading from master: ", err.Error())
		os.Exit(1)
	}
	if string(buffer[:n]) != "+PONG\r\n" {
		fmt.Println("Error replica ping")
		os.Exit(1)
	}

	conn.Write([]byte(EncodeRESParray([]any{"REPLCONF", "listening-port", config.port})))
	n, err = conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading from master: ", err.Error())
		os.Exit(1)
	}
	if string(buffer[:n]) != "+OK\r\n" {
		fmt.Println("Error replica listening port")
		os.Exit(1)
	}

	conn.Write([]byte(EncodeRESParray([]any{"REPLCONF", "capa", "psync2"})))
	n, err = conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading from master: ", err.Error())
		os.Exit(1)
	}
	if string(buffer[:n]) != "+OK\r\n" {
		fmt.Println("Error replica psync")
		os.Exit(1)
	}

	conn.Write([]byte(EncodeRESParray([]any{"PSYNC", "?", "-1"})))
	n, err = conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading from master: ", err.Error())
		os.Exit(1)
	}
	if !strings.Contains(string(buffer[:n]), "+FULLRESYNC") {
		fmt.Println("Error psync")
		os.Exit(1)
	}
}

func handleMaster() {

}
