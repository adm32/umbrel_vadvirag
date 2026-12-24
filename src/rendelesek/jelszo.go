// Vadvirág Rendelések – a személyzeti jelszó tárolása. A fájlban csak sózott, sokszor ismételt lenyomat van, így
// aki a beállításokat vagy egy mentést meglátja, a jelszót nem tudja meg belőle.
// Elfelejtett jelszó: a beallitasok.json-ban a jelszo_lenyomat helyére írj "jelszo": "új jelszó" sort, és indítsd újra.

package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const pwIter = 210_000

func pwKey(pw string, salt []byte, iter int) []byte {
	k, _ := pbkdf2.Key(sha256.New, pw, salt, iter, 32)
	return k
}

func (c *Config) setPassword(pw string) {
	salt := make([]byte, 16)
	rand.Read(salt)
	b64 := base64.RawStdEncoding.EncodeToString
	c.JelszoLenyomat = fmt.Sprintf("%d$%s$%s", pwIter, b64(salt), b64(pwKey(pw, salt, pwIter)))
	c.Jelszo = ""
}

func (c Config) goodPassword(pw string) bool {
	p := strings.Split(c.JelszoLenyomat, "$")
	if len(p) != 3 || pw == "" || len(pw) > 400 {
		return false
	}
	iter, err := strconv.Atoi(p[0])
	salt, err2 := base64.RawStdEncoding.DecodeString(p[1])
	want, err3 := base64.RawStdEncoding.DecodeString(p[2])
	if err != nil || err2 != nil || err3 != nil || iter < 1 || len(want) != 32 {
		return false
	}
	return subtle.ConstantTimeCompare(pwKey(pw, salt, iter), want) == 1
}

// hidePassword: ha a fájlban olvasható jelszó van (régi verzió, vagy kézzel beírták), lenyomat lesz belőle.
func (c *Config) hidePassword() bool {
	if c.Jelszo == "" {
		return false
	}
	c.setPassword(c.Jelszo)
	return true
}
