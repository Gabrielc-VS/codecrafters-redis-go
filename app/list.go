package main

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"
)

func set(conn net.Conn, array []string) error {
	if len(array) != 3 && len(array) != 5 {
		return ErrNumArgs
	}

	key := array[1]

	value := String{
		value:     array[2],
		startTime: nil,
		expire:    nil,
	}

	if len(array) == 5 {
		now := time.Now()
		value.startTime = &now
		expireOption := array[3]

		expire, err := strconv.ParseInt(array[4], 10, 64)
		if err != nil {
			return ErrArgType
		}

		if expireOption == "PX" || expireOption == "EX" {
			if expireOption == "EX" {
				expire *= 1000
			}
		} else {
			return fmt.Errorf("ERR expire option, must be 'PX' or 'EX'")
		}

		value.expire = &expire
	}

	WriteToMap(key, value)

	_, err := conn.Write(EncodeSimpleString("OK"))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func get(conn net.Conn, array []string) error {
	now := time.Now()
	if len(array) != 2 {
		return ErrNumArgs
	}

	key := array[1]

	mapValue, ok := ReadFromMap(key)
	if !ok { //couldn't find key
		_, err := conn.Write([]byte(NULLBULKSTRING))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}
	value, ok := mapValue.(String)
	if !ok {
		return ErrMapType
	}

	if value.startTime != nil && value.expire != nil {
		expireTime := (*value.startTime).Add(time.Duration(*value.expire) * time.Millisecond)

		if !now.Before(expireTime) {
			_, err := conn.Write([]byte(NULLBULKSTRING))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
			return nil
		}
	}

	_, err := conn.Write(EncodeBulkString(value.value))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func rpush(conn net.Conn, array []string) error {
	if len(array) < 3 {
		return ErrNumArgs
	}

	key := array[1]
	values := array[2:]

	mapValue, ok := ReadFromMap(key)
	length := 0
	if !ok { //key doesn't exist, create new list
		length = len(values)
		WriteToMap(key, List(values))
	} else {
		value, ok := mapValue.(List)
		if !ok { //key is not of correct type
			return ErrMapType
		}
		value = append(value, values...)
		length = len(value)
		WriteToMap(key, value)
	}

	_, err := conn.Write(EncodeRESPint(int64(length)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lpush(conn net.Conn, array []string) error {
	if len(array) < 3 {
		return ErrNumArgs
	}

	key := array[1]

	values := array[2:]
	slices.Reverse(values)

	mapValue, ok := ReadFromMap(key)
	length := 0
	if !ok {
		length = len(values)
		WriteToMap(key, List(values))
	} else {
		value, ok := mapValue.(List)
		if !ok {
			return ErrMapType
		}
		value = append(values, value...)
		length = len(value)
		WriteToMap(key, value)
	}

	_, err := conn.Write(EncodeRESPint(int64(length)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lrange(conn net.Conn, array []string) error {
	if len(array) != 4 {
		return ErrNumArgs
	}

	key := array[1]

	start, err := strconv.Atoi(array[2])
	if err != nil {
		return ErrArgType
	}
	stop, err := strconv.Atoi(array[3])
	if err != nil {
		return ErrArgType
	}

	mapValue, ok := ReadFromMap(key)
	if !ok { //empty array if no list found
		_, err := conn.Write(EncodeRESParray([]any{}))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	list, ok := mapValue.(List)
	if !ok {
		return ErrMapType
	}
	stop = min(stop, len(list)-1)

	//negative index handling
	if start < 0 {
		start = max(start+len(list), 0)
	}

	if stop < 0 {
		stop = max(stop+len(list), 0)
	}

	if start >= len(list) || start > stop {
		list = []string{} //make empty
	} else {
		list = list[start : stop+1]
	}

	anyArray := make([]any, len(list))
	for i, s := range list {
		anyArray[i] = s
	}

	_, err = conn.Write(EncodeRESParray(anyArray))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func llen(conn net.Conn, array []string) error {
	if len(array) != 2 {
		return ErrNumArgs
	}

	key := array[1]

	mapValue, _ := ReadFromMap(key) //want to return 0 value of redisValue
	list, _ := mapValue.(List)
	length := len(list) //can len(nil) = 0

	_, err := conn.Write(EncodeRESPint(int64(length)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lpop(conn net.Conn, array []string) error {
	if len(array) != 2 && len(array) != 3 {
		return ErrNumArgs
	}

	key := array[1]

	mapValue, ok := ReadFromMap(key)
	list, ok := mapValue.(List)

	if len(array) == 3 { //3 = array

		//this is specific to 3 args
		if !ok || len(list) == 0 {
			_, err := conn.Write([]byte(NULLRESPARRAY))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
		}

		numPops, err := strconv.Atoi(array[2])
		if err != nil {
			return ErrArgType
		}

		numPops = min(numPops, len(list))
		valueArray := make([]any, numPops)

		for i := 0; i < numPops; i++ {
			valueArray[i] = list[i]
		}

		WriteToMap(key, slices.Delete(list, 0, numPops))

		_, err = conn.Write(EncodeRESParray(valueArray))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}

		return nil
	}

	if !ok || len(list) == 0 {
		_, err := conn.Write([]byte(NULLBULKSTRING))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	value := list[0]
	WriteToMap(key, slices.Delete(list, 0, 1))

	_, err := conn.Write(EncodeBulkString(value))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func blpop(conn net.Conn, array []string) error {
	start := time.Now()

	if len(array) != 2 && len(array) != 3 {
		return ErrNumArgs
	}

	key := array[1]

	timeoutSeconds, err := strconv.ParseFloat(array[2], 64)
	if err != nil {
		return ErrArgType
	}

	expireTime := start.Add(time.Duration(timeoutSeconds * float64(time.Second)))

	for !time.Now().After(expireTime) || timeoutSeconds == 0 {
		mapValue, ok := ReadFromMap(key)
		list, ok := mapValue.(List)
		if ok && len(list) != 0 {
			value := list[0]
			WriteToMap(key, slices.Delete(list, 0, 1))

			_, err := conn.Write(EncodeRESParray([]any{key, value}))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
			return nil
		}
	}

	_, err = conn.Write([]byte(NULLRESPARRAY))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}
