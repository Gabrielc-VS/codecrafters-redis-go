package main

import (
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
	return []string{"string", "list", "set", "zset", "hash", "stream", "vectorset"}[t]
}

type RedisValue interface {
	Type() RESPtype
}

// type definitions
type String struct {
	value     string
	startTime *time.Time
	expire    *int64
}
type List []string
type Set map[string]struct{}
type ZSet struct{}
type Hash struct{}

type StreamEntry map[string]string
type Stream map[string]StreamEntry

type VectorSet struct{}

func (String) Type() RESPtype    { return RESPstring }
func (List) Type() RESPtype      { return RESPlist }
func (Set) Type() RESPtype       { return RESPset }
func (ZSet) Type() RESPtype      { return RESPzset }
func (Hash) Type() RESPtype      { return RESPhash }
func (Stream) Type() RESPtype    { return RESPstream }
func (VectorSet) Type() RESPtype { return RESPvectorset }

var Map = make(map[string]RedisValue)
var mapMutex sync.Mutex //don't do RWLock for BLPOP

func WriteToMap(key string, value RedisValue) {
	mapMutex.Lock()
	defer mapMutex.Unlock()
	Map[key] = value
}

func ReadFromMap(key string) (RedisValue, bool) {
	mapMutex.Lock()
	defer mapMutex.Unlock()
	val, ok := Map[key]
	return val, ok
}
