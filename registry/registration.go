package registry

/*
用于记录服务注册信息，包含两个字段：
ServiceName：服务的名称（类型为上面定义的 ServiceName）
ServiceURL：服务的访问地址（字符串类型）
*/
type Registration struct{
	ServiceName ServiceName
	ServiceURL string
}

type ServiceName string

const(
	LogService = ServiceName("LogService")
	GradingService = ServiceName("GradingService")
)

