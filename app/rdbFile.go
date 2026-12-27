package main

import "encoding/base64"

func readRDB() ([]byte, error) {
	binary, err := base64.StdEncoding.DecodeString(EmptyRDB)
	if err != nil {
		return nil, err
	}

	return binary, nil
}
