package main

import (
	load_balancer "api-gateway/internal/load-balancer"
	"api-gateway/internal/proxy"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	servers := []string{"localhost:8081", "localhost:8082", "localhost:8083"}
	balancer := load_balancer.NewLoadBalancer(servers)
	p := proxy.NewProxy(balancer)

	router.NoRoute(gin.WrapH(p))
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Gateway is running",
		})
	})

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
