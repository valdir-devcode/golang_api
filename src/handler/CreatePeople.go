package handler

import (
	"teste/src/db"
	"teste/src/model"
	"teste/src/shared"
)

type InputPeople struct {
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Age    int     `json:"age"`
	Dindin float64 `json:"dindin"`
}

func HandleCreate(input InputPeople) bool {
	p := createPeople(input)

	if VerifyPeopleAlreadExist(p) {
		return false
	}

	db.Peoples[p.Id] = p
	return true
}

func createPeople(input InputPeople) model.People {
	return model.People{
		Id:           shared.CreateId(),
		Name:         input.Name,
		Age:          input.Age,
		Email:        input.Email,
		Dindin:       input.Dindin,
		MaiorDeIdade: input.Age >= 18,
	}
}
