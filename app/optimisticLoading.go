package main

var Watched = make(map[string]bool)

func watch(args []string, queueCommands *bool) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	if *queueCommands {
		return EncodeSimpleError("ERR WATCH inside MULTI is not allowed")
	}

	key := args[1]

	Watched[key] = false
	return EncodeSimpleString("OK")
}
