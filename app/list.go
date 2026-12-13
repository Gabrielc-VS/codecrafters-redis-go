package main

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"
)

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

	value := String{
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

		var expire int64
		var err error
		switch expireOption {
		case "PX":
			expire, err = strconv.ParseInt(expire_string, 10, 64) //milliseconds to time
			if err != nil {
				return err
			}
			break
		case "EX":
			expire, err = strconv.ParseInt(expire_string, 10, 64) //seconds to time
			if err != nil {
				return err
			}
			expire *= 1000
			break

		default:
			return fmt.Errorf("Invalid expire option, must be 'PX' or 'EX'")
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

func get(conn net.Conn, array []any) error {
	now := time.Now()
	if len(array) != 2 {
		return fmt.Errorf("Invalid No. arguments")
	}

	key, ok := array[1].(string)
	if !ok {
		return fmt.Errorf("Invalid 2nd argument type, must be string")
	}

	mapValue, ok := ReadFromMap(key)
	value, ok := mapValue.(String) //either couldn't find or invalid type, either way return NULL Bulk
	if !ok {                       //couldn't find key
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

	_, err := conn.Write(EncodeBulkString(value.value))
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

	mapValue, ok := ReadFromMap(key)
	length := 0
	if !ok { //key doesnt exist
		length = len(stringArray)
		WriteToMap(key, List(stringArray))
	} else {
		value, ok := mapValue.(List)
		if !ok { //key is not of correct type
			return fmt.Errorf("Cannot write to map key with invalid type")
		}
		value = append(value, stringArray...)
		length = len(value)
		WriteToMap(key, value)
	}

	_, err := conn.Write(EncodeRESPint(int64(length)))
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

	mapValue, ok := ReadFromMap(key)
	length := 0
	if !ok {
		length = len(stringArray)
		WriteToMap(key, List(stringArray))
	} else {
		value, ok := mapValue.(List)
		if !ok {
			return fmt.Errorf("Cannot write to map key with invalid type")
		}
		value = append(stringArray, value...)
		length = len(value)
		WriteToMap(key, value)
	}

	_, err := conn.Write(EncodeRESPint(int64(length)))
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

	mapValue, ok := ReadFromMap(key)
	if !ok {
		_, err := conn.Write(EncodeRESParray([]any{}))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}
	list, ok := mapValue.(List)
	if !ok {
		return fmt.Errorf("Cannot access map key with invalid type")
	}

	val, err := strconv.ParseInt(startString, 10, 64)
	if err != nil {
		return fmt.Errorf("Start argument is invalid number")
	}

	start := int(val)
	val, err = strconv.ParseInt(stopString, 10, 64)
	if err != nil {
		return fmt.Errorf("Stop argument is invalid number")
	}
	stop := int(val)
	stop = min(stop, len(list)-1)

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

	_, err = conn.Write(EncodeRESParray(anyArray))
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

	mapValue, ok := ReadFromMap(key)
	list, ok := mapValue.(List)
	length := len(list) //can len(nil) = 0

	_, err := conn.Write(EncodeRESPint(int64(length)))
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

	mapValue, ok := ReadFromMap(key)
	list, ok := mapValue.(List)

	if len(array) == 3 {

		//this is specific to 3 args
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

		numPops, err := strconv.Atoi(numPopsString)
		if err != nil {
			return fmt.Errorf("Number of pops must be a valid number")
		}

		// fmt.Printf("numpops: %d\n", numPops)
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

	value := NULLBULKSTRING
	if !ok || len(list) == 0 {
		_, err := conn.Write([]byte(NULLBULKSTRING))
		if err != nil {
			return fmt.Errorf("Error Writing to client: ", err.Error())
		}
		return nil
	}

	value = list[0]
	WriteToMap(key, slices.Delete(list, 0, 1))

	_, err := conn.Write(EncodeBulkString(value))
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
