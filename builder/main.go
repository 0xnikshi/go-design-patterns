package main

import (
	"builder/query"
	"fmt"
)

func main() {

	queryBuilder, err := query.Model("users").
		Select("firstname", "lastname", "dob", "age").
		// Join().
		// Where().
		// Where().
		// Where().
		OrderBy("name", query.ASC).
		OrderBy("age", query.DESC).
		Limit(10).
		Build()

	if err != nil {
		panic("query build failure, error: " + err.Error())
	}

	fmt.Println("queryBuilder: ", queryBuilder)
}
