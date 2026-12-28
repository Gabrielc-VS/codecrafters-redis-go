package main

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

// return the config information of the server
func info(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	switch args[1] {
	case "replication":
		if config.master != nil {
			masterInformation := "role:master\n" +
				fmt.Sprintf("master_replid:%s\n", config.master.MasterReplID) +
				fmt.Sprintf("master_repl_offset:%d\n", config.offset)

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

// configure replicas
func replconf(conn net.Conn, args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}

	switch args[1] {
	case "listening-port", "capa":
		return EncodeSimpleString("OK")
	case "GETACK":
		if args[2] == "*" {
			return EncodeRESParray([]any{"REPLCONF", "ACK", fmt.Sprintf("%d", config.offset)})
		}

	case "ACK": // if we receive ack we update that replicas offset with the value we receive
		offset, err := strconv.ParseUint(args[2], 10, 64)
		if err != nil {
			return ""
		}

		if config.master != nil {
			config.master.replicaMutex.Lock()
			updateReplicaOffsets(conn, offset)
			config.master.replicaMutex.Unlock()
		}

		return ""

	default:
		return ErrArgFormat
	}

	return ErrArgFormat
}

func updateReplicaOffsets(conn net.Conn, offset uint64) {
	fmt.Println("UPDATE")
	if config.master == nil {
		return
	}

	for _, replica := range config.master.replicas {
		if replica.conn == conn {
			replica.offset = offset
			fmt.Printf("Update replica: %d\n", offset)
		}
	}
}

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
			return EncodeSimpleError("Error Reading RDB file")
		}

		//this adds to the masters list of connections
		addReplica(conn)

		return fmt.Sprintf("+FULLRESYNC %s %d\r\n$%d\r\n%s",
			config.master.MasterReplID, 0, //0 is temp, will later be config.offset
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

	numReplicas, err := strconv.Atoi(args[1])
	if err != nil {
		return ErrArgType
	}

	ms, err := strconv.Atoi(args[2])
	if err != nil {
		return ErrArgType
	}

	offset := config.offset

	countValid := func() (n int) {
		for _, replica := range config.master.replicas {
			if replica.offset >= offset {
				n++
			}
		}
		return n
	}

	config.master.replicaMutex.Lock()
	if countValid() < numReplicas { //ask replicas for update
		for _, replica := range config.master.replicas {
			if _, err := replica.conn.Write([]byte(EncodeRESParray([]any{"REPLCONF", "GETACK", "*"}))); err != nil {
				return ""
			}
		}
	}
	config.master.replicaMutex.Unlock()

	timeout := time.Now().Add(time.Duration(ms) * time.Millisecond)

	for {
		config.master.replicaMutex.Lock()
		n := countValid()
		config.master.replicaMutex.Unlock()

		if n >= numReplicas || (ms > 0 && !timeout.After(time.Now())) {
			return EncodeRESPint(int64(n))
		}

	}
}
