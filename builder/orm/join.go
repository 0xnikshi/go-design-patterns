package orm

import "fmt"

type JoinType string

const (
	Left      JoinType = "LEFT"
	Right     JoinType = "RIGHT"
	Self      JoinType = "SELF"
	Inner     JoinType = "INNER"
	FullOuter JoinType = "FULL OUTER"
	Cross     JoinType = "CROSS"
)

func (j JoinType) IsValid() bool {
	return j == Left || j == Right || j == Self || j == Inner || j == FullOuter || j == Cross
}

// joinClause holds one join in structured form. We keep the parts
// separate (instead of pre-formatting a string in the Join method) and
// render only at Build time — the same "stay structured until the
// boundary" discipline used for args.
type joinClause struct {
	kind  JoinType
	table string
	on    string
}

// render produces "<kind> JOIN <table> ON <on>", e.g.
// "LEFT JOIN orders ON orders.user_id = users.id".
func (j joinClause) render() string {
	return fmt.Sprintf("%s JOIN %s ON %s", j.kind, j.table, j.on)
}
