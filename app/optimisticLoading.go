package main

var watched = make(map[string]struct{})

func watch(args []string, queueCommands *bool) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	if *queueCommands {
		return EncodeSimpleError("ERR WATCH inside MULTI is not allowed")
	}

	key := args[1]

	watched[key] = struct{}{}
	return EncodeSimpleString("OK")
}
