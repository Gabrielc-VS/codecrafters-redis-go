package main

func info(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	if args[1] != "replication" {
		return ErrArgFormat
	}

	return EncodeBulkString("role:master")

}
