package main

func subscribe(args []string, subscribed *map[string]struct{}) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	(*subscribed)[args[1]] = struct{}{}

	return EncodeRESParray([]any{"subscribe", args[1], len(*subscribed)})
}
