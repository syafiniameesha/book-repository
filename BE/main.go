package main

import (
	"net/http"
	"time"
	"bookrepository/config/log"
	"bookrepository/config/toml"
	"bookrepository/src/router"

	"github.com/gin-gonic/gin"
)

func main() {
	log.InitLogger(toml.GetConfig().Log.Path, toml.GetConfig().Log.Level)
	r := gin.Default()
	r.Use(router.Roc())
	r.Use(router.Filter())
	r.Static("/file", "./file")
	router.InitRouter(r)


	s := &http.Server{
		Addr:           ":8013",
		Handler:        r,
		ReadTimeout:    60 * time.Second,
		WriteTimeout:   60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	err := s.ListenAndServe()
	if nil != err {
		log.Logger.Error("server error", log.Any("serverError", err))
	}
}
