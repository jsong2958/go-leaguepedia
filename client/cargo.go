package client

type Query struct {
	Limit   int
	Tables  string
	Fields  string
	Where   string
	JoinOn  string
	GroupBy string
	Having  string
	OrderBy string
	Offset  int
}
