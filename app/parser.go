package main

import (
	"fmt"
)

const NULLBULKSTRING = "$-1\r\n"
const NULLRESPARRAY = "*-1\r\n"

func BulkString(input string) []byte {
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(input), input))
}

func SimpleString(input string) []byte {
	return []byte(fmt.Sprintf("+%s\r\n", input))
}

func RESPint(input int64) []byte { //specifically does 64 bit ints
	var sign rune
	if input < 0 {
		sign = '-'
	} else {
		sign = '+'
	}

	return []byte(fmt.Sprintf(":%c%d\r\n", sign, input))
}

func RESParray(input []any) []byte {
	output := []byte(fmt.Sprintf("*%d\r\n", len(input)))

	for i := 0; i < len(input); i++ {
		var appendValue []byte
		switch value := input[i].(type) {
		case string:
			appendValue = BulkString(value)
			break

		case int:
			appendValue = RESPint(int64(value))
			break

		default:
			appendValue = []byte(NULLBULKSTRING)
			break
		}

		output = append(output, appendValue...)
	}

	return output
}

func getNumFromString(input string, pos *int) int {
	num := 0
	sign := 1
	for *pos < len(input) && input[*pos] != '\r' && input[*pos] != '\n' {
		if input[*pos] == '-' || input[*pos] == '+' {
			if input[*pos] == '-' {
				sign = -1
			}
			*pos++
		}
		num *= 10
		num += int(input[*pos] - '0')
		(*pos)++
	}

	return sign * num
}

func RESP_Parser(input string, pos *int) (output []any, ok bool) {
	if input[*pos] != '*' {
		fmt.Println("Parser, Invalid RESP array")
		return nil, false
	}

	*pos++
	size := getNumFromString(input, pos)
	// fmt.Printf("array size: %d\n", size)
	output = make([]any, size)

	array_pos := 0
	for *pos < len(input) && array_pos < size {
		// fmt.Printf("POS: %d\n", *pos)
		// fmt.Printf("current character: %c\n", input[*pos])
		switch input[*pos] {
		case '\r':
			*pos++
			continue
		case '\n':
			*pos++
			continue

		case '*':
			nested_array, ok := RESP_Parser(input, pos)
			if !ok {
				fmt.Println("Parser, nested array parsing error")
				return nil, false
			}
			output[array_pos] = nested_array
			array_pos++
			break
		case '$':
			bulkString, ok := BulkStringParser(input, pos)
			if !ok {
				fmt.Println("Parser, bulk string parsing error")
				return nil, false
			}
			output[array_pos] = bulkString
			array_pos++
			break

		default:
			fmt.Println("Parser, Unknown character")
			*pos++
			break
		}
	}

	return output, true
}

func BulkStringParser(input string, pos *int) (output string, ok bool) {
	if input[*pos] != '$' {
		fmt.Println("Parser, Invalid bulk string")
		return "", false
	}

	*pos++
	size := getNumFromString(input, pos)
	*pos += 2
	output = input[*pos : *pos+size]
	*pos += size

	return output, true
}
