package main

import (
	"fmt"

	"smart-pc-mqtt-auth/internal/config"
)

func main() {
	cfg := config.MustLoad()

	fmt.Printf("%+v\n", cfg)
}
