package main

import (
	"bufio"
	"fmt"
	"strconv"
)

const NULLBULKSTRING = "$-1\r\n"
const NULLRESPARRAY = "*-1\r\n"

func EncodeBulkString(input string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(input), input)
}

func EncodeSimpleString(input string) string {
	return fmt.Sprintf("+%s\r\n", input)
}

func EncodeRESPint(input int64) string { //specifically does 64 bit ints
	var sign rune
	if input < 0 {
		sign = '-'
	} else {
		sign = '+'
	}

	return fmt.Sprintf(":%c%d\r\n", sign, input)
}

func EncodeRESParray(input []any) string {
	output := fmt.Sprintf("*%d\r\n", len(input))

	for i := 0; i < len(input); i++ {
		switch value := input[i].(type) {
		case string:
			output += EncodeBulkString(value)

		case int:
			output += EncodeRESPint(int64(value))

		case int64:
			output += EncodeRESPint(int64(value))

		case uint64:
			output += EncodeRESPint(int64(value))

		case []any:
			output += EncodeRESParray(value)

		case String:
			output += EncodeBulkString(value.value)

		default:
			output += NULLBULKSTRING
		}
	}

	return output
}

func EncodeSimpleError(input string) string {
	return fmt.Sprintf("-%s\r\n", input)
}

func Parser(reader *bufio.Reader) (args []string, err error) {

	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if line[0] != '*' {
		return nil, fmt.Errorf("Invalid RESP array")
	}

	size, err := strconv.Atoi(line[1 : len(line)-2]) // skip prefix and \r\n
	if err != nil {
		return nil, err
	}

	args = make([]string, 0)
	for i := 0; i < size; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if line[0] != '$' {
			return nil, fmt.Errorf("Invalid RESP array value")
		}

		size, err := strconv.Atoi(line[1 : len(line)-2]) // skip prefix and \r\n
		if err != nil {
			return nil, err
		}

		line, err = reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if size != len(line)-2 {
			return nil, fmt.Errorf("Invalid RESP size and actual size")
		}

		args = append(args, line[:len(line)-2])
	}

	return args, nil
}
