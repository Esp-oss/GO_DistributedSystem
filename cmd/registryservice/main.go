package main

import (
	"context"
	"fmt"
	"go_distributedsystem/registry"
	"log"
	"net/http"
)

func main() {
	http.Handle("/services",&registry.RegistryService{})

	ctx,cancel :=context.WithCancel(context.Background())
	defer cancel()

	var srv http.Server
	srv.Addr=registry.ServerPort

	go func ()  {
		log.Panicln(srv.ListenAndServe())
		cancel()
	}()

	go func ()  {
		fmt.Println("注册服务开始。按任意键停止")
		var s string
		fmt.Scanln(&s)
		srv.Shutdown(ctx)
		cancel()
	}()

	<-ctx.Done()
	fmt.Println("关闭注册服务")
}