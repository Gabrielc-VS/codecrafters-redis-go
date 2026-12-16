package main

import (
	"fmt"
	"net"
	"strconv"
)

func typeCommand(conn net.Conn, array []string) error {
	if len(array) != 2 {
		return ErrNumArgs
	}

	key := array[1]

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

func xadd(conn net.Conn, array []string) error {
	if len(array) < 5 || len(array)%2 != 1 { //must be odd for pair values, 3 + n*pairs
		return ErrNumArgs
	}

	key := array[1]

	ms, seq, autoMs, autoSeq, err := determineGenerationMethod(array[2])
	if err != nil {
		return err
	}

	mapValue, ok := ReadFromMap(key)
	if !ok { //couldn't find so will initialize to stream
		mapValue = Stream{}
	}

	stream, ok := mapValue.(Stream)
	if !ok {
		return ErrMapType
	}

	entryID, err := generateEntryID(ms, seq, autoMs, autoSeq, stream)
	if err != nil {
		return err
	}

	var entry *StreamEntry
	for _, loopEntry := range stream.Entries {
		if loopEntry.id == entryID {
			entry = &loopEntry
			break
		}
	}

	if entry == nil { //create entry
		newEntry := StreamEntry{
			id:     entryID,
			fields: make(map[string]string, 0),
		}
		stream.Entries = append(stream.Entries, newEntry)
		entry = &newEntry
	}

	for i := 3; i < len(array)-1; i += 2 {
		entryKey := array[i]
		entryValue := array[i+1]

		entry.fields[entryKey] = entryValue
	}

	WriteToMap(key, stream)

	_, err = conn.Write(EncodeBulkString(entry.id.String()))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func xrange(conn net.Conn, array []string) error {
	if len(array) != 4 {
		return ErrNumArgs
	}

	key := array[1]
	startStr := array[2]
	stopStr := array[3]

	mapValue, ok := ReadFromMap(key)
	if !ok {

	}
	stream, ok := mapValue.(Stream)
	if !ok {
		fmt.Println("Can't convert to string")
		_, err := conn.Write(EncodeRESParray([]any{})) //return empty array
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	var startMs, startSeq uint64
	var stopMs, stopSeq uint64

	_, err := fmt.Sscanf(startStr, "%d-%d", &startMs, &startSeq)
	if err != nil {
		startMs, err = strconv.ParseUint(startStr, 10, 64)
		startSeq = 0
		if err != nil {
			if startStr == "-" {
				startMs = stream.Entries[0].id.ms
				startSeq = stream.Entries[0].id.seq
			} else {
				return ErrArgFormat
			}
		}
	}

	_, err = fmt.Sscanf(stopStr, "%d-%d", &stopMs, &stopSeq)
	if err != nil {
		stopMs, err = strconv.ParseUint(stopStr, 10, 64)
		if err != nil {
			if stopStr == "-" {
				startMs = stream.Entries[len(stream.Entries)-1].id.ms
				startSeq = stream.Entries[len(stream.Entries)-1].id.seq
			} else {
				return ErrArgFormat
			}
		}

		//get last sequence
		stopSeq = 0
		for _, entry := range stream.Entries {
			if entry.id.ms == stopMs {
				stopSeq = max(stopSeq, entry.id.seq)
			}
		}
	}

	//capture loop
	outputArray := make([]any, 0)
	for _, entry := range stream.Entries {

		if (entry.id.ms > startMs && entry.id.ms < stopMs) || (entry.id.ms == startMs && entry.id.seq >= startSeq && entry.id.ms == stopMs && entry.id.seq <= stopSeq) {

			mapArray := make([]any, 0, len(entry.fields)*2)
			for k, v := range entry.fields {
				mapArray = append(mapArray, k, v)
			}

			entryArray := []any{entry.id.String(), mapArray}

			outputArray = append(outputArray, entryArray)
		}
	}

	_, err = conn.Write(EncodeRESParray(outputArray))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil

}
