package main

import "time"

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
type Stream struct{}
type VectorSet struct{}

func (String) Type() RESPtype    { return RESPstring }
func (List) Type() RESPtype      { return RESPlist }
func (Set) Type() RESPtype       { return RESPset }
func (ZSet) Type() RESPtype      { return RESPzset }
func (Hash) Type() RESPtype      { return RESPhash }
func (Stream) Type() RESPtype    { return RESPstream }
func (VectorSet) Type() RESPtype { return RESPvectorset }
