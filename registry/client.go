package registry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func RegistrerService(r Registration) error {

	buf := new(bytes.Buffer)
	enc:=json.NewEncoder(buf)
	err:=enc.Encode(r)
	if err !=nil{
		return err
	}

	//Post的参数
	res,err:=http.Post(ServicesURL,"application/json",buf)
	if err !=nil{
		return err
	}

	if res.StatusCode != http.StatusOK{
		return fmt.Errorf("无法注册服务,响应码是%v",res.StatusCode)
	}
	return nil
}

//发送Delete请求
func ShutdownService(url string)error{
	//创建一个请求
	//NewRequest需要一个io.Reader类型参数
	/*
	io.Reader接口的定义非常简单，只包含一个Read方法：
	type Reader interface {
    Read(p []byte) (n int, err error)
	}
	而bytes.Buffer类型恰好实现了这个Read方法，其签名为：
	func (b *Buffer) Read(p []byte) (n int, err error)
	正因为*bytes.Buffer实现了io.Reader接口要求的Read方法，所以它可以被视为io.Reader类型来使用。
	*/
	//注销服务的URL应该传入服务端的url而不是客户端传递的
	//http.NewRequest(http.MethodDelete,url,bytes.NewBuffer([]byte(url)))
	//改为
	//http.NewRequest(http.MethodDelete,ServicesURL,bytes.NewBuffer([]byte(url)))
	req,err :=http.NewRequest(http.MethodDelete,ServicesURL,bytes.NewBuffer([]byte(url)))
	if err !=nil{
		return err
	}
	req.Header.Add("Content-Type","text/plain")
	/*
	http.DefaultClient 是 Go 标准库提供的默认 HTTP 客户端实例，已经预设了合理的默认配置
	Do(req) 是客户端执行请求的方法，参数req是一个*http.Request对象，包含请求的方法、URL、头信息等
	*/
	res,err:=http.DefaultClient.Do(req)
	if err != nil{
		return err
	}
	if res.StatusCode!=http.StatusOK{
		return fmt.Errorf("注销:deregister，注销服务失败，返回状态码%v.",res.StatusCode)
	}
	return nil 
}