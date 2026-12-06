package main

import (
	"context"
	"fmt"
	"main/farm"
	"main/website"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	appCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	manager := farm.NewManager(appCtx)

	server := &http.Server{
		Addr:    "127.0.0.1:8080",
		Handler: website.NewHandler(manager),
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			fmt.Println(err)
			return
		}
	}()

	<-appCtx.Done()
	if err := server.Shutdown(appCtx); err != nil {
		fmt.Println(err)
		server.Close()
	}
}
