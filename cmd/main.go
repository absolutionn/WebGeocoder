package main

import (
	"log"
	"strconv"

	"WebGeocoder/internal/app"
	"WebGeocoder/internal/config"
	"WebGeocoder/internal/geocoder"
)

func main() {
	cfg := config.Load()

	portInt, err := strconv.Atoi(cfg.Port)
	if err != nil {
		log.Fatal("Invalid port:", err)
	}

	geoClient := geocoder.NewClient(cfg.OpenCageKey)

	application := app.New(geoClient, portInt)

	log.Printf("HTTP Server is running on port %d...", portInt)

	if err := application.Run(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
