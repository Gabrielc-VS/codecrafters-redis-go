package main

import (
	"fmt"
	"net"
	"strconv"
)

func incr(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	key := args[1]

	mapValue, ok := ReadFromMap(key)
	if !ok {
		WriteToMap(key, String{"1", nil}, args[0])
		return EncodeRESPint(1)
	}

	value, ok := mapValue.(String)
	if !ok {
		return ErrMapType
	}

	intValue, err := strconv.ParseInt(value.value, 10, 64)
	if err != nil {
		return EncodeSimpleError("ERR value is not an integer or out of range")
	}

	WriteToMap(key, String{fmt.Sprintf("%d", intValue+1), nil}, args[0])
	return EncodeRESPint(int64(intValue + 1))
}

func multi(args []string, queueCommands *bool) string {
	if len(args) != 1 {
		return ErrNumArgs
	}

	*queueCommands = true
	return EncodeSimpleString("OK")
}

func exec(conn net.Conn, args []string, queueCommands *bool, commandQueue *Queue[[]string], subscribed *map[string]struct{}) string {
	if len(args) != 1 {
		return ErrNumArgs
	}

	if !*queueCommands {
		return EncodeSimpleError("ERR EXEC without MULTI")
	}

	*queueCommands = false

	for key, modified := range Watched {
		fmt.Printf("key: %s, %t\n", key, modified)
		if modified {
			clear(Watched)
			clear(commandQueue.items)
			commandQueue.items = commandQueue.items[:0]
			return NULLRESPARRAY
		}
	}
	clear(Watched)

	output := fmt.Sprintf("*%d\r\n", len(commandQueue.items))
	for !commandQueue.isEmpty() {
		commandArgs, ok := commandQueue.Dequeue()
		if !ok {
			continue
		}
		// fmt.Printf("EXEC Command: %s", commandArgs[0])

		output += HandleCommand(conn, commandArgs, queueCommands, commandQueue, subscribed)
	}

	return output
}

func discard(args []string, queueCommands *bool, commandQueue *Queue[[]string]) string {
	if len(args) != 1 {
		return ErrNumArgs
	}

	if !*queueCommands {
		return EncodeSimpleError("ERR DISCARD without MULTI")
	}

	*queueCommands = false
	clear(commandQueue.items)
	commandQueue.items = commandQueue.items[:0]

	clear(Watched)
	return EncodeSimpleString("OK")
}
