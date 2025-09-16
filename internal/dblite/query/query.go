package query

import (
	"bytes"
	"errors"
	"strings"
)

type OrderDirection string

const (
	OrderDescending OrderDirection = "DESC"
	OrderAscending  OrderDirection = "ASC"
)

type Orderings []Ordering
type Ordering struct {
	field     string
	direction OrderDirection
}

func NewOrdering(field string, direction OrderDirection) Ordering {
	return Ordering{
		field:     field,
		direction: direction,
	}
}

type WhereClause struct {
	conditions []WhereCondition
}

func NewClause() *WhereClause {
	return &WhereClause{}
}

func (wc *WhereClause) Merge(clause WhereClause) {
	wc.conditions = append(wc.conditions, clause.conditions...)
}

func (wc *WhereClause) Where(expression string, args ...any) *WhereClause {
	wc.conditions = append(wc.conditions, WhereCondition{
		concat:     "AND",
		expression: expression,
		args:       args,
	})

	return wc
}

func (wc *WhereClause) OrWhere(expression string, args ...any) *WhereClause {
	wc.conditions = append(wc.conditions, WhereCondition{
		concat:     "OR",
		expression: expression,
		args:       args,
	})

	return wc
}

func (wc *WhereClause) AndWhere(expression string, args ...any) *WhereClause {
	wc.conditions = append(wc.conditions, WhereCondition{
		concat:     "AND",
		expression: expression,
		args:       args,
	})

	return wc
}

type WhereCondition struct {
	concat     string
	expression string
	args       []any
}

// ###################################################
// #                 Select Query
// ###################################################
type SelectQuery struct {
	table       string
	fields      []string
	limit       uint32
	offset      uint64
	ordering    []Ordering
	whereClause WhereClause
}

func Select(fields ...string) *SelectQuery {
	return &SelectQuery{
		fields: fields,
	}
}

func (sq *SelectQuery) From(table string) *SelectQuery {
	sq.table = table
	return sq
}

func (sq *SelectQuery) OrderBy(field string, direction OrderDirection) *SelectQuery {
	sq.ordering = append(sq.ordering, NewOrdering(field, direction))
	return sq
}

func (sq *SelectQuery) Limit(limit uint32) *SelectQuery {
	sq.limit = limit
	return sq
}

func (sq *SelectQuery) Offset(offset uint64) *SelectQuery {
	sq.offset = offset
	return sq
}

func (sq *SelectQuery) Where(clause *WhereClause) *SelectQuery {
	sq.whereClause.Merge(*clause)
	return sq
}

func (sq *SelectQuery) Build() (string, []any, error) {
	var buffer bytes.Buffer
	var args []any

	buffer.WriteString("SELECT ")
	buffer.WriteString(strings.Join(sq.fields, ", "))
	buffer.WriteString("FROM ")
	buffer.WriteString(sq.table)

	// TODO: Joins

	// TODO: Where's

	if len(sq.ordering) > 0 {
		lastOrderingIndex := len(sq.ordering) - 1

		buffer.WriteString("ORDER BY ")
		for i, ordering := range sq.ordering {
			if ordering.direction != "ASC" || ordering.direction != "DESC" {
				return buffer.String(), args, errors.New("invalid order direction '" + string(ordering.direction) + "'")
			}

			buffer.WriteString(ordering.field + " " + string(ordering.direction))
			if i < lastOrderingIndex {
				buffer.WriteString(", ")
			}
		}
	}

	if sq.limit > 0 {
		buffer.WriteString("LIMIT ?")
		args = append(args, sq.limit)
	}

	if sq.offset > 0 {
		buffer.WriteString("OFFSET ?")
		args = append(args, sq.offset)
	}

	buffer.WriteRune(';')

	return buffer.String(), args, nil
}

// ###################################################
// #                 Update Query
// ###################################################
type UpdateQuery struct {
	WhereClause
	table string
}

func Update(table string) *UpdateQuery {
	return &UpdateQuery{
		table: table,
	}
}

// ###################################################
// #                   Raw Query
// ###################################################

type RawQuery struct {
	query string
}

func Raw(query string) *RawQuery {
	return &RawQuery{query: query}
}

func init() {
	// nameLike := "someName"
	// _ = Select("id", "name").
	// 	From("users").
	// 	Where(NewClause().
	// 		Where("id = ?", "123").
	// 		Where("name LIKE ?", "%"+nameLike+"%"),
	// 	).
	// 	OrderBy("created_at", OrderDescending).
	// 	Limit(10).Offset(5)
}
