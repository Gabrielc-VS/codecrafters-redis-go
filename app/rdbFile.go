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
