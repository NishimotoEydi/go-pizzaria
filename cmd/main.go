package main

import (
	"pizzaria/internal/data"
	"pizzaria/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	data.LoadPizzas()
	router := gin.Default()
	router.GET("/pizzas", handler.GetPizza)
	router.POST("/pizzas", handler.PostPizza)
	router.GET("/pizzas/:id", handler.GetPizzaByID)
	router.DELETE("/pizzas/:id", handler.DeletePizzaByID)
	router.PUT("/pizzas/:id", handler.UpdatePizzaByID)
	router.POST("pizzas/:id/reviews", handler.PostReview)
	router.Run()
}
