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
	var cmd gokit.String
	var args gokit.Array[string] = os.Args[1:]

	if next, ok := args.Shift(); ok {
		cmd = gokit.String(next)

		switch cmd {
		case "config":
			err = cli.Config.Run(args)

		case "admin":
			err = cli.Admin.Run(args)

		case "run":
			err = cli.App.Run(args)
		}
	}

	if err != nil {
		message := color.New(color.FgRed).Sprint(err)
		log.Fatalln(message)
	}
}
