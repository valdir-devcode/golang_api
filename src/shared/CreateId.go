package shared

import (
	"log"

	"github.com/google/uuid"
)

func CreateId() string {
	id, err := uuid.NewV7()
	if err != nil {
		log.Fatal("erro de gerar o id", err)
	}
	return id.String()
}
