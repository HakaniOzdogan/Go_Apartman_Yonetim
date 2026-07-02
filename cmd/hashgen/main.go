package main

import (
	"fmt"
	"os"

	"apartman-yonetim/internal/auth"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("kullanim: go run ./cmd/hashgen <sifre>")
		os.Exit(1)
	}

	hash, err := auth.HashPassword(os.Args[1])
	if err != nil {
		fmt.Println("hata:", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}
