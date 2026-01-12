//go:generate swag fmt
//go:generate swag init -o ./internal/docs -d . --parseDependency --parseInternal -q

package main

import (
	"ComeGO/app/api/cmd"
)

// @title			api API
// @version		0.1
// @description	api API
// @host			localhost:8080
// @auth			Bearer
// @BasePath		/
func main() {
	cmd.Execute()
}
