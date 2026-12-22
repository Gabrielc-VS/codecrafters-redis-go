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
