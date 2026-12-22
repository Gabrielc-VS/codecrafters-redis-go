package main

func info(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	switch args[1] {
	case "replication":
		if config.masterHost != nil {
			return EncodeBulkString("role:slave")
		} else {
			return EncodeBulkString("role:master")
		}

	default:
		return ErrArgFormat
	}

}
