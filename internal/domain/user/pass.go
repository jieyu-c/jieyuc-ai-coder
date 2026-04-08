package user

import (
	"crypto/md5"
	"fmt"
)

func Md5Password(password string) string {
	hs := md5.New()
	hs.Write([]byte(password))
	return fmt.Sprintf("%x", hs.Sum(nil))
}
