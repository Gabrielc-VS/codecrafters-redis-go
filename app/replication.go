package main

func info(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}

	if args[1] != "replication" {
		return ErrArgFormat
	}

	return EncodeBulkString("role:master")

}
