package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"os"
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
	user.pass = user.salt + usrpass
	passbytes := sha256.Sum256([]byte(user.pass))
	user.pass = hex.EncodeToString(passbytes[:])
	userArr := [][]string{{user.name, user.pass, user.salt}}
	file, errthing := os.OpenFile("users.csv", os.O_RDWR, 0644)
	if errthing != nil {
		return errthing
	}
	writer := csv.NewWriter(file)
	errorthing := writer.WriteAll(userArr)
	if errorthing != nil {
		return errorthing
	}
	usrs[name] = user
	return nil
}

func update_users() error {
	var file, err = os.Open("users.csv")
	if err != nil {
		return err
	}
	usrs = make(map[string]usr)
	reader := csv.NewReader(file)
	updated_usrs, err1 := reader.ReadAll()
	if err1 != nil {
		return err1
	}
	for _, single_usr := range updated_usrs {
		usrs[single_usr[0]] = usr{
			name: single_usr[0],
			pass: single_usr[1],
			salt: single_usr[2],
		}
	}
	return nil
}
