package main

import (
	"fmt"

	"github.com/christhegoalie/go_checklists/db"
	"github.com/christhegoalie/go_checklists/web"
)

func main() {
	fmt.Println("Starting checklists")
	database := db.Sample()
	//database.WriteList(get_list())
	server := web.NewServer(database)
	fmt.Println("Server initialized, starting listeners")

	if err := server.Start(":8080"); err != nil {
		panic(err)
	}

}
