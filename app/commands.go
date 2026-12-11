package main

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"
)

// might have to make byte

type pairMapValue struct {
	value     string
	startTime *time.Time
	expire    *int64 // long
}

var pairMap = make(map[string]pairMapValue)
var listMap = make(map[string][]string) //I think only strings

func HandleCommand(conn net.Conn, array []any) error {
	command, ok := array[0].(string)
	if !ok {
		return fmt.Errorf("First argument must be a string")
	}

	var err error
	switch command {
	case "PING":
		err = ping(conn, array)
		if err != nil {
			return fmt.Errorf("Error PING-ing: ", err.Error())
		}
		break

	case "ECHO":
		err = echo(conn, array)
		if err != nil {
			return fmt.Errorf("Error ECHO-ing: ", err.Error())
		}
		break

	case "SET":
		err = set(conn, array)
		if err != nil {
			return fmt.Errorf("Error SET-ing: ", err.Error())
		}
		break

	case "GET":
		err = get(conn, array)
		if err != nil {
			return fmt.Errorf("Error GET-ing: ", err.Error())
		}
		break

	case "RPUSH":
		err = rpush(conn, array)
		if err != nil {
			return fmt.Errorf("Error RPUSH-ing: ", err.Error())
		}
		break

	case "LPUSH":
		err = lpush(conn, array)
		if err != nil {
			return fmt.Errorf("Error LPUSH-ing: ", err.Error())
		}
		break

	case "LRANGE":
		err = lrange(conn, array)
		if err != nil {
			return fmt.Errorf("Error LRANGE-ing: ", err.Error())
		}
		break

	case "LLEN":
		err = llen(conn, array)
		if err != nil {
			return fmt.Errorf("Error LLEN-ing: ", err.Error())
		}
		break

	case "LPOP":
		err = lpop(conn, array)
		if err != nil {
			return fmt.Errorf("Error LPOP-ing: ", err.Error())
		}
		break

	case "BLPOP":
		err = blpop(conn, array)
		if err != nil {
			return fmt.Errorf("Error BLPOP-ing: ", err.Error())
		}
		break

	default:
		return fmt.Errorf("Unknown command")
	}

	return nil
}

func ping(conn net.Conn, array []any) error {
	_, err := conn.Write(SimpleString("PONG"))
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

	_, err := conn.Write(BulkString(word))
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

	value := pairMapValue{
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
			expire = int64(getNumFromString(expire_string, &pos)) //milliseconds to time
		} else if expireOption != "EX" {
			expire = int64(getNumFromString(expire_string, &pos)) //seconds to time
		} else {
			return fmt.Errorf("Invalid expire Option, must be 'PX' or 'EX'")
		}

		value.expire = &expire
		fmt.Printf("Start time: %d\n", now.UnixMilli())
		fmt.Printf("expire milliseconds: %d\n", expire)
	}

	pairMap[key] = value

	_, err := conn.Write(SimpleString("OK"))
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

	value, ok := pairMap[key]
	if !ok { //couldn't find key
		_, err := conn.Write([]byte(NULLBULKSTRING))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	if value.startTime != nil && value.expire != nil {
		fmt.Printf("now: %d\n", now.UnixMilli())
		expireTime := (*value.startTime).Add(time.Duration(*value.expire) * time.Millisecond)
		fmt.Printf("expire_time : %d\n", expireTime.UnixMilli())
		if !now.Before(expireTime) {
			_, err := conn.Write([]byte(NULLBULKSTRING))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
			return nil
		}
	}

	_, err := conn.Write(BulkString(value.value))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func rpush(conn net.Conn, array []any) error {
	if len(array) < 3 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	stringArray := make([]string, 0)
	for i := 2; i < len(array); i++ {
		valueString, ok := array[i].(string)
		if !ok {
			return fmt.Errorf("Invalid argument type at pos %d, must be string", i)
		}

		stringArray = append(stringArray, valueString)
	}

	value, ok := listMap[key]
	if !ok {
		listMap[key] = stringArray
	} else {
		listMap[key] = append(value, stringArray...)
	}

	_, err := conn.Write(RESPint(int64(len(listMap[key]))))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lpush(conn net.Conn, array []any) error {
	if len(array) < 3 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	stringArray := make([]string, 0)
	for i := len(array) - 1; i >= 2; i-- { //lpush inserts in reverse order
		valueString, ok := array[i].(string)
		if !ok {
			return fmt.Errorf("Invalid argument type at pos %d, must be string", i)
		}

		stringArray = append(stringArray, valueString)
	}

	value, ok := listMap[key]
	if !ok {
		listMap[key] = stringArray
	} else {
		listMap[key] = append(stringArray, value...)
	}

	for i := 0; i < len(listMap[key]); i++ {
		fmt.Printf("list: %v\n", listMap[key][i])
	}

	_, err := conn.Write(RESPint(int64(len(listMap[key]))))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lrange(conn net.Conn, array []any) error {
	if len(array) != 4 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	startString, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 3rd argument type, must be string")
	}

	stopString, ok := array[3].(string)
	if !ok {
		return fmt.Errorf("Invalid 4th argument type, must be string")
	}

	list, ok := listMap[key] //if no list exist then returns 0 value of type

	pos := 0
	start := getNumFromString(startString, &pos)
	pos = 0
	stop := min(getNumFromString(stopString, &pos), len(list)-1)

	if start < 0 {
		start = max(start+len(list), 0)
	}

	if stop < 0 {
		stop = max(stop+len(list), 0)
	}

	fmt.Printf("start: %d\n", start)
	fmt.Printf("stop: %d\n", stop)
	if ok {

		if start >= len(list) || start > stop {
			list = []string{} //make empty
		} else {
			list = list[start : stop+1]
		}
	}

	anyArray := make([]any, len(list))
	for i, s := range list {
		anyArray[i] = s
	}

	_, err := conn.Write(RESParray(anyArray))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func llen(conn net.Conn, array []any) error {
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	list, ok := listMap[key]
	length := 0
	if ok {
		length = len(list)
	}

	_, err := conn.Write(RESPint(int64(length)))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func lpop(conn net.Conn, array []any) error {
	if len(array) != 2 && len(array) != 3 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	list, ok := listMap[key]

	if len(array) == 3 {
		if !ok || len(list) == 0 {
			_, err := conn.Write([]byte(NULLRESPARRAY))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
		}

		numPopsString, ok := array[2].(string)
		if !ok {
			return fmt.Errorf("Invalid 3rd argument type, must be string")
		}

		pos := 0
		numPops := getNumFromString(numPopsString, &pos)

		// fmt.Printf("numpops: %d\n", numPops)
		numPops = min(numPops, len(list))
		valueArray := make([]any, numPops)

		for i := 0; i < numPops; i++ {
			valueArray[i] = list[i]
		}

		listMap[key] = slices.Delete(list, 0, numPops)

		_, err := conn.Write(RESParray(valueArray))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}

		return nil
	}

	value := NULLBULKSTRING
	if ok && len(list) > 0 {
		value = list[0]
		listMap[key] = slices.Delete(list, 0, 1)
	}

	_, err := conn.Write(BulkString(value))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}

func blpop(conn net.Conn, array []any) error {
	start := time.Now()
	if len(array) != 2 && len(array) != 3 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	timeoutString, ok := array[2].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	timeoutSeconds, err := strconv.ParseFloat(timeoutString, 64)
	if err != nil {
		return err
	}
	expireTime := start.Add(time.Duration(timeoutSeconds * float64(time.Second)))
	for !time.Now().After(expireTime) || timeoutSeconds == 0 {
		if len(listMap[key]) != 0 {
			value := listMap[key][0]
			listMap[key] = slices.Delete(listMap[key], 0, 1)

			_, err := conn.Write(RESParray([]any{key, value}))
			if err != nil {
				return fmt.Errorf("Error Writing to client: ", err.Error())
			}
		}
	}

	_, err = conn.Write([]byte(NULLRESPARRAY))
	if err != nil {
		return fmt.Errorf("Error Writing to client: ", err.Error())
	}

	return nil
}
