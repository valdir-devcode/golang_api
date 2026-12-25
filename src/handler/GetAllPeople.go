package handler

import (
	"fmt"
	"teste/src/db"
	"teste/src/model"
)

func HandleGetAll() []model.People {
	var p = []model.People{}
	for _, v := range db.Peoples {
		fmt.Println(v)
		p = append(p, v)
	}
	return p
}
