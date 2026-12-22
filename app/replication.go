package main

import "fmt"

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
