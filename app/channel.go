package main

var Channels = make(map[string]int)

func subscribe(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	Channels[args[1]] += 1
	numChannels := 0
	for _, value := range Channels {
		numChannels += value
	}

	return EncodeRESParray([]any{"subscribe", args[1], numChannels})
}
