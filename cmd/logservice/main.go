package main

import (
	"context"
	"fmt"
	"go_distributedsystem/log"
	"go_distributedsystem/registry"
	"go_distributedsystem/service"
	stlog "log"
)


func main(){
	log.Run("./distributed.log")
	host,port:="localhost","4000"
	serviceAddress:=fmt.Sprintf("http://%s:%s",host,port)

	r:=registry.Registration{
		ServiceName: registry.LogService,
		ServiceURL: serviceAddress,
	}
	ctx,err:=service.Start(
		context.Background(),
		host,
		port,
		r,
		log.RegisterHandlers,
	)
	if err != nil{
		stlog.Fatalln(err)
	}
	/*
	<-ctx.Done()会阻塞程序，直到服务上下文被取消（通常是收到终止信号），确保服务持续运行
	*/
	<-ctx.Done()

	fmt.Println("日志服务关闭")
}