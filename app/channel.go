package main

var Channels = make(map[string]struct{})

func subscribe(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	Channels[args[1]] = struct{}{}

	return EncodeRESParray([]any{"subscribe", args[1], len(Channels)})
}
