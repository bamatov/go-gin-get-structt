package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type Student struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Origin    string `json:"origin"`
	IsStudent bool   `json:"isStudent"`
}

func main() {
	student := Student{
		Name:      "Леча",
		Phone:     "+79200000000",
		Origin:    "Нохчо",
		IsStudent: false,
	}

	router := gin.Default()

	router.GET("/student", func(c *gin.Context) {
		c.JSON(200, student)
	})

	router.Run()

	fmt.Println(student)
}
