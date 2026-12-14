package main

import (
	"fmt"
	"net"
)

func typeCommand(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	value, ok := ReadFromMap(key)
	if !ok {
		_, err := conn.Write(EncodeSimpleString("none"))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	_, err := conn.Write(EncodeSimpleString(value.Type().String()))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func xadd(conn net.Conn, array []any) error {
	if len(array) < 5 || len(array)%2 != 1 { //must be odd for pair values, 3 + n*pairs
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	entryID, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 3rd argument type, must be string")
	}

	var millisecondsTime, sequenceNumber int
	_, err := fmt.Sscanf(entryID, "%d-%d", &millisecondsTime, &sequenceNumber)
	if err != nil {
		return fmt.Errorf("Error extracting millisecondsTime or sequenceNumber from entryID")
	}

	mapValue, ok := ReadFromMap(key)
	if !ok { //couldn't find so will initialize to stream
		//validate entryID
		if millisecondsTime <= 0 || sequenceNumber <= 0 {
			return fmt.Errorf("ERR The ID specified in XADD is equal or smaller than the target stream top item")
		}
		mapValue = make(Stream)
	}

	stream, ok := mapValue.(Stream)
	if !ok {
		return fmt.Errorf("Cannot write to map key with invalid type")
	}

	for key := range stream {
		var keyMilliseconds, keySequenceNumber int
		_, err := fmt.Sscanf(key, "%d-%d", &keyMilliseconds, &keySequenceNumber)
		if err != nil {
			return fmt.Errorf("Error extracting milliseconds or sequenceNumber from validation entryID")
		}

		if millisecondsTime < keyMilliseconds {
			return fmt.Errorf("ERR The ID specified in XADD is equal or smaller than the target stream top item")
		} else if millisecondsTime == keyMilliseconds {
			if sequenceNumber <= keySequenceNumber {
				return fmt.Errorf("ERR The ID specified in XADD is equal or smaller than the target stream top item")
			}
		}

	}

	for i := 3; i < len(array); i += 2 {
		entryKey, ok := array[i].(string)
		if !ok {
			return fmt.Errorf("Invalid entry key type, must be string")
		}

		entryValue, ok := array[i+1].(string)
		if !ok {
			return fmt.Errorf("Invalid entry value type, must be string")
		}

		if stream[entryID] == nil {
			stream[entryID] = make(StreamEntry)
		}
		stream[entryID][entryKey] = entryValue
	}

	WriteToMap(key, stream)

	_, err = conn.Write(EncodeBulkString(entryID))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
