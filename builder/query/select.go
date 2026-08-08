package query

import (
	"fmt"
	"strings"
)

type SelectBuilder struct {
	table   string
	columns []string
	joins   []string
	where   []string
	groupBy []string
	orderBy []string
	limit   int
	offset  int
	err     error
	query   string
}

func Model(table string) *SelectBuilder {
	sb := &SelectBuilder{
		columns: []string{"*"}, // default all columns
		limit:   -1,            // no clause
	}

	if len(table) == 0 {
		sb.err = ErrNoTable
		return sb
	}
	sb.table = table
	return sb
}

func (b *SelectBuilder) Select(columns ...string) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.columns = columns
	if len(columns) == 0 {
		b.err = ErrNoColumns
	}
	return b
}

func (b *SelectBuilder) Joins(joins ...string) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.joins = joins
	return b
}

func (b *SelectBuilder) Where(where string) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.where = append(b.where, where)
	return b
}

func (b *SelectBuilder) GroupBy(groupBy ...string) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.groupBy = append(b.groupBy, groupBy...)
	return b
}

func (b *SelectBuilder) OrderBy(column string, dir Direction) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}

	if !dir.isValid() {
		b.err = ErrInvalidDirection
		return b
	}

	b.orderBy = append(b.orderBy, fmt.Sprintf("%s %s", column, dir))
	return b
}

func (b *SelectBuilder) Limit(limit int) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.limit = limit
	return b
}

func (b *SelectBuilder) Offset(offset int) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.offset = offset
	return b
}

func (b *SelectBuilder) Build() (string, error) {
	if b.err != nil {
		return "", b.err
	}

	var qsb strings.Builder
	qsb.WriteString("SELECT ")
	qsb.WriteString(strings.Join(b.columns, ", "))
	qsb.WriteString(" FROM ")
	qsb.WriteString(b.table)

	if len(b.orderBy) > 0 {
		qsb.WriteString(" ORDER BY ")
		qsb.WriteString(strings.Join(b.orderBy, ", "))
	}

	if b.limit != -1 {
		qsb.WriteString(fmt.Sprintf(" LIMIT %d", b.limit))
	}

	return qsb.String(), nil
}
