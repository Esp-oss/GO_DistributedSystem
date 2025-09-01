package registry

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"sync"
)

const ServerPort = ":3000"
const ServicesURL = "http://localhost" + ServerPort + "/services"

type registry struct {
	//会被多个线程并发访问，需要加互斥锁
	registrations []Registration
	//确保线程安全
	mutex *sync.Mutex
}

// 注册添加
func (r *registry) add(reg Registration) error {
	//对注册操作进行上锁
	r.mutex.Lock()
	//在registrations切片尾部添加内容reg
	r.registrations = append(r.registrations, reg)
	r.mutex.Unlock()
	return nil
}

// 创建实例reg注册表
var reg = registry{
	registrations: make([]Registration, 0),
	mutex:         new(sync.Mutex),
}

type RegistryService struct{}

//取消注册
func (r *registry)remove(url string)error{
	for i:= range reg.registrations{
		if reg.registrations[i].ServiceURL==url{
			//先上锁
			r.mutex.Lock()
			//...展开
			reg.registrations=append(reg.registrations[:i],reg.registrations[:i+1]... )
			r.mutex.Unlock()
			return nil
		}
	}
	return fmt.Errorf("在%s的服务没有找到",url)
	//需要将remove函数暴露在ServeHTTP中，这样调用ServeHTTP可以调用到remove
}

func (s RegistryService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 日志记录：收到请求
	log.Println("请求收到")

	// 根据 HTTP 方法进行路由处理
	switch r.Method {
	// 只处理 POST 方法
	case http.MethodPost:
		// 创建 JSON 解码器，解析请求体
		dec := json.NewDecoder(r.Body)
		// 用于存储解析后的服务注册信息
		var r Registration
		// 解析 JSON 到结构体r中
		err := dec.Decode(&r)
		if err != nil {
			log.Println(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		// 解析成功，记录服务信息
		log.Printf("添加服务:%v 路径:%s\n", r.ServiceName, r.ServiceURL)

		// 调用 add 方法将服务信息加入注册列表
		err = reg.add(r)
		if err != nil {
			// 记录添加失败的错误
			log.Println(err)
			// 返回 400 错误
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	//申请删除
	case http.MethodDelete:
// outil.ReadAll() 是一个工具函数，用于从输入流（这里是r.Body）中读取所有数据，直到结束
// 函数返回两个值：
// payload：读取到的字节数据（[] byte 类型）
// err：可能出现的错误（如果读取成功则为 nil）
		payload,err :=ioutil.ReadAll(r.Body)
		if err !=nil{
			log.Panicln(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		url :=string(payload)
		log.Printf("移除URL在%s上的服务",url)
		err = reg.remove(url)
		if err !=nil{
			log.Panicln(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	// 处理不支持的 HTTP 方法
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}
