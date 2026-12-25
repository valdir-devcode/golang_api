package handler

import "teste/src/model"

func createPeople(name string, age int, dindin float64) model.People {
	return model.People{
		Name:         name,
		Age:          age,
		Dindin:       dindin,
		MaiorDeIdade: age >= 18,
	}
}
