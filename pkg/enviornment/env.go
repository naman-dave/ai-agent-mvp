package enviornment

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Env struct {
	Logger     *zap.Logger
	Headers    map[string][]string
	DbConn     *gorm.DB
	HttpClient *http.Client
	Ctx        *gin.Context
}
