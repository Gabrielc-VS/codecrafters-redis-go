package main

import "encoding/base64"

const EmptyRDB string = "UkVESVMwMDEx+glyZWRpcy12ZXIFNy4yLjD6CnJlZGlzLWJpdHPAQPoFY3RpbWXCbQi8ZfoIdXNlZC1tZW3CsMQQAPoIYW9mLWJhc2XAAP/wbjv+wP9aog=="

func readRDB() ([]byte, error) {
	binary, err := base64.StdEncoding.DecodeString(EmptyRDB)
	if err != nil {
		return nil, err
	}

	return binary, nil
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
