package schemas

const (
	IndexAscending IndexType = iota
	IndexDescending
)

type (
	IndexType int
	Key       struct {
		Fields        []string
		AutoIncrement bool
	}
	ForeignKey struct {
		Table      string
		Fields     []string
		References []string
	}
	Index struct {
		Fields    []string
		IsUnique  bool
		IndexType IndexType
	}
	Column struct {
		Name     string
		Datatype string
		Nullable bool
	}
	Table struct {
		Name    string
		PKey    *Key
		FKeys   []ForeignKey
		Columns []Column
		Seeds   []TableSeed
		Indeces []Index
	}
)

type ColumnValue struct {
	Name  string
	Value any
}
type TableSeed []ColumnValue

func (t TableSeed) Keys() []string {
	out := make([]string, len(t))
	for i, s := range t {
		out[i] = s.Name
	}
	return out
}
func (t TableSeed) Vals() []any {
	out := make([]any, len(t))
	for i, s := range t {
		out[i] = s.Value
	}
	return out
}
