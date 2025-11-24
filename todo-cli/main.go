package main

import (
	 "log"
	 "todo-cli/cmd/cli"
)

func main() {
	app := cli.NewApp()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
	
}