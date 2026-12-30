package main

var Channels = make(map[string]int)

func subscribe(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	Channels[args[1]] += 1

	return EncodeRESParray([]any{"subscribe", args[1], Channels[args[1]]})
}
