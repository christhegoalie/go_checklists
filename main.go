package main

import (
	"github.com/christhegoalie/go_checklists/db"
	"github.com/christhegoalie/go_checklists/web"
)

func main() {
	database := db.Sample()
	server := web.NewServer(database)

	if err := server.Start(":8080"); err != nil {
		panic(err)
	}

}
