package main

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func typeCommand(conn net.Conn, array []string) string {
	if len(array) != 2 {
		return ErrNumArgs
	}

	key := array[1]

	value, ok := ReadFromMap(key)
	if !ok {
		return EncodeSimpleString("none")
	}
	return EncodeSimpleString(value.Type().String())
}

func xadd(conn net.Conn, array []string) string {
	if len(array) < 5 || len(array)%2 != 1 { //must be odd for pair values, 3 + n*pairs
		return ErrNumArgs
	}

	key := array[1]

	ms, seq, autoMs, autoSeq, err := determineGenerationMethod(array[2])
	if err != nil {
		return EncodeSimpleError(err.Error())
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
		return EncodeSimpleError(err.Error())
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
	return EncodeBulkString(entry.id.String())
}

var (
	MsAndSeqReg = regexp.MustCompile(`^\d+-\d+$`)
	MsOnlyReg   = regexp.MustCompile(`^\d+$`)
)

func xrange(conn net.Conn, array []string) string {
	if len(array) != 4 {
		return ErrNumArgs
	}

	key := array[1]

	start, err := parseRangeEntryID(array[2], true)
	if err != nil {
		return EncodeSimpleError(err.Error())
	}

	stop, err := parseRangeEntryID(array[3], true)
	if err != nil {
		return EncodeSimpleError(err.Error())
	}

	mapValue, ok := ReadFromMap(key)
	if !ok {
		return EncodeRESParray([]any{})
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

	return EncodeRESParray(outputArray)
}

func xread(conn net.Conn, array []string) string {
	now := time.Now()

	if len(array) < 4 {
		return ErrNumArgs
	}

	switch {
	case strings.EqualFold(array[1], "block"):

		ms, err := strconv.ParseUint(array[2], 10, 64)
		if err != nil {
			return ErrArgType
		}
		fmt.Printf("ms: %d\n", ms)

		timeout := now.Add(time.Duration(ms) * time.Millisecond)

		count := (len(array) - 4) / 2
		keys, ids := array[4:4+count], array[4+count:]

		for ms == 0 || timeout.After(time.Now()) {
			output, err := xreadStreams(&keys, &ids)
			if err != nil {
				return EncodeSimpleError(err.Error())
			}
			if len(output) == 0 {
				continue
			}
			return EncodeRESParray(output)
		}

		return NULLRESPARRAY

	case strings.EqualFold(array[1], "streams"):
		count := (len(array) - 2) / 2
		keys, ids := array[2:2+count], array[2+count:]

		output, err := xreadStreams(&keys, &ids)
		if err != nil {
			return EncodeSimpleError(err.Error())
		}

		return EncodeRESParray(output)

	default:
		return ErrArgFormat
	}

}

func xreadStreams(keys, ids *[]string) ([]any, error) {

	output := []any{}
	for i, key := range *keys {

		mapValue, ok := ReadFromMap(key)
		if !ok {
			continue
		}

		stream, ok := mapValue.(Stream)
		if !ok {
			continue
		}

		if (*ids)[i] == "$" {
			if len(stream.Entries) == 0 {
				(*ids)[i] = EntryID{0, 0}.String()
			} else {
				// fmt.Println("Entry: ", stream.Entries[len(stream.Entries)-1].id.String())
				(*ids)[i] = stream.Entries[len(stream.Entries)-1].id.String()
			}
		}

		id, err := parseEntryID((*ids)[i])
		if err != nil {
			continue
		}

		entryArray := make([]any, 0)
		for _, entry := range stream.Entries {
			fmt.Printf("Entry ms: %d\n", entry.id.ms)
			fmt.Printf("Entry seq: %d\n", entry.id.seq)

			fmt.Printf("id ms: %d\n", id.ms)
			fmt.Printf("id seq: %d\n", id.ms)

			if entry.id.ms < id.ms || (entry.id.ms == id.ms && entry.id.seq <= id.seq) {
				continue
			}

			mapArray := make([]any, 0, len(entry.fields)*2)
			for k, v := range entry.fields {
				mapArray = append(mapArray, k, v)
			}

			entryArray = append(entryArray, []any{entry.id.String(), mapArray})
		}

		if len(entryArray) == 0 {
			continue
		}

		output = append(output, []any{key, entryArray})
	}

	return output, nil
}
