package main

import (
	"fmt"
	"net"
)

func HandleCommand(conn net.Conn, args []string, queueCommands *bool, commandQueue *Queue[[]string], subscribed *map[string]struct{}) string {
	command := args[0]

	switch command {
	//optimisticLoading
	case "MULTI":
		return multi(args, queueCommands)

	case "EXEC":
		return exec(conn, args, queueCommands, commandQueue, subscribed)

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

	propagateCommand := func() {
		if config.master == nil {
			return
		}
		config.master.replicaMutex.Lock()
		defer config.master.replicaMutex.Unlock()
		propagateWrite([]byte(EncodeRESParray(stringToAnyArray(args))))

	}

	switch command {
	//write commands
	case "SET":
		propagateCommand()
		return set(args)

	case "RPUSH":
		propagateCommand()
		return rpush(args)

	case "LPUSH":
		propagateCommand()
		return lpush(args)

	case "LPOP":
		propagateCommand()
		return lpop(args)

	case "BLPOP":
		propagateCommand()
		return blpop(args)

	case "XADD":
		propagateCommand()
		return xadd(args)

	case "INCR":
		propagateCommand()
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
		return replconf(conn, args)

	case "PSYNC":
		return psync(conn, args)

	case "WAIT":
		return wait(args)

	case "CONFIG":
		return configGet(args)

	case "KEYS":
		return keys(args)

	case "SUBSCRIBE":
		return subscribe(args, subscribed)

	default:
		fmt.Println("Unknown command:", command)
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

func propagateWrite(command []byte) {
	for _, replica := range config.master.replicas {
		if _, err := replica.conn.Write(command); err != nil {
		}
	}

	//update masters offset for write commands
	config.offset += uint64(len(command))
}
