package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
)

func handleConnection(conn net.Conn, reader *bufio.Reader, fromMaster bool) {
	defer conn.Close()

	//queue of commands if we have MULTI active
	var commandQueue Queue[[]string]
	//queue Command flag
	queueCommands := false

	//client channels
	subscribed := new(make(map[string]struct{}))

	for { //constantly read any info from the user

		//parse the input into RESP array values and get the no. bytes of input
		args, err := Parser(reader)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, syscall.ECONNRESET) {
				fmt.Println("Parser error: ", err.Error())
			}
			return
		}

		if len(args) == 0 {
			continue
		}

		for i, arg := range args {
			fmt.Printf("arg %d: %s", i, arg)
		}

		//flag for special replica output of GETACK command
		isGetAck := len(args) == 3 && args[1] == "GETACK"

		//get the commandOutput
		output := HandleCommand(conn, args, &queueCommands, &commandQueue, subscribed)

		//only output if not a propagation, unless getAck command
		if !fromMaster || isGetAck { //this writes the replconf ack response
			_, err = conn.Write([]byte(output))
			if err != nil {
				fmt.Println("Error Writing to client: ", err.Error())
			}
		}

		//calculate offset, must be done at the end to ensure only handled commands are counted
		if fromMaster {
			config.offset += uint64(len([]byte(EncodeRESParray(stringToAnyArray(args)))))
		}
	}
}

func main() {
	defer manifestFile.Close()
	defer appendFile.Close()
	//create server specific config
	//also establishes propagation connection with master if it is a replica
	if err := createConfig(); err != nil {
		fmt.Println("Config error: ", err.Error())
		os.Exit(1)
	}

	//create a listener for the server
	l, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", config.port))
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	//accept multiple connections on the server
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn, bufio.NewReader(conn), false)
	}
}
