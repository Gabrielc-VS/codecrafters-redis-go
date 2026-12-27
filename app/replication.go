package main

import (
	"bufio"
	"fmt"
	"net"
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
		if args[2] == "*" {
			return EncodeRESParray([]any{"REPLCONF", "ACK", fmt.Sprintf("%d", config.offset)})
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

		addReplica(conn)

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

		validReplicas := 0
		for _, conn := range config.master.replicas {
			offset, err := getReplicaOffset(conn)
			if err != nil {
				return EncodeSimpleString(err.Error())
			}

			if offset == config.offset {
				validReplicas += 1
			}

		}

		if validReplicas == numReplicas {
			return EncodeRESPint(int64(len(config.master.replicas)))
		}
	}

	return EncodeRESPint(int64(len(config.master.replicas)))
}

func getReplicaOffset(conn net.Conn) (uint64, error) {
	if _, err := conn.Write([]byte(EncodeRESParray([]any{"REPLCONF", "GETACK", "*"}))); err != nil {
		return 0, err
	}

	reader := bufio.NewReader(conn)

	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	if !strings.HasPrefix(line, "REPLCONF") {
		return 0, fmt.Errorf("Unexpected response")
	}

	line, err = reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	if !strings.HasPrefix(line, "ACK") {
		return 0, fmt.Errorf("Unexpected response")
	}

	line, err = reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	offset, err := strconv.Atoi(line)
	if err != nil {
		return 0, err
	}

	return uint64(offset), nil
}
