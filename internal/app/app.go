package app

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"WebGeocoder/internal/geocoder"
)

type App struct {
	router *gin.Engine
	geo    *geocoder.Client
	port   int
}

func New(geo *geocoder.Client, port int) *App {
	router := gin.Default()

	a := &App{
		router: router,
		geo:    geo,
		port:   port,
	}

	a.setupRoutes()
	return a
}

func (a *App) setupRoutes() {
	api := a.router.Group("/api")
	{
		api.GET("/geocode", a.handleGeocode)
	}

	a.router.StaticFile("/", "./static/index.html")
	a.router.StaticFile("/style.css", "./static/style.css")
	a.router.StaticFile("/app.js", "./static/app.js")
}

func (a *App) handleGeocode(c *gin.Context) {
	query := c.Query("q")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required query parameter 'q'"})
		return
	}

	result, err := a.geo.Geocode(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error connecting to geocoding service"})
		return
	}

	if result == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "NO RESULTS FOUND"})
		return
	}

	formattedAddress := *result.Formatted
	lat := *result.Geometry.Lat
	lng := *result.Geometry.Lng

	googleMapsURL := fmt.Sprintf("http://maps.google.com/maps?q=%f,%f", lat, lng)

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"address": formattedAddress,
		"coordinates": gin.H{
			"lat": lat,
			"lng": lng,
		},
		"google_maps_url": googleMapsURL,
	})
}

func (a *App) Run() error {
	return a.router.Run(fmt.Sprintf(":%d", a.port))
}
