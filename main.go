package main

import (
	"log"
	"os"

	"github.com/Gofity/gofity/cli"

	"github.com/Gofity/gokit"
	"github.com/fatih/color"
)

func main() {
	var err error
	var args gokit.Array[string] = os.Args[1:]

	cmd, ok := args.Shift()

	if !ok {
		return
	}

	switch cmd {
	case "config":
		err = cli.Config.Run(args)

	case "admin":
		err = cli.Admin.Run(args)

	case "start":
		err = cli.App.Run(args)
	}

	if err != nil {
		message := color.New(color.FgRed).Sprint(err)
		log.Fatalln(message)
	}
}
