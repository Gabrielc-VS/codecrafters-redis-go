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

func HandleCommand(conn net.Conn, array []string) string {
	command := array[0]
	fmt.Println("Command", command)

	switch command {
	case "PING":
		return ping(conn, array)

	case "ECHO":
		return echo(conn, array)

	case "SET":
		return set(conn, array)

	case "GET":
		return get(conn, array)

	case "RPUSH":
		return rpush(conn, array)

	case "LPUSH":
		return lpush(conn, array)

	case "LRANGE":
		return lrange(conn, array)

	case "LLEN":
		return llen(conn, array)

	case "LPOP":
		return lpop(conn, array)

	case "BLPOP":
		return blpop(conn, array)

	case "TYPE":
		return typeCommand(conn, array)

	case "XADD":
		return xadd(conn, array)

	case "XRANGE":
		return xrange(conn, array)

	case "XREAD":
		return xread(conn, array)

	case "INCR":
		return incr(conn, array)

	case "WATCH":
		return watch(conn, array)

	default:
		return EncodeSimpleError("ERR unknown Command")
	}

}

func ping(conn net.Conn, array []string) string {
	return EncodeSimpleString("PONG")
}

func echo(conn net.Conn, array []string) string {
	if len(array) != 2 {
		return ErrNumArgs
	}

	return EncodeBulkString(array[1])
}
