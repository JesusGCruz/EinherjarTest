package main

import (
	"os"
	_ "github.com/joho/godotenv/autoload"

	"github.com/JesusGCruz/internal/wire"
)

func main() {
	if err := wire.Run(); err != nil {
		os.Exit(1)
	}
}
