package orm

import "errors"

var (
	ErrNoTable          = errors.New("query: table name is required")
	ErrNoColumns        = errors.New("query: at least one column is required")
	ErrInvalidWhere     = errors.New("query: where clause is invalid")
	ErrInvalidJoin      = errors.New("query: join clause is invalid")
	ErrInvalidGroupBy   = errors.New("query: group by clause is invalid")
	ErrInvalidDirection = errors.New("query: direction is invalid")
	ErrInvalidLimit     = errors.New("query: limit clause is invalid")
	ErrInvalidOffset    = errors.New("query: offset clause is invalid")
)
