package main

import (
	"fmt"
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

func RESP_Parser(input string, pos *int) (output []any, err error) {
	if input[*pos] != '*' {
		return nil, fmt.Errorf("Invalid RESP array")
	}

	*pos++
	size := getNumFromString(input, pos)
	if size < 0 {
		return nil, nil //nil array
	}
	output = make([]any, size)

	array_pos := 0
	for *pos < len(input) && array_pos < size {
		switch input[*pos] {
		case '\r':
			*pos++
			continue
		case '\n':
			*pos++
			continue

		case '*':
			value, err := RESP_Parser(input, pos)
			if err != nil {
				return nil, err
			}
			output[array_pos] = value
			array_pos++
			break
		case '$':
			value, err := BulkStringParser(input, pos)
			if err != nil {
				return nil, err
			}
			output[array_pos] = value
			array_pos++
			break
		case ':':
			value, err := RESPintParser(input, pos)
			if err != nil {
				return nil, err
			}
			output[array_pos] = value
			array_pos++
			break

		case '#':
			value, err := RESPboolParser(input, pos)
			if err != nil {
				return nil, err
			}
			output[array_pos] = value
			array_pos++
			break

		// case ',':
		// 	value, err := RESPdoubleParser(input, pos)
		// 	if err != nil {
		// 		return nil, err
		// 	}
		// 	output[array_pos] = value
		// 	array_pos++
		// 	break

		default:
			return nil, fmt.Errorf("Unknown character")
		}
	}

	return output, nil
}

func BulkStringParser(input string, pos *int) (output string, err error) {
	*pos++ //skip type identifying character

	size := getNumFromString(input, pos)
	*pos += 2 //skip \r\n

	output = input[*pos : *pos+size]
	*pos += size

	return output, nil
}

func RESPintParser(input string, pos *int) (output int, err error) {
	*pos++
	output = getNumFromString(input, pos)

	return output, nil
}

func RESPboolParser(input string, pos *int) (output bool, err error) {
	*pos++
	switch input[*pos] {
	case 't':
		output = true
		break

	case 'f':
		output = false
		break

	default:
		return false, fmt.Errorf("Invalid RESP boolean character")
	}

	return output, nil
}

// func RESPdoubleParser(input string, pos *int) (output float64, err error) {
// 	*pos++
// 	sign := 1
// 	if input[*pos] == '+' || input[*pos] == '-' {
// 		if input[*pos] == '-' {
// 			sign = -1
// 		}
// 	}

// 	start := *pos
// 	for *pos < len(input) && input[*pos] >= '0' && input[*pos] <= '9' {
// 		*pos++
// 	}
// 	integral, err := strconv.Atoi(input[start:*pos])
// 	if err != nil {
// 		return 0, err
// 	}

// 	var fractional int
// 	if input[*pos] == '.' {
// 		*pos++
// 		start = *pos
// 		for *pos < len(input) && input[*pos] >= '0' && input[*pos] <= '9' {
// 			*pos++
// 		}
// 		fractional, err := strconv.Atoi(input[start:*pos])
// 	}

// 	return output, nil
// }

// func RESPbigParser(input string, pos *int) (output int64, err error) {

// 	return output, nil
// }

// func RESPbigParser(input string, pos *int) (output int64, err error) {

// 	return output, nil
// }
