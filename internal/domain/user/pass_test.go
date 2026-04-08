package user

import (
	"testing"
)

func TestMd5Password(t *testing.T) {
	t.Log(Md5Password("123456"))
}
