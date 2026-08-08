package main

import (
	"builder/orm"
	"fmt"
)

func main() {

	query, args, err := orm.Model("users").
		Select("firstname", "lastname", "dob", "age", "school.name", "city").
		Join("location", "users.location_id = location.id").
		LeftJoin("school", "users.school_id = school.id").
		Where("age >= ?", 10).
		Where("city = ?", "Pune").
		Where("gender = ?", "Male").
		OrderBy("name", orm.ASC).
		OrderBy("age", orm.DESC).
		Limit(10).
		Offset(20).
		Build()

	if err != nil {
		panic("query build failure, error: " + err.Error())
	}

	fmt.Println("sql query: ", query)
	fmt.Println("args:", args)
}
