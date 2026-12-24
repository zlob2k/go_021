package main

// cmd

import (
	"log"

<<<<<<< HEAD
	app "example.com/zlob2k/go_021/internal/app"
=======
	app "github.com/zlob2k/go_021/internal/app"
>>>>>>> 61fd084 (commit. all files, Renormalize LF)
)

func main() {
	context := app.NewContext()
	err := context.WebServer().Start()
	if err != nil {
		log.Fatalf("\nError starting server %s \n%v", context.ServerAddr, err)
	}

}
