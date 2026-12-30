package main

type Channel struct {
}

var numChannels int = 0

func subscribe(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	numChannels += 1

	return EncodeRESParray([]any{"subscribe", args[1], numChannels})
}
