package db

import "fmt"

func (d *DB) GetLists() {
	rows, err := d.conn.Query("SELECT id, name FROM lists")
	if err != nil {
		panic(err)
	}

	defer rows.Close()
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			panic(err)
		}
		fmt.Println("LIST", id, name)
	}
}

func (d *DB) AddList(name string) {
	_, err := d.conn.Exec("INSERT INTO LISTS (name) VALUES (?)", name)
	if err != nil {
		panic(err)
	}
}

func (d *DB) DeleteList(name string) {
	_, err := d.conn.Exec("DELETE FROM lists WHERE name = ?", name)
	if err != nil {
		panic(err)
	}
}
