package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/christhegoalie/go_checklists/db/schemas"
)

func containsColumn(name string, list []schemas.Column) bool {
	for _, i := range list {
		if strings.EqualFold(i.Name, name) {
			return true
		}
	}
	return false
}

func missingColumns(c1 []schemas.Column, c2 []schemas.Column) []schemas.Column {
	out := []schemas.Column{}
	for _, i := range c1 {
		if !containsColumn(i.Name, c2) {
			out = append(out, i)
		}
	}
	return out
}

func buildParamString(len int) string {
	if len <= 0 {
		panic("invalid input to buildParamString")
	}

	s := strings.Builder{}
	s.WriteString("?")
	for i := 1; i < len; i++ {
		s.WriteString(",?")
	}
	return s.String()
}

func (d *DB) getTables() []string {
	query := `
		SELECT name
		FROM sqlite_master
		WHERE type = 'table'
		  AND name NOT LIKE 'sqlite_%'
		ORDER BY name;
	`

	rows, err := d.conn.Query(query)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var (
		name string
		out  []string
	)

	for rows.Next() {
		if err := rows.Scan(&name); err != nil {
			panic(err)
		}
		out = append(out, name)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	return out
}

func (d *DB) getColumns(table string) []schemas.Column {
	query := fmt.Sprintf("PRAGMA table_info(%s)", table)

	rows, err := d.conn.Query(query)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	type response struct {
		cid        int
		name       string
		datatype   string
		notnull    int
		defaultVal sql.NullString
		pk         int
	}

	var out []schemas.Column

	for rows.Next() {
		var r response
		if err := rows.Scan(
			&r.cid,
			&r.name,
			&r.datatype,
			&r.notnull,
			&r.defaultVal,
			&r.pk,
		); err != nil {
			panic(err)
		}

		out = append(out, schemas.Column{
			Name:     r.name,
			Datatype: strings.ToUpper(r.datatype),
			Nullable: r.notnull == 0,
		})
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	return out
}

func (d *DB) findTable(name string, list []string) (schemas.Table, bool) {
	for _, i := range list {
		if strings.EqualFold(i, name) {
			return schemas.Table{
				Name:    name,
				PKey:    nil,
				Columns: d.getColumns(name),
			}, true
		}
	}
	return schemas.Table{}, false
}

func (d *DB) addColumns(table string, columns []schemas.Column) {
	fmt.Println("Adding to", table, ", columns: ", columns)
	for _, c := range columns {
		st := "NULL"
		if !c.Nullable {
			st = "NOT NULL"
		}
		query := fmt.Sprintf(`ALTER TABLE "%s" ADD COLUMN "%s" %s %s;`, table, c.Name, c.Datatype, st)
		_, e := d.Exec(query)
		if e != nil {
			panic(e)
		}
	}
}

func (d *DB) createTable(t schemas.Table) {
	fmt.Println("Creating: ", t)

	// SQLite requires single-column integer autoincrement primary keys
	// to be declared inline, so consume the table-level PK declaration.
	pkey := t.PKey
	if pkey != nil && pkey.AutoIncrement && len(pkey.Fields) != 1 {
		panic(fmt.Sprintf("[%s] Invalid primary key. Autoincrement keys must have exactly one column", t.Name))
	}

	sts := []string{}
	//Generate row creation entries
	for _, c := range t.Columns {
		b := strings.Builder{}

		// Handle autoincrementing primary keys (they must be inline in sqlite)
		if pkey != nil && len(pkey.Fields) == 1 && pkey.Fields[0] == c.Name && pkey.AutoIncrement {
			if c.Datatype != "INTEGER" {
				panic(fmt.Sprintf("[%s] Invalid primary key definition [%s], autoincrement keys MUST be of INTEGER type", t.Name, c.Name))
			}
			b.WriteString(c.Name)
			b.WriteString(" INTEGER PRIMARY KEY AUTOINCREMENT")
			//Wipe primary key, so pkey code does not conflict
			pkey = nil
		} else {
			b.WriteString(c.Name)
			b.WriteString(" ")
			b.WriteString(c.Datatype)
			if !c.Nullable {
				b.WriteString(" NOT NULL")
			}
		}

		sts = append(sts, b.String())
	}

	// Generate primary key entry
	if pkey != nil {
		fields := strings.Join(pkey.Fields, ",")
		out := fmt.Sprintf("PRIMARY KEY (%s)", fields)
		sts = append(sts, out)
	}
	// Generate foreign key entries
	for _, key := range t.FKeys {
		fields := strings.Join(key.Fields, ",")
		refs := strings.Join(key.References, ",")
		out := fmt.Sprintf("FOREIGN KEY (%s) REFERENCES %s(%s)", fields, key.Table, refs)
		sts = append(sts, out)
	}

	query := fmt.Sprintf(`CREATE TABLE %s (%s)`, t.Name, strings.Join(sts, ","))
	_, err := d.Exec(query)
	if err != nil {
		panic(err)
	}

	for i, index := range t.Indeces {
		uniqueString := ""
		if index.IsUnique {
			uniqueString = "UNIQUE"
		}
		indexName := fmt.Sprintf("index_%s_%d", t.Name, i)
		fields := strings.Join(index.Fields, ",")
		query := fmt.Sprintf("CREATE %s INDEX %s ON %s (%s)", uniqueString, indexName, t.Name, fields)
		_, err := d.Exec(query)
		if err != nil {
			panic(err)
		}

	}

	for _, s := range t.Seeds {
		keys := strings.Join(s.Keys(), ",")
		params := s.Vals()
		query := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, t.Name, keys, buildParamString(len(params)))
		_, err := d.Exec(query, params...)
		if err != nil {
			panic(err)
		}
	}
}

func (d *DB) addSchemas(tableNames []string, expectedTables []schemas.Table) {
	for _, i := range expectedTables {
		var table schemas.Table
		var ok bool

		//Table does not exist, create it from scratch
		if table, ok = d.findTable(i.Name, tableNames); !ok {
			d.createTable(i)
		} else {
			//Check columns
			columns := missingColumns(i.Columns, table.Columns)
			if len(columns) > 0 {
				d.addColumns(i.Name, columns)
			}
		}

	}
}
func (d *DB) CreateDatabase() {
	tables := d.getTables()
	d.addSchemas(tables, schemas.ListSchemas())
}
