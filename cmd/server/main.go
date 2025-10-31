package main

import (
	delivery "calculate_cargo/internal/cargo/delivery/http"
	"calculate_cargo/internal/cargo/usecase"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	svc := usecase.NewService()
	handler := delivery.NewHandler(svc)
	handler.Register(e)
	e.Logger.Fatal(e.Start(":8080"))
}
