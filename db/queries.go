package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/christhegoalie/go_checklists/db/dto"
)

func (d *DB) GetListMetadata() ([]dto.List, error) {
	out := make([]dto.List, 0)
	rows, err := d.conn.Query("SELECT id, name FROM lists")
	if err != nil {
		return out, err
	}

	defer rows.Close()
	for rows.Next() {
		var list dto.List
		if err := rows.Scan(&list.ID, &list.Name); err != nil {
			return out, err
		}
		out = append(out, list)
	}
	return out, rows.Err()
}

func (d *DB) GetLists() ([]dto.List, error) {
	lists, err := d.GetListMetadata()
	if err != nil || len(lists) == 0 {
		return lists, err
	}

	rows, err := d.conn.Query("SELECT id, list_id, title, checked, sort_order FROM Items ORDER BY list_id, sort_order")
	if err != nil {
		return lists, err
	}

	currentIndex := 0
	defer rows.Close()
	for rows.Next() {
		var item dto.Item
		var checked int
		if err := rows.Scan(&item.ID, &item.ListID, &item.Title, &checked, &item.SortOrder); err != nil {
			return lists, err
		}
		item.Checked = checked != 0

		if lists[currentIndex].ID != item.ListID {
			currentIndex = -1
			for i, l := range lists {
				if l.ID == item.ListID {
					currentIndex = i
					break
				}
			}
			if currentIndex < 0 {
				return lists, fmt.Errorf("List not found for item %s", item.Title)
			}
		}
		lists[currentIndex].Items = append(lists[currentIndex].Items, item)
	}
	return lists, rows.Err()
}

func (d *DB) ListById(id int) (dto.List, error) {
	row := d.conn.QueryRow("SELECT id, name FROM lists WHERE id = ?", id)
	return ListFromQueryRow(d, row)
}

func ListFromQueryRow(d *DB, row *sql.Row) (dto.List, error) {
	var list dto.List
	err := row.Scan(&list.ID, &list.Name)
	if err != nil {
		return list, err
	}

	list.Items, err = d.ItemsByListId(list.ID)
	return list, err
}

func (d *DB) ItemsByListId(id int) ([]dto.Item, error) {
	rows, err := d.conn.Query("SELECT id, list_id, title, checked, sort_order FROM Items WHERE list_id = ? ORDER BY sort_order", id)
	out := []dto.Item{}
	if err != nil {
		return out, err
	}

	defer rows.Close()
	for rows.Next() {
		var item dto.Item
		var checked int
		if err := rows.Scan(&item.ID, &item.ListID, &item.Title, &checked, &item.SortOrder); err != nil {
			return out, err
		}
		item.Checked = checked != 0

		out = append(out, item)
	}
	return out, rows.Err()
}

func (d *DB) AddList(name string) error {
	now := time.Now()
	return d.QueryWithExpectedRows("AddList", 1, "INSERT INTO lists (name, created_at, updated_at) VALUES (?, ?, ?)", name, now, now)
}

func (d *DB) DeleteList(id int) error {
	t, err := d.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			t.Rollback()
		} else {
			err = t.Commit()
		}
	}()

	err = QueryWithExpectedRows(t, "DeleteList", 1, "DELETE FROM items WHERE listid = ?", id)
	if err != nil {
		return err
	}
	return QueryWithExpectedRows(t, "DeleteList", 1, "DELETE FROM lists WHERE id = ?", id)
}

func (d *DB) AddItemToList(title string, order int, listId int) (err error) {
	t, err := d.conn.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			t.Rollback()
		} else {
			err = t.Commit()
		}
	}()

	maxOrder, err := QueryInt(t, "SELECT MAX(sort_order) FROM ITEMS where list_id = ?", listId)
	if err != nil {
		return err
	}
	if order < 0 {
		order = 0
	}
	if order > maxOrder {
		if maxOrder <= 0 {
			order = 0
		} else {
			order = maxOrder
		}
	}

	now := time.Now()
	_, err = t.Exec("UPDATE items SET sort_order = sort_order + 1, updated_at = ? WHERE sort_order >= ? AND list_id = ?", now, order, listId)
	if err != nil {
		return err
	}

	err = QueryWithExpectedRows(t, "AddItemToList", 1, "INSERT INTO items (list_id, title, checked, sort_order, created_at, updated_at) VALUES (?, ?, 0, ?, ?, ?)", listId, title, order, now, now)
	return err
}

func (d *DB) RemoveItemFromList(id int, listId int) (err error) {
	t, err := d.conn.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			t.Rollback()
		} else {
			err = t.Commit()
		}
	}()

	order, err := QueryInt(t, "SELECT sort_order FROM ITEMS WHERE id = ? AND list_id = ?", id, listId)
	if err != nil {
		return err
	}

	_, err = t.Exec("UPDATE items SET sort_order = sort_order - 1, updated_at = ? WHERE sort_order > ? AND list_id = ?", time.Now(), order, listId)
	if err != nil {
		return err
	}
	_, err = t.Exec("DELETE FROM items WHERE id = ? AND list_id = ?", id, listId)
	if err != nil {
		return err
	}
	return err
}

func (d *DB) UpdateItemChecked(id int, checked bool) error {
	checked_val := 0
	if checked {
		checked_val = 1
	}

	return d.QueryWithExpectedRows("UpdateItemChecked", 1, "UPDATE items SET checked = ?, updated_at = ? where id = ?", checked_val, time.Now(), id)
}

func (d *DB) UpdateItemTitle(id int, title string) error {
	return d.QueryWithExpectedRows("UpdateItemTitle", 1, "UPDATE items SET title = ?, updated_at = ? where id = ?", title, time.Now(), id)
}

func (d *DB) RenameList(id int, name string) error {
	return d.QueryWithExpectedRows("RenameList", 1, "UPDATE lists SET name = ?, updated_at = ? WHERE id = ?", name, time.Now(), id)
}

func (d *DB) WriteList(list dto.List) error {
	err := d.AddList(list.Name)
	if err != nil {
		return err
	}
	listid, err := d.QueryInt("SELECT id FROM lists WHERE name = ? ORDER BY updated_at DESC", list.Name)
	if err != nil {
		return err
	}
	for _, item := range list.Items {
		err = d.AddItemToList(item.Title, len(list.Items)+1, listid)
		if err != nil {
			return err
		}
	}
	return nil
}
