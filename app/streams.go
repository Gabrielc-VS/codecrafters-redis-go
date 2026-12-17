package main

import (
	"fmt"
	"net"
	"regexp"
	"strings"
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

var (
	MsAndSeqReg = regexp.MustCompile(`^\d+-\d+$`)
	MsOnlyReg   = regexp.MustCompile(`^\d+$`)
)

func xrange(conn net.Conn, array []string) error {
	if len(array) != 4 {
		return ErrNumArgs
	}

	key := array[1]

	start, err := parseRangeEntryID(array[2], true)
	if err != nil {
		return err
	}

	stop, err := parseRangeEntryID(array[3], true)
	if err != nil {
		return err
	}

	mapValue, ok := ReadFromMap(key)
	if !ok {
		_, err := conn.Write(EncodeRESParray([]any{})) //return empty array
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	stream, ok := mapValue.(Stream)
	if !ok {
		return ErrMapType
	}

	//capture loop
	outputArray := make([]any, 0)
	for _, entry := range stream.Entries {

		startTest := entry.id.ms > start.ms || (entry.id.ms == start.ms && entry.id.seq >= start.seq)
		stopTest := entry.id.ms < stop.ms || (entry.id.ms == stop.ms && entry.id.seq <= stop.seq)

		if startTest && stopTest {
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

func xread(conn net.Conn, array []string) error {
	if len(array) < 4 {
		return ErrNumArgs
	}
	if !strings.EqualFold(array[1], "streams") {
		return ErrArgFormat
	}

	count := (len(array) - 2) / 2
	keys, ids := array[2:2+count], array[2+count:]

	output := []any{}

	for i, key := range keys {
		id, err := parseEntryID(ids[i])
		if err != nil {
			return err
		}

		mapValue, ok := ReadFromMap(key)
		if !ok {
			_, err := conn.Write(EncodeRESParray([]any{})) //return empty array
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
			return nil
		}

		stream, ok := mapValue.(Stream)
		if !ok {
			return ErrMapType
		}

		streamArray := []any{key}
		for _, entry := range stream.Entries {
			if entry.id.ms > id.ms || (entry.id.ms == id.ms && entry.id.seq > id.seq) {
				mapArray := make([]any, 0, len(entry.fields)*2)
				for k, v := range entry.fields {
					mapArray = append(mapArray, k, v)
				}

				streamArray = append(streamArray, []any{[]any{entry.id.String(), mapArray}})
			}
		}

		output = append(output, streamArray)

	}

	_, err := conn.Write(EncodeRESParray(output))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
