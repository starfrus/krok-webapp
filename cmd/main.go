package main

import (
	"fmt"

	domain "github.com/starfrus/krok/internal/domain/config"
)

func main() {
	cfg := domain.LoadConfigMust()
	fmt.Println(cfg)
}
