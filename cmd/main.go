package main

import (
	"fmt"
	"log"

	domain "github.com/starfrus/krok/internal/domain/config"
)

func main() {
	cfg, err := domain.LoadConfig()
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(cfg)
}
