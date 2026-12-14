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

	idString, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 3rd argument type, must be string")
	}

	ms, seq, autoMs, autoSeq, err := determineGenerationMethod(idString)
	if err != nil {
		return err
	}

	fmt.Printf("Reading key: %s\n", key)
	mapValue, ok := ReadFromMap(key)
	if !ok { //couldn't find so will initialize to stream
		fmt.Println("Couldn't find key, init empty string")
		mapValue = Stream{}
	}

	stream, ok := mapValue.(Stream)
	if !ok {
		return fmt.Errorf("Cannot write to map key with invalid type")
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

	for i := 3; i < len(array); i += 2 {
		entryKey, ok := array[i].(string)
		if !ok {
			return fmt.Errorf("Invalid entry key type, must be string")
		}

		entryValue, ok := array[i+1].(string)
		if !ok {
			return fmt.Errorf("Invalid entry value type, must be string")
		}

		entry.fields[entryKey] = entryValue
	}

	fmt.Printf("Writing key: %s\n", key)
	WriteToMap(key, stream)

	_, err = conn.Write(EncodeBulkString(entryID))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}
