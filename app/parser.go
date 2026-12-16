package main

import (
	"fmt"
	"strconv"
)

const NULLBULKSTRING = "$-1\r\n"
const NULLRESPARRAY = "*-1\r\n"

func EncodeBulkString(input string) []byte {
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(input), input))
}

func EncodeSimpleString(input string) []byte {
	return []byte(fmt.Sprintf("+%s\r\n", input))
}

func EncodeRESPint(input int64) []byte { //specifically does 64 bit ints
	var sign rune
	if input < 0 {
		sign = '-'
	} else {
		sign = '+'
	}

	return []byte(fmt.Sprintf(":%c%d\r\n", sign, input))
}

func EncodeRESParray(input []any) []byte {
	output := []byte(fmt.Sprintf("*%d\r\n", len(input)))

	for i := 0; i < len(input); i++ {
		var appendValue []byte
		switch value := input[i].(type) {
		case string:
			appendValue = EncodeBulkString(value)
			break

		case int:
			appendValue = EncodeRESPint(int64(value))
			break

		case []any:
			for i, v := range value {
				fmt.Printf("Encoding %d %v\n", i, v)
			}
			appendValue = EncodeRESParray(value)
			break

		default:
			appendValue = []byte(NULLBULKSTRING)
			break
		}

		output = append(output, appendValue...)
	}

	return output
}

func EncodeSimpleError(input string) []byte {
	return []byte(fmt.Sprintf("-%s\r\n", input))
}

// I only saw now that input will always be array of bulk strings
func RESP_Parser(input string) (output []string, err error) {
	if input[0] != '*' {
		return nil, fmt.Errorf("Invalid RESP array")
	}

	pos := 1
	for pos < len(input) && input[pos] >= '0' && input[pos] <= '9' {
		pos++
	}

	size, err := strconv.Atoi(input[1:pos])
	if err != nil {
		return nil, err
	}
	output = make([]string, size)

	arrayPos := 0
	for i := pos; i < len(input) && arrayPos < size; i++ {
		switch input[i] {
		case '\r':
			continue
		case '\n':
			continue

		case '$':
			i++
			start := i
			for i < len(input) && input[i] >= '0' && input[i] <= '9' {
				i++
			}
			stringSize, err := strconv.Atoi(input[start:i])
			if err != nil {
				return nil, fmt.Errorf("Parser unable to decode String size")
			}
			i += 2 //skip \r\n

			output[arrayPos] = input[i : i+stringSize]
			i += stringSize
			arrayPos++

		default:
			fmt.Printf("Unknown Character: %c\n", input[i])
			return nil, fmt.Errorf("Unknown Character")
		}

	}
	return output, nil

}
