package main

import (
	// "fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var counter int
var n int

func Inc1() int {
	counter += 1
	return counter
}

func Dec1() int {
	counter -= 1
	return counter
}

func Reset() int {
	counter = 0
	return counter
}

func Value() int {
	return counter
}

func Add(n int) int {
	counter += n
	return counter
}

func Substact(n int) int {
	counter -= n
	return counter
}

func main() {

	r := gin.Default()

	r.GET("/increment", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"value": Inc1(),
		})
	})

	r.GET("/decrement", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"value": Dec1(),
		})
	})

	r.GET("/reset", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"value": Reset(),
		})
	})

	r.GET("/current", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"value": Value(),
		})
	})

	r.GET("/add", func(ctx *gin.Context) {
		addParam := ctx.Query("n")
		n, err := strconv.Atoi(addParam)
		if err != nil{
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"value": Add(n),
		})
	})

	r.GET("/substract", func(ctx *gin.Context) {
		subParam := ctx.Query("n")
		n, err := strconv.Atoi(subParam)
		if err != nil{
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"value": Substact(n),
		})
	})

	r.Run(":8080")
}