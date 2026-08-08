package query

type Direction string

const (
	ASC  Direction = "ASC"
	DESC Direction = "DESC"
)

func (d Direction) isValid() bool {
	return d == ASC || d == DESC
}
