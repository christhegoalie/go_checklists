package schemas

func ListSchemas() []Table {
	return []Table{
		{
			Name: "lists",
			Columns: []Column{
				{Name: "id", Datatype: "INTEGER", Nullable: false},
				{Name: "name", Datatype: "TEXT", Nullable: false},
				{Name: "created_at", Datatype: "DATETIME", Nullable: false},
				{Name: "updated_at", Datatype: "DATETIME", Nullable: false},
			},
			PKey: &Key{Fields: []string{"id"}, AutoIncrement: true},
		},

		{
			Name: "items",
			Columns: []Column{
				{Name: "id", Datatype: "INTEGER", Nullable: false},
				{Name: "list_id", Datatype: "INTEGER", Nullable: false},
				{Name: "title", Datatype: "TEXT", Nullable: false},
				{Name: "checked", Datatype: "INTEGER", Nullable: false},
				{Name: "sort_order", Datatype: "INTEGER", Nullable: false},
				{Name: "created_at", Datatype: "DATETIME", Nullable: false},
				{Name: "updated_at", Datatype: "DATETIME", Nullable: false},
			},
			PKey:  &Key{Fields: []string{"id"}, AutoIncrement: true},
			FKeys: []ForeignKey{{Fields: []string{"list_id"}, Table: "lists", References: []string{"id"}}},
		},
	}
}
