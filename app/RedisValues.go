package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RESPtype int

const (
	RESPstring RESPtype = iota
	RESPlist
	RESPset
	RESPzset
	RESPhash
	RESPstream
	RESPvectorset
)

func (t RESPtype) String() string {
	return [...]string{"string", "list", "set", "zset", "hash", "stream", "vectorset"}[t]
}

type RedisValue interface {
	Type() RESPtype
}

type constError string

func (e constError) Error() string {
	return string(e)
}

const ( //Errors
	ErrNumArgs   = "-ERR invalid no. arguments\r\n"
	ErrArgType   = "-ERR invalid argument types\r\n"
	ErrArgFormat = "-ERR invalid argument formats\r\n"
	ErrMapType   = "-ERR get cannot access map key of invalid type\r\n"
)

// type definitions
type String struct {
	value  string
	expire *time.Time
}

type List []string
type Set map[string]struct{}
type ZSet struct{}
type Hash struct{}

type Stream struct {
	Entries []StreamEntry
}
type StreamEntry struct {
	id     EntryID
	fields map[string]string
}
type EntryID struct {
	ms  uint64
	seq uint64
}

func (e EntryID) String() string {
	return fmt.Sprintf("%d-%d", e.ms, e.seq)
}

type VectorSet struct{}

func (String) Type() RESPtype    { return RESPstring }
func (List) Type() RESPtype      { return RESPlist }
func (Set) Type() RESPtype       { return RESPset }
func (ZSet) Type() RESPtype      { return RESPzset }
func (Hash) Type() RESPtype      { return RESPhash }
func (Stream) Type() RESPtype    { return RESPstream }
func (VectorSet) Type() RESPtype { return RESPvectorset }

// var Map = make(map[string]RedisValue)
var mapMutex sync.Mutex //don't do RWLock for BLPOP

func WriteToMap(key string, value RedisValue, command string) {
	serverRDBFile.databaseMutex.Lock()
	defer serverRDBFile.databaseMutex.Unlock()

	if _, exists := Watched[key]; exists {
		Watched[key] = true
	}

	serverRDBFile.database[key] = value
	if config.appendonly == "yes" {
		if _, err := appendFile.Write([]byte(EncodeRESParray([]any{command, key, value}))); err != nil {
			fmt.Println("Cannot append Write commands to Append file: ", err.Error())
		}
	}
}

func ReadFromMap(key string) (RedisValue, bool) {
	serverRDBFile.databaseMutex.Lock()
	defer serverRDBFile.databaseMutex.Unlock()
	val, ok := serverRDBFile.database[key]
	return val, ok
}

func determineGenerationMethod(entryIDString string) (ms, seq uint64, autoMs, autoSeq bool, err error) {
	if entryIDString == "*" {
		return 0, 0, true, true, nil
	}

	msStr, seqStr, ok := strings.Cut(entryIDString, "-")
	if !ok {
		return 0, 0, false, false, fmt.Errorf("Invalid EntryID format")
	}

	ms, seq, autoMs, autoSeq = 0, 0, false, false
	if msStr == "*" {
		autoMs = true
	} else {
		ms, err = strconv.ParseUint(msStr, 10, 64)
		if err != nil {
			return 0, -0, false, false, err
		}
	}

	if seqStr == "*" {
		autoSeq = true
	} else {
		seq, err = strconv.ParseUint(seqStr, 10, 64)
		if err != nil {
			return 0, 0, false, false, err
		}
	}

	if autoSeq && ms == 0 { //edge case
		seq = 1
	}

	return ms, seq, autoMs, autoSeq, nil
}

func parseEntryID(input string) (EntryID, error) {

	msStr, seqStr, ok := strings.Cut(input, "-")
	if !ok {
		return EntryID{}, fmt.Errorf(ErrArgFormat)
	}

	ms, err := strconv.ParseUint(msStr, 10, 64)
	if err != nil {
		return EntryID{}, fmt.Errorf(ErrArgFormat)
	}

	seq, err := strconv.ParseUint(seqStr, 10, 64)
	if err != nil {
		return EntryID{}, fmt.Errorf(ErrArgFormat)
	}

	return EntryID{ms, seq}, nil
}

func parseRangeEntryID(input string, isStart bool) (EntryID, error) {
	switch input {
	case "-":
		return EntryID{0, 0}, nil // 0-0 will always be the start

	case "+":
		return EntryID{math.MaxUint64, math.MaxUint64}, nil
	}

	msStr, seqStr, hasSeq := strings.Cut(input, "-")

	ms, err := strconv.ParseUint(msStr, 10, 64)
	if err != nil {
		return EntryID{}, fmt.Errorf(ErrArgFormat)
	}

	if !hasSeq {
		if isStart {
			return EntryID{ms, 0}, nil
		} else {
			return EntryID{ms, math.MaxUint64}, nil
		}
	}

	seq, err := strconv.ParseUint(seqStr, 10, 64)
	if err != nil {
		return EntryID{}, fmt.Errorf(ErrArgFormat)
	}

	return EntryID{ms, seq}, nil

}

func generateEntryID(ms, seq uint64, autoMs, autoSeq bool, stream Stream) (EntryID, error) {
	if stream.Entries == nil || len(stream.Entries) == 0 {
		if autoMs {
			ms = uint64(time.Now().UnixMilli())
		}

		if ms == 0 && seq == 0 {
			return EntryID{}, fmt.Errorf("ERR The ID specified in XADD must be greater than 0-0")
		}
		return EntryID{ms, seq}, nil
	}

	last := stream.Entries[len(stream.Entries)-1]
	lastMs, lastSeq := last.id.ms, last.id.seq

	if autoMs {
		ms = uint64(time.Now().UnixMilli())
	}

	if autoSeq {
		if ms == lastMs {
			seq = lastSeq + 1
		} else {
			if ms == 0 {
				seq = 1
			} else {
				seq = 0
			}
		}
	}

	//validation
	if lastMs == ms && seq == 0 {
		return EntryID{}, fmt.Errorf("Invalid EntryID format")
	}

	if ms == 0 && seq == 0 {
		return EntryID{}, fmt.Errorf("ERR The ID specified in XADD must be greater than 0-0")
	}

	if ms < lastMs || (ms == lastMs && seq <= lastSeq) {
		return EntryID{}, fmt.Errorf("ERR The ID specified in XADD is equal or smaller than the target stream top item")
	}

	return EntryID{ms, seq}, nil
}
