package log

//起别名
import (
	"io/ioutil"
	stlog "log"
	"net/http"
	"os"
)

var log *stlog.Logger

type fileLog  string

//接受POST请求将请求写入日志
//实现了io.Writer接口
func (fl fileLog)Write(data []byte)(int ,error){
	//打开文件可能出错，会返回一个error
	//fileLog作为文件地址，需要转为string类型
	f,err:=os.OpenFile(string(fl),os.O_CREATE|os.O_WRONLY|os.O_APPEND,0600)
	/*
	标志参数（flags）：os.O_CREATE|os.O_WRONLY|os.O_APPEND
	这是多个标志的组合，使用按位或操作符 | 连接：
	os.O_CREATE：如果文件不存在，则创建该文件
	os.O_WRONLY：以只写模式打开文件（不能读取）
	os.O_APPEND：在文件末尾追加数据（不会覆盖现有内容）
	3. 权限参数：0600
	0600 表示：
	 权限位分解
	第一个数字 0：特殊权限位（setuid, setgid, sticky bit），通常为0
	第二个数字 6：所有者权限 = 4(读) + 2(写) = 6(读写)
	第三个数字 0：组用户权限 = 0(无权限)
	第四个数字 0：其他用户权限 = 0(无权限)
	权限数字对应关系：
	4 = 读权限
	2 = 写权限
	1 = 执行权限
	0 = 无权限
	*/
	if err !=nil{
		return 0,err
	}
	defer f.Close()
	return f.Write(data)
}
//把log指向某个文件地址

/*
初始化函数：
Run函数：初始化日志记录器，绑定到指定的日志文件
日志前缀为 "go:"，并包含标准时间戳（stlog.LstdFlags）
*/
func Run(destination string){
	log =stlog.New(fileLog(destination),"go: ",stlog.LstdFlags)
	//这意味着你创建的日志记录器会自动在每条日志前加上当前的日期和时间
}

/*
HTTP 接口处理：
RegisterHandlers函数：注册/log路径的 HTTP 处理器
仅接受 POST 请求，从请求体中读取日志内容
对无效请求返回 400 错误，对非 POST 请求返回 405 错误
*/
func RegisterHandlers(){
	http.HandleFunc("/log",func(w http.ResponseWriter,r *http.Request){
		switch r.Method{
		case http.MethodPost:
			msg,err :=ioutil.ReadAll(r.Body)
			//如果包含错误
			if err !=nil || len(msg)==0{
				w.WriteHeader(http.StatusBadRequest)
				return 
			}
			write(string(msg))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	})
}

/*
日志写入功能：
write函数：通过日志记录器将消息写入文件
自动添加换行符和时间戳
*/
func write(message string){
	log.Printf("%v\n",message)
}