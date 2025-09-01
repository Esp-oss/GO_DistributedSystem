package main

import (
	"context"
	"fmt"
	"go_distributedsystem/grades"
	"go_distributedsystem/registry"
	"go_distributedsystem/service"
	stlog "log"
)

func main() {
	host, port := "localhost", "6000"
	serviceAddress := fmt.Sprintf("http://%v:%v",host,port)

	r:=registry.Registration{
		ServiceName: registry.GradingService,
		ServiceURL: serviceAddress,
	}

	ctx,err:=service.Start(context.Background(),
		host,
		port,
		r,
		grades.RegisterHandlers)
	if err!=nil{
		stlog.Fatal(err)
		/*其主要行为是：1.会将错误信息 err 以致命错误级别别的别记录到日志中
		2.执行完成后会终止当前程序的运行（类似 os.Exit(1) 的效果）*/
	}
	<-ctx.Done()
	fmt.Println("关闭成绩服务")
}