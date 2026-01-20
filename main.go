package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Route struct {
	Path   string
	Target string
}

var routes = []Route{
	{"/api/users", "http://localhost:3001"},
	{"/api/products", "http://localhost:3002"},
	{"/api/orders", "http://localhost:3003"},
}

func main() {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	router.GET("/metrics", gin.WrapF(promhttp.Handler().ServeHTTP))

	for _, route := range routes {
		setupRoute(router, route)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "Route not found"})
	})

	fmt.Println("API Gateway running on port 8000")
	if err := router.Run(":8000"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func setupRoute(router *gin.Engine, route Route) {
	target, _ := url.Parse(route.Target)
	proxy := httputil.NewSingleHostReverseProxy(target)

	router.Any(route.Path+"/*path", func(c *gin.Context) {
		path := c.Param("path")
		c.Request.URL.Path = path
		proxy.ServeHTTP(c.Writer, c.Request)
	})
}
