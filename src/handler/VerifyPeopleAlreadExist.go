package handler

import (
	"fmt"
	"teste/src/db"
	"teste/src/model"
)

func VerifyPeopleAlreadExist(peopleToVerify model.People) bool {
	for _, v := range db.Peoples {
		fmt.Println(v)
		if peopleToVerify.Email == v.Email {
			return true
		}
	}
	return false
}
