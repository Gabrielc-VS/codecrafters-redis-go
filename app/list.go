package main

import (
	"slices"
	"strconv"
	"time"
)

func set(args []string) string {
	if len(args) != 3 && len(args) != 5 {
		return ErrNumArgs
	}
	key := args[1]

	value := String{
		value:     args[2],
		startTime: nil,
		expire:    nil,
	}

	if len(args) == 5 {
		now := time.Now()
		value.startTime = &now
		expireOption := args[3]

		expire, err := strconv.ParseInt(args[4], 10, 64)
		if err != nil {
			return ErrArgType
		}

		if expireOption == "PX" || expireOption == "EX" {
			if expireOption == "EX" {
				expire *= 1000
			}
		} else {
			return EncodeSimpleError("ERR expire option, must be 'PX' or 'EX'")
		}

		value.expire = &expire
	}

	WriteToMap(key, value)
	return EncodeSimpleString("OK")
}

func get(args []string) string {
	now := time.Now()
	if len(args) != 2 {
		return ErrNumArgs
	}

	key := args[1]

	mapValue, ok := ReadFromMap(key)
	if !ok { //couldn't find key
		return NULLBULKSTRING
	}

	value, ok := mapValue.(String)
	if !ok {
		return ErrMapType
	}

	if value.startTime != nil && value.expire != nil {
		expireTime := (*value.startTime).Add(time.Duration(*value.expire) * time.Millisecond)

		if !now.Before(expireTime) {
			return NULLBULKSTRING
		}
	}

	return EncodeBulkString(value.value)
}

func rpush(args []string) string {
	if len(args) < 3 {
		return ErrNumArgs
	}

	key := args[1]
	values := args[2:]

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

	return EncodeRESPint(int64(length))
}

func lpush(args []string) string {
	if len(args) < 3 {
		return ErrNumArgs
	}

	key := args[1]

	values := args[2:]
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

	return EncodeRESPint(int64(length))
}

func lrange(args []string) string {
	if len(args) != 4 {
		return ErrNumArgs
	}

	key := args[1]

	start, err := strconv.Atoi(args[2])
	if err != nil {
		return ErrArgType
	}
	stop, err := strconv.Atoi(args[3])
	if err != nil {
		return ErrArgType
	}

	mapValue, ok := ReadFromMap(key)
	if !ok { //empty args if no list found
		return EncodeRESParray([]any{})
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

	return EncodeRESParray(anyArray)
}

func llen(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	key := args[1]

	mapValue, _ := ReadFromMap(key) //want to return 0 value of redisValue
	list, _ := mapValue.(List)
	length := len(list) //can len(nil) = 0

	return EncodeRESPint(int64(length))
}

func lpop(args []string) string {
	if len(args) != 2 && len(args) != 3 {
		return ErrNumArgs
	}

	key := args[1]

	mapValue, ok := ReadFromMap(key)
	list, ok := mapValue.(List)

	if len(args) == 3 { //3 = args

		//this is specific to 3 args
		if !ok || len(list) == 0 {
			return NULLRESPARRAY
		}

		numPops, err := strconv.Atoi(args[2])
		if err != nil {
			return ErrArgType
		}

		numPops = min(numPops, len(list))
		valueArray := make([]any, numPops)

		for i := 0; i < numPops; i++ {
			valueArray[i] = list[i]
		}

		WriteToMap(key, slices.Delete(list, 0, numPops))
		return EncodeRESParray(valueArray)
	}

	if !ok || len(list) == 0 {
		return NULLBULKSTRING
	}

	value := list[0]
	WriteToMap(key, slices.Delete(list, 0, 1))
	return EncodeBulkString(value)
}

func blpop(args []string) string {
	start := time.Now()

	if len(args) != 2 && len(args) != 3 {
		return ErrNumArgs
	}

	key := args[1]

	timeoutSeconds, err := strconv.ParseFloat(args[2], 64)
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
			return EncodeRESParray([]any{key, value})
		}
	}

	return NULLRESPARRAY
}
