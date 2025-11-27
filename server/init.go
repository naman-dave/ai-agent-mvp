package server

import (
	"deploy/constants"
	"deploy/server/middleware"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/schema"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func Initialize() {
	router := gin.Default()
	gin.SetMode(gin.DebugMode)
	router.Use(gin.CustomRecovery(middleware.ErrorHandler))
	route(&router.RouterGroup)
	router.Run(fmt.Sprintf(":%s", viper.GetString(constants.PORT)))
}

func route(router *gin.RouterGroup) {
	zapLogger, _ := zap.NewProductionConfig().Build()
	validator := validator.New()
	decoder := schema.NewDecoder()
	router.Use(middleware.EnvMiddleware(zapLogger, validator, decoder))
	router.Use(middleware.SetCorsHeaders())
}
