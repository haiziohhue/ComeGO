package def

import (
	"path/filepath"
)

var StaticDir string
var RootDir string

// 静态目录位置
func init() {
	RootDir, err := filepath.Abs(".")
	if err != nil {
		panic(err)
	}
	StaticDir = filepath.Join(RootDir, "static")
}
