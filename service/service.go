package service

import (
	"context"
	"fmt"
	"go_distributedsystem/registry"
	"log"
	"net/http"
)

/*
对外接口Start函数：
接收上下文、服务名、主机地址、端口和处理器注册函数作为参数
先调用registerHandlersFunc注册 HTTP 路由处理器
再调用startService启动服务并返回新的上下文
*/
func Start(ctx context.Context,host,port string,reg registry.Registration,
	registerHandlersFunc func())(context.Context,error){
		registerHandlersFunc()
		ctx = startService(ctx,reg.ServiceName,host,port)

		//注册服务
		err:=registry.RegistrerService(reg)
		if err !=nil{
			return ctx,err
		}
		
		return ctx,nil
}
/*
内部函数startService：
负责创建并启动 HTTP 服务
创建可取消的上下文，用于服务关闭控制
配置 HTTP 服务器地址（使用指定端口）
启动 goroutine 运行 HTTP 服务，监听并处理请求
启动另一个 goroutine 监听用户输入，任何输入都会触发服务关闭
服务关闭时会执行优雅 shutdown 并取消上下文
*/
func startService(ctx context.Context,serviceName registry.ServiceName,host,
	port string)context.Context{

		ctx,cancel :=context.WithCancel(ctx)

		var srv http.Server
		srv.Addr=":"+port

		go func(){
			log.Panicln(srv.ListenAndServe())

			/*
			后续代码（registry.ShutdownService和cancel()）：
			这些代码只有在ListenAndServe()返回（通常是服务被关闭）时才会执行
			registry.ShutdownService用于向服务注册中心注销当前服务
			cancel()调用用于通知其他 goroutine 服务已关闭（通常与 context 配合使用）
			*/
			err:=registry.ShutdownService(fmt.Sprintf("http://%s:%s",host,port))
			if err !=nil{
				log.Println(err)
			}
			cancel()
		}()

		go func(){
			fmt.Printf("%v 正在执行。按任何按钮停止\n",serviceName)
			var s string
			fmt.Scanln(&s)
			err:=registry.ShutdownService(fmt.Sprintf("http://%s:%s",host,port))
			if err !=nil{
				log.Println(err)
			}
			srv.Shutdown(ctx)
			cancel()
		}()

		return ctx
}