package main

var Watched = make(map[string]bool)

func watch(args []string, queueCommands *bool) string {
	if len(args) < 2 {
		return ErrNumArgs
	}

	if *queueCommands {
		return EncodeSimpleError("ERR WATCH inside MULTI is not allowed")
	}

	for i := 1; i < len(args); i++ {
		Watched[args[i]] = false
	}

	return EncodeSimpleString("OK")
}

func unwatch(args []string, queueCommands *bool) string {
	if len(args) != 1 {
		return ErrNumArgs
	}

	if *queueCommands {
		return EncodeSimpleError("ERR UNWATCH inside MULTI is not allowed")
	}

	clear(Watched)

	return EncodeSimpleString("OK")
}
