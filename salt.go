package main

import (
	"crypto/rand"
)

func makeSalt(length int) ([]byte, error) {
	salt := make([]byte, length)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return salt, nil
}

//use "base64.StdEncoding.EncodeToString(variable)"
