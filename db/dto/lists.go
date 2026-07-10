package dto

type List struct {
	ID    int
	Name  string
	Items []Item
}

type Item struct {
	ID        int
	ListID    int
	Title     string
	Checked   bool
	SortOrder int
}
