package main

import (
	"fmt"
	"net"
	"time"
)

// might have to make byte

type mapValue struct {
	value     string
	startTime *time.Time
	expire    *int64 // long
}

var globalMap = make(map[string]mapValue)

func ping(conn net.Conn, array []any) error {
	_, err := conn.Write([]byte("+PONG\r\n"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func echo(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	word, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	fmt.Printf("Word: %s\n", word)

	_, err := conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(word), word)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}
	return nil
}

func set(conn net.Conn, array []any) error {
	if len(array) != 3 && len(array) != 5 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	valueString, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	value := mapValue{
		value:     valueString,
		startTime: nil,
		expire:    nil,
	}

	if len(array) == 5 {
		now := time.Now()
		value.startTime = &now
		expireOption, ok := array[3].(string)
		if !ok {
			return fmt.Errorf("Invalid 3nd argument type, must be string")
		}

		expire_string, ok := array[4].(string)
		if !ok {
			return fmt.Errorf("Invalid 4nd argument type, must be string")
		}

		pos := 0
		var expire int64

		if expireOption == "PX" {
			expire = int64(getNumFromString(expire_string, &pos)) //miliseconds to time
		} else if expireOption != "EX" {
			expire = int64(getNumFromString(expire_string, &pos)) //seconds to time
		} else {
			return fmt.Errorf("Invalid expire Option, must be 'PX' or 'EX'")
		}

		value.expire = &expire
		fmt.Printf("Start time: %d\n", now.UnixMilli())
		fmt.Printf("expire miliseconds: %d\n", expire)
	}

	globalMap[key] = value

	_, err := conn.Write([]byte("+OK\r\n"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func get(conn net.Conn, array []any) error {
	now := time.Now()
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	value := globalMap[key]

	if value.startTime != nil && value.expire != nil {
		fmt.Printf("now: %d\n", now.UnixMilli())
		expireTime := (*value.startTime).Add(time.Duration(*value.expire) * time.Millisecond)
		fmt.Printf("expire_time : %d\n", expireTime.UnixMilli())
		if !now.Before(expireTime) {
			_, err := conn.Write([]byte("$-1\r\n"))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
			return nil
		}
	}

	_, err := conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value.value), value.value)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}
