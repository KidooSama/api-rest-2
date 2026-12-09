package main

import (
	"rest-api-2/internal/handlers"
	"rest-api-2/internal/repositories"
	"rest-api-2/internal/usecases"
)

// cadastrar listar users
// handler <- usecases/services <- repositories

func main() {
	repos := repositories.New()
	usecases := usecases.New(repos)
	handler := handlers.New(usecases)

	handler.Listen(8080)

}
