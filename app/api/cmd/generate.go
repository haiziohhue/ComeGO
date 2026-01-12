package cmd

import (
	"ComeGO/pkg/provider"
)

var generateCfg = provider.Config{
	AppRoot: "./app/api",
	ExcludeDirs: []string{
		"./app/api/internal/anno",
		"gen",
		"docs",
		"wire",
	},
	AnnoFullPackage: "ComeGO/pkg/anno",
	WirePackage:     "github.com/google/wire",
}

func GenerateProv() {
	provider.Generate(generateCfg)
}
