package cmd

import (
	"ComeGO/pkg/utils"
	"fmt"
)

func EncryptPassword(password string) {
	fmt.Printf("%s -> %s\n", password, utils.Md5ByString(password))
}
