package orm

import (
	"fmt"
	"strings"
)

type SelectBuilder struct {
	table   string
	columns []string
	joins   []joinClause
	wheres  []string
	args    []any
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
		offset:  -1,            // no clause (0 is a valid, distinct value)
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

// addJoin is the single choke point for every join variant: it holds
// the b.err short-circuit, the kind/table/on validation, and the
// append. Go has no method overloading, so instead of two public Join
// methods we expose readable named variants that all delegate here.
func (b *SelectBuilder) addJoin(kind JoinType, table, on string) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}

	if !kind.IsValid() {
		b.err = ErrInvalidJoin
		return b
	}

	if len(table) == 0 || len(on) == 0 {
		b.err = ErrInvalidJoin
		return b
	}

	b.joins = append(b.joins, joinClause{kind: kind, table: table, on: on})
	return b
}

// Join defaults to an INNER join — the most common case reads cleanly
// as ".Join(...)".
func (b *SelectBuilder) Join(table, on string) *SelectBuilder {
	return b.addJoin(Inner, table, on)
}

func (b *SelectBuilder) InnerJoin(table, on string) *SelectBuilder {
	return b.addJoin(Inner, table, on)
}

func (b *SelectBuilder) LeftJoin(table, on string) *SelectBuilder {
	return b.addJoin(Left, table, on)
}

func (b *SelectBuilder) RightJoin(table, on string) *SelectBuilder {
	return b.addJoin(Right, table, on)
}

func (b *SelectBuilder) FullJoin(table, on string) *SelectBuilder {
	return b.addJoin(FullOuter, table, on)
}

func (b *SelectBuilder) Where(condition string, args ...any) *SelectBuilder {
	if b.err != nil {
		return b // short-circuit: once broken stay broken
	}
	b.wheres = append(b.wheres, condition)
	b.args = append(b.args, args...)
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

func (b *SelectBuilder) Build() (string, []any, error) {
	if b.err != nil {
		return "", nil, b.err
	}

	var qsb strings.Builder
	qsb.WriteString("SELECT ")
	qsb.WriteString(strings.Join(b.columns, ", "))
	qsb.WriteString(" FROM ")
	qsb.WriteString(b.table)

	if len(b.joins) > 0 {
		for _, j := range b.joins {
			qsb.WriteString(" ")
			qsb.WriteString(j.render())
		}
	}

	if len(b.wheres) > 0 {
		qsb.WriteString(" WHERE ")
		qsb.WriteString(strings.Join(b.wheres, " AND "))
	}

	if len(b.orderBy) > 0 {
		qsb.WriteString(" ORDER BY ")
		qsb.WriteString(strings.Join(b.orderBy, ", "))
	}

	if b.limit != -1 {
		qsb.WriteString(fmt.Sprintf(" LIMIT %d", b.limit))
	}

	if b.offset != -1 {
		qsb.WriteString(fmt.Sprintf(" OFFSET %d", b.offset))
	}

	// Return a copy of args so a later builder call can't mutate the
	// slice the caller now holds. The ? placeholders stay literal —
	// the DB driver binds these values (db.Query(sql, args...)).
	args := make([]any, len(b.args))
	copy(args, b.args)

	return qsb.String(), args, nil
}
