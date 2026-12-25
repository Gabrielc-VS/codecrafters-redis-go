package main

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, true
}

func (q *Queue[T]) isEmpty() bool {
	return len(q.items) == 0
}

func HandleCommand(args []string, queueCommands *bool, commandQueue *Queue[[]string]) string {
	command := args[0]

	switch command {
	case "MULTI":
		return multi(args, queueCommands)

	case "EXEC":
		return exec(args, queueCommands, commandQueue)

	case "DISCARD":
		return discard(args, queueCommands, commandQueue)

	case "WATCH":
		return watch(args, queueCommands)

	case "UNWATCH":
		return unwatch(args, queueCommands)
	}

	if *queueCommands {
		commandQueue.Enqueue(args)
		return EncodeSimpleString("QUEUED")
	}

	switch command {
	case "PING":
		return ping(args)

	case "ECHO":
		return echo(args)

	case "SET":
		return set(args)

	case "GET":
		return get(args)

	case "RPUSH":
		return rpush(args)

	case "LPUSH":
		return lpush(args)

	case "LRANGE":
		return lrange(args)

	case "LLEN":
		return llen(args)

	case "LPOP":
		return lpop(args)

	case "BLPOP":
		return blpop(args)

	case "TYPE":
		return typeCommand(args)

	case "XADD":
		return xadd(args)

	case "XRANGE":
		return xrange(args)

	case "XREAD":
		return xread(args)

	case "INCR":
		return incr(args)

	case "INFO":
		return info(args)

	case "REPLCONF":
		return replconf(args)

	case "PSYNC": // this is unique because it has 2 returns
		return psync(args)

	default:
		return EncodeSimpleError("ERR unknown Command")
	}

}

func ping(args []string) string {
	return EncodeSimpleString("PONG")
}

func echo(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	return EncodeBulkString(args[1])
}
