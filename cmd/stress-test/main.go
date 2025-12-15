package main

import (
	"github.com/ethernitychain/stress-test/pkg/cli"
)

func main() {
	mainCmd := cli.NewMainCmd()

	if err := mainCmd.Execute(); err != nil {
		panic(err)
	}
}
