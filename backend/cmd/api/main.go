package main

import (
	"smartchef/internal/handler"
)

func main() {
	r := handler.SetupRouter()
	r.Run(":8080")
}
