package main

import (
	"fmt"
	"net"
)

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

func HandleCommand(conn net.Conn, args []string, queueCommands *bool, commandQueue *Queue[[]string]) string {
	command := args[0]

	switch command {
	//optimisticLoading
	case "MULTI":
		return multi(args, queueCommands)

	case "EXEC":
		return exec(conn, args, queueCommands, commandQueue)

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
	//write commands
	case "SET":
		writeCommand(args)
		return set(args)

	case "RPUSH":
		writeCommand(args)
		return rpush(args)

	case "LPUSH":
		writeCommand(args)
		return lpush(args)

	case "LPOP":
		writeCommand(args)
		return lpop(args)

	case "BLPOP":
		writeCommand(args)
		return blpop(args)

	case "XADD":
		writeCommand(args)
		return xadd(args)

	case "INCR":
		writeCommand(args)
		return incr(args)

	//read commands
	case "PING":
		return ping(args)

	case "ECHO":
		return echo(args)

	case "GET":
		return get(args)

	case "LRANGE":
		return lrange(args)

	case "LLEN":
		return llen(args)

	case "TYPE":
		return typeCommand(args)

	case "XRANGE":
		return xrange(args)

	case "XREAD":
		return xread(args)

	case "INFO":
		return info(args)

	case "REPLCONF":
		return replconf(args)

	case "PSYNC":
		return psync(conn, args)

	case "WAIT":
		return wait(args)

	default:
		fmt.Println("Unknown command:", command)
		return EncodeSimpleError("ERR unknown Command")
	}

}

func writeCommand(args []string) {
	if config.master != nil {
		for _, conn := range config.master.replConns {
			conn.Write([]byte(EncodeRESParray(stringToAnyArray(args))))
		}
	}
}

func stringToAnyArray(stringArray []string) []any {
	output := make([]any, len(stringArray))
	for i, value := range stringArray {
		output[i] = value
	}

	return output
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
