package main

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	lzf "github.com/zhuyie/golzf"
)

type RDBFile struct {
	header        string
	metadata      map[string]string
	databaseMutex sync.Mutex
	database      map[string]RedisValue
}

type rdbParser struct {
	reader *bufio.Reader
}

const EmptyRDB string = "UkVESVMwMDEx+glyZWRpcy12ZXIFNy4yLjD6CnJlZGlzLWJpdHPAQPoFY3RpbWXCbQi8ZfoIdXNlZC1tZW3CsMQQAPoIYW9mLWJhc2XAAP/wbjv+wP9aog=="
const RBDHeader string = ""

func readRDB() ([]byte, error) {
	binary, err := base64.StdEncoding.DecodeString(EmptyRDB)
	if err != nil {
		return nil, err
	}

	return binary, nil
}

func parseRDB(path string) (*RDBFile, error) {
	file, err := os.Open(path)
	rdb := &RDBFile{
		metadata: make(map[string]string),
		database: make(map[string]RedisValue),
	}

	if err != nil {
		return rdb, nil
	}

	parser := &rdbParser{reader: bufio.NewReader(file)}
	parseHeader(rdb, parser)

	for {
		opcode, err := parser.reader.ReadByte()
		if err != nil {
			break
		}
		switch opcode {
		case 0xFA:
			if err := parseMetaData(rdb, parser); err != nil {
				return rdb, err
			}
		case 0xFE:
			if err := parseDatabase(rdb, parser); err != nil {
				return rdb, err
			}
		case 0xFF:
			//not sure what to do with checksum
			return rdb, nil
		default:
			return nil, fmt.Errorf("Unknown opcode")
		}
	}

	return rdb, nil

}

func parseHeader(rdb *RDBFile, parser *rdbParser) error {
	var header [9]byte
	if _, err := io.ReadFull(parser.reader, header[:]); err != nil {
		return nil
	}

	if string(header[:]) != "REDIS0011" {
		return fmt.Errorf("Invalid RDB header")
	}

	rdb.header = string(header[:])
	return nil
}

func parseMetaData(rdb *RDBFile, parser *rdbParser) error {

	key, err := parser.readString()
	if err != nil {
		return err
	}
	value, err := parser.readString()
	if err != nil {
		return err
	}

	rdb.metadata[string(key)] = string(value)
	return nil
}

func (p *rdbParser) readLength() (int, error) {
	first, err := p.reader.ReadByte()
	if err != nil {
		return 0, err
	}

	switch first >> 6 {
	case 0b00:
		return int(first & 0x3f), nil
	case 0b01:
		second, err := p.reader.ReadByte()
		if err != nil {
			return 0, err
		}

		return int(((first & 0x3f) << 8) | second), nil
	case 0b10:
		var buffer [4]byte
		if n, err := io.ReadFull(p.reader, buffer[:]); err != nil || n != 4 {
			return 0, fmt.Errorf("Invalid length encoding")
		}

		return int(binary.BigEndian.Uint32(buffer[:])), nil
	}

	return 0, fmt.Errorf("Unknown length encoding")
}

func (p *rdbParser) readString() ([]byte, error) {

	first, err := p.reader.Peek(1)
	if err != nil {
		return nil, err
	}
	if first[0]>>6 == 0b11 {
		p.reader.ReadByte() //actually read the byte
		switch int(first[0] & 0x3f) {
		case 0:
			value, err := p.reader.ReadByte()
			if err != nil {
				return nil, err
			}

			return []byte{value}, nil
		case 1:
			var buffer [2]byte
			if _, err := io.ReadFull(p.reader, buffer[:]); err != nil {
				return nil, err
			}

			return buffer[:], nil
		case 2:
			var buffer [4]byte
			if _, err := io.ReadFull(p.reader, buffer[:]); err != nil {
				return nil, err
			}

			return buffer[:], nil
		case 3:
			clen, err := p.readLength()
			if err != nil {
				return nil, err
			}

			ulen, err := p.readLength()
			if err != nil {
				return nil, err
			}

			cbytes := make([]byte, clen)
			decompress := make([]byte, ulen)
			if _, err := io.ReadFull(p.reader, cbytes); err != nil {
				return nil, err
			}
			if _, err := lzf.Decompress(cbytes, decompress); err != nil {
				return nil, err
			}
			return decompress, nil

		}
		return nil, fmt.Errorf("Unknown length encoding")
	}

	length, err := p.readLength()
	if err != nil {
		return nil, err
	}

	buffer := make([]byte, length)
	if n, err := io.ReadFull(p.reader, buffer); err != nil || n != length {
		return nil, fmt.Errorf("Unable to read string")
	}
	return buffer, nil
}

func parseDatabase(rdb *RDBFile, parser *rdbParser) error {
	parser.reader.ReadByte() // ignore index for now
	if value, err := parser.reader.ReadByte(); err != nil || value != 0xFB {
		return fmt.Errorf("Invalid Database section format")
	}

	size, err := parser.readLength()
	if err != nil {
		return err
	}
	rdb.database = make(map[string]RedisValue, int(size))

	if _, err := parser.reader.ReadByte(); err != nil {
		return fmt.Errorf("Invalid Database section format")
	}

	for range size {
		if err := parseEntry(rdb, parser); err != nil {
			return err
		}
	}

	return nil
}

func parseEntry(rdb *RDBFile, parser *rdbParser) error {
	flag, err := parser.reader.ReadByte()
	if err != nil {
		return err
	}

	var expire *time.Time = nil
	switch flag { //determine expiry
	case 0xFC:
		var buffer [8]byte
		if _, err := io.ReadFull(parser.reader, buffer[:]); err != nil {
			return err
		}

		ms := binary.LittleEndian.Uint64(buffer[:])
		expire = new(time.UnixMilli(int64(ms)))

		flag, err = parser.reader.ReadByte()
		if err != nil {
			return nil
		}

	case 0xFD:
		var buffer [4]byte
		if _, err := io.ReadFull(parser.reader, buffer[:]); err != nil {
			return err
		}

		sec := binary.LittleEndian.Uint64(buffer[:])
		expire = new(time.Unix(int64(sec), 0))

		flag, err = parser.reader.ReadByte()
		if err != nil {
			return nil
		}
	}

	switch flag { //typecheck
	case 0x00:
		key, err := parser.readString()
		if err != nil {
			return err
		}
		value, err := parser.readString()
		if err != nil {
			return err
		}

		fmt.Println("Database: ", string(key), string(value))
		rdb.database[string(key)] = String{string(value), expire}
		return nil
	}

	return fmt.Errorf("Unknown type flag")

}

func configGet(args []string) string {
	if len(args) != 3 {
		return ErrNumArgs
	}
	if args[1] != "GET" {
		return ErrArgFormat
	}

	switch args[2] {
	case "dir":
		return EncodeRESParray([]any{"dir", config.dir})
	case "dbfilename":
		return EncodeRESParray([]any{"dbfilename", config.dbfilename})
	}

	return ErrArgFormat
}

func keys(args []string) string {
	if len(args) != 2 {
		return ErrNumArgs
	}

	if args[1] == "*" {
		keys := make([]any, 0, len(serverRDBFile.database))
		for key := range serverRDBFile.database {
			keys = append(keys, key)
		}

		return EncodeRESParray(keys)
	}

	return ErrArgFormat

}
