package app

import (
	config "AuthInGo/config/env"
	"AuthInGo/router"
	"fmt"
	"net/http"
	"time"
)

//config hold the configuration for the server
type Config struct {
	Addr string
}

//constructor for config
func NewConfig() Config {
	port := config.GetString("PORT", ":8080")
	
	return Config{
		Addr: port,
	}
}

//constructor for application
func NewApplication(cfg Config) *Application {
	return &Application{
		Config: cfg,
	}
}


//Application hold the configuration for the server
type Application struct {
	Config Config
}

func (app *Application) Run() error {
	
	server := &http.Server{
		Addr:    app.Config.Addr,
		Handler: router.SetupRouter(),  
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	fmt.Printf("Starting server on %s\n", app.Config.Addr)
	return server.ListenAndServe()
}
