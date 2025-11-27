package middleware

import (
	"crypto/tls"
	"deploy/datastore"
	"deploy/pkg/enviornment"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/schema"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func EnvMiddleware(zapLogger *zap.Logger, validate *validator.Validate, decoder *schema.Decoder) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		postgeSQLConn := initialiseDatastores()
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		httpClient := &http.Client{Transport: tr}
		headers := make(map[string][]string, len(ctx.Request.Header))

		for k, v := range ctx.Request.Header {
			headers[k] = v
		}

		env := &enviornment.Env{
			Logger:     zapLogger,
			Headers:    headers,
			DbConn:     postgeSQLConn,
			HttpClient: httpClient,
			Ctx:        ctx,
		}
		ctx.Set("env", env)
		ctx.Next()
		ctx.Set("env", nil)
		env.DbConn = nil
		env.HttpClient = nil

	}
}

func initialiseDatastores() *gorm.DB {
	datastore.Get()
	return datastore.PostgeSQLConn
}
