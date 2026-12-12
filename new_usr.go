package main

import (
	"encoding/base64"
	"errors"
)

type usr struct {
	name string
	pass string
	salt string
	// the pass in the struct should already be encrypted
}

var usrs = make(map[string]usr)

func new_usr(name, usrpass string) error {
	// usrpass should already be encrypted before entering this function
	if _, ok := usrs[name]; ok {
		return errors.New("User already exists")
	}
	salt, err := makeSalt(16)
	if err != nil {
		return err
	}
	user := usr{
		name: name,
		pass: usrpass,
		salt: base64.StdEncoding.EncodeToString(salt),
	}
	usrs[name] = user
	return nil
}
