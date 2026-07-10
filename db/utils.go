package db

import (
	"database/sql"
	"errors"
	"fmt"
)

func (d *DB) QueryInt(qry string, args ...any) (int, error) {
	var out sql.NullInt32

	row := d.QueryRow(qry, args...)
	err := row.Scan(&out)
	if err != nil {
		return 0, err
	}
	if out.Valid {
		return int(out.Int32), err
	}
	return 0, err
}

func (d *DB) QueryString(qry string, args ...any) (string, error) {
	var out sql.NullString

	row := d.QueryRow(qry, args...)
	err := row.Scan(&out)
	if err != nil {
		return "", err
	}
	if out.Valid {
		return out.String, err
	} else {
		return "", errors.New("invalid string")
	}
}

func QueryInt(t *sql.Tx, qry string, args ...any) (int, error) {
	var out sql.NullInt32

	row := t.QueryRow(qry, args...)
	err := row.Scan(&out)
	if err != nil {
		return 0, err
	}
	if out.Valid {
		return int(out.Int32), err
	}
	return 0, err
}

func (d *DB) QueryWithExpectedRows(context string, expectedRows int, query string, args ...any) error {
	result, err := d.conn.Exec(query, args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == int64(expectedRows) || expectedRows < 0 {
		return nil
	}
	return fmt.Errorf("%s Insert/Update failed, [%d/%d] rows affected", context, affected, expectedRows)
}

func QueryWithExpectedRows(t *sql.Tx, context string, expectedRows int, query string, args ...any) error {
	result, err := t.Exec(query, args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == int64(expectedRows) || expectedRows < 0 {
		return nil
	}
	return fmt.Errorf("%s Insert/Update failed, [%d/%d] rows affected", context, affected, expectedRows)
}
