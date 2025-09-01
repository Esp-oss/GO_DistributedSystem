package grades

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func RegisterHandlers() {
	handler := new(studentHandler)
	http.Handle("/students",handler)
	http.Handle("/students/",handler)

}

type studentHandler struct{}

//处理集合资源或者单个资源
// /students
// /students/{id}
// /students/{id}/grades
func (sh studentHandler) ServeHTTP(w http.ResponseWriter,r *http.Request){
	//正常应该用正则表达式或者第三方包
	pathSegments:=strings.Split(r.URL.Path,"/")
// /students，前面有一个空字符串,对应2个长度
// /students/{id} 3个
// /students/{id}/grades 4个
	switch len(pathSegments){
	case 2:
		sh.getAll(w,r)
	case 3:
		id,err :=strconv.Atoi(pathSegments[2])
		if err != nil{
			w.WriteHeader(http.StatusNotFound)
			return
		}
		sh.getOne(w,r,id)
	case 4:
		id,err :=strconv.Atoi(pathSegments[2])
		if err != nil{
			w.WriteHeader(http.StatusNotFound)
			return
		}
		sh.addGrade(w,r,id)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (sh studentHandler)getAll(w http.ResponseWriter,r *http.Request){
	studentsMutex.Lock()
	defer studentsMutex.Unlock()

	data , err :=sh.toJSON(students)
	if err != nil{
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}
	w.Header().Add("Content-Type","application/json")
	//w.Write(data)将 JSON 数据写入响应体，返回给客户端
	w.Write(data)
}

// 这段代码的核心逻辑就是将obj参数所代表的对象内容序列化为 JSON 格式，并存储到bytes.Buffer类型的变量b中：
// 首先创建了一个bytes.Buffer缓冲区b
// 通过json.NewEncoder(&b)创建了一个 JSON 编码器，其输出目标是缓冲区b
// 调用enc.Encode(obj)时，编码器会将obj对象序列化为 JSON 格式，并写入到缓冲区b中
// 最后通过b.Bytes()获取缓冲区中的 JSON 字节数据并返回
func (sh studentHandler)toJSON(obj interface{})([]byte,error){
	var b bytes.Buffer
	//使用 json.NewEncoder 创建 JSON 编码器，将输出指向缓冲区
	enc := json.NewEncoder(&b)
	//调用enc.Encode(obj)将对象序列化到缓冲区
	err :=enc.Encode(obj)
	if err != nil{
		return  nil,fmt.Errorf("序列化失败:%q",err)
	}
	return b.Bytes(),nil
}

func (sh studentHandler)getOne(w http.ResponseWriter,r *http.Request,id int){
	studentsMutex.Lock()
	defer studentsMutex.Unlock()

	student,err :=students.GetByID(id)
	if err!=nil{
		w.WriteHeader(http.StatusNotFound)
		log.Println(err)
		return
	}

	data,err :=sh.toJSON(student)
	if err !=nil{
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("序列化失败:%q",err)
		return
	}
	w.Header().Add("Content-Type","application/json")
	w.Write(data)
}

func (sh studentHandler)addGrade(w http.ResponseWriter,r *http.Request,id int){
	studentsMutex.Lock()
	defer studentsMutex.Unlock()

	student,err := students.GetByID(id)
	if err != nil{
		w.WriteHeader(http.StatusNotFound)
		log.Println(err)
		return
	}

	var g Grade
	dec :=json.NewDecoder(r.Body)
	err = dec.Decode(&g)
	if err !=nil{
		w.WriteHeader(http.StatusBadRequest)
		log.Println(err)
		return
	}
	student.Grades =append(student.Grades,g)
	w.WriteHeader(http.StatusCreated)
	data ,err :=sh.toJSON(g)
	if err !=nil{
		log.Println(err)
		return
	}
	w.Header().Add("Content-Type","application/json")
	w.Write(data)
}

