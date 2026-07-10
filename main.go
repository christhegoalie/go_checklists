package main

import (
	"fmt"

	"github.com/christhegoalie/go_checklists/db"
)

func main() {
	db := db.Sample()
	db.AddList("Test1")
	db.AddList("Test2")

	fmt.Println("List check, should be Test1, Test2")
	db.GetLists()
	db.DeleteList("Test2")

	fmt.Println("List check, should be Test1")
	db.GetLists()
	db.DeleteList("Test1")

	fmt.Println("List check, should be empty")
	db.GetLists()
}
