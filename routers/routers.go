package routers

import (
	"net/http"
	"nwd/config"
	"nwd/controller/wx"
	"nwd/shared/response"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Routers() {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 允许所有域
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	//heart beat api
	r.GET("/ping", func(c *gin.Context) {
		response.Response(c.Writer, http.StatusOK, "ping tong", "")
	})
	wechat := r.Group("/api/wx")
	//wechat.Use(middleware.Jwt())
	wechat.POST("/signature", wx.GetWxSigature)
	wechat.GET("/token", wx.GetWxToken)
	wechat.POST("/ticket", wx.GetWxTicket)

	/*
		r.POST("/api/login", users.Login)
		v1 := r.Group("/api/v1")
		v1.Use(middleware.Jwt())
		{
			v1.POST("/waiting", waiting.Create)
		}

		vt := r.Group("/api/vt")
		vt.Use(middleware.Jwt())
		{
			vt.GET("/ping", func(c *gin.Context) {
				response.Response(c.Writer, http.StatusOK, "ping tong", "")
			})
		}
	*/

	conf := config.GetConfig().GetServerConf()
	go func() {
		r.Run(":" + conf.Port)
	}()
}
