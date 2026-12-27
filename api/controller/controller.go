package controller

import (
	"demo/api/model"
	"demo/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetData(c *gin.Context) {
	model := model.GetData{
		Name:    "Mark",
		Age:     30,
		City:    "NY",
		PinCode: 777,
	}
	// j, err := json.Marshal(model)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	logger.LogInfo("In GetData", c)
	c.JSON(http.StatusOK, gin.H{
		"Data": model,
		// "Data": string(j),
	})
}
