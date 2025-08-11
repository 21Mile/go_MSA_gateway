package controller

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
)

type ServiceController struct{}

// 路由注册
func ServiceRegister(group *gin.RouterGroup) {
	service := &ServiceController{}
	group.GET("/service_list", service.ServiceList)
	group.GET("/service_delete", service.ServiceDelete)
	group.GET("/service_detail", service.ServiceDetail)
	group.POST("/service_add_http", service.ServiceAddHTTP)
	group.POST("/service_update_http", service.ServiceUpdateHTTP)
	group.GET("/service_status", service.ServiceStatus)
	//  添加tcp和grpc,这两个都有添加端口；grpc还额外的添加一个metadata
	group.POST("/service_add_tcp", service.ServiceAddTcp)
	group.POST("/service_update_tcp", service.ServiceUpdateTcp)
	group.POST("/service_add_grpc", service.ServiceAddGrpc)
	group.POST("/service_update_grpc", service.ServiceUpdateGrpc)
}

// 获取Service列表

// ListPage godoc
// @Summary 服务列表
// @Description 获取服务列表
// @Tags 服务管理
// @ID /service/service_list
// @Accept  json
// @Produce  json
// @Param info query string false "关键词" //true代表的是必传
// @Param page_size query int true "关键词" //true代表的是必传
// @Param page_no query int true "关键词" //true代表的是必传
// @Success 200 {object} middleware.Response{data=dto.ServiceListOutput} "success"
// @Router /service/service_list [get]
func (service *ServiceController) ServiceList(c *gin.Context) {

	params := &dto.ServiceListInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 从db中读取分页信息
	serviceInfo := &dao.ServiceInfo{}
	list, total, err := serviceInfo.PageList(c, tx, params) // 查询一页数据
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 格式化输出信息
	outList := []dto.ServiceListItemOutput{} //利用dto层的数据模型，来转换输出的数据
	for _, listItem := range list {
		//方式1. http后缀接入 clusterIP+clusterPort+path
		//方式2. http后缀接入 domain
		//方式3. tcp,grpc接入 clusterIP+servicePort
		serviceAddr := ""
		clusterIP := lib.GetStringConf("base.cluster.cluster_ip")
		clusterPort := lib.GetStringConf("base.cluster.cluster_port")
		clusterSSLPort := lib.GetStringConf("base.cluster.cluster_ssl_port")

		serviceDetail, err := listItem.ServiceDetail(c, tx, &listItem)
		if err != nil {
			middleware.ResponseError(c, 2003, err)
			return
		}
		//74-84
		// 注意通过loadType来添加的服务
		switch serviceDetail.Info.LoadType { //根据类型选择输出到List的addr格式
		case public.LoadTypeHTTP:
			if serviceDetail.HttpRule.RuleType == public.HTTPRuleTypePrefixURL {
				// 无域名,前缀URL模式
				if serviceDetail.HttpRule.Need_Https == 1 {
					// 需要https
					serviceAddr = fmt.Sprintf("%s:%s%s", clusterIP, clusterSSLPort, serviceDetail.HttpRule.Rule)
				} else {
					//不需要https
					serviceAddr = fmt.Sprintf("%s:%s%s", clusterIP, clusterPort, serviceDetail.HttpRule.Rule)
				}
			}
		case public.LoadTypeTCP:
			serviceAddr = fmt.Sprintf("%s:%d", clusterIP, serviceDetail.TcpRule.Port)
		case public.LoadTypeGRPC:
			serviceAddr = fmt.Sprintf("%s:%d", clusterIP, serviceDetail.GrpcRule.Port)
		}

		// 代理模式为HTTP并且匹配规则为前缀匹配
		ipList := serviceDetail.LoadBalance.GetIPListByModel()
		serviceCounterKey := public.FlowServicePrefix + listItem.ServiceName         //获取ip列表
		serviceCounter, err := public.FlowCountHandler.GetCounter(serviceCounterKey) //流量统计
		if err != nil {
			middleware.ResponseError(c, 2004, err)
			return
		}
		outItem := dto.ServiceListItemOutput{
			ID:          listItem.ID,
			LoadType:    serviceDetail.Info.LoadType,
			ServiceName: listItem.ServiceName,
			ServiceDesc: listItem.ServiceDesc,
			ServiceAddr: serviceAddr,
			QPS:         serviceCounter.QPS,
			QPD:         serviceCounter.TotalCount, //totalCount的值来源于GetDayData()成员函数
			TotalNode:   len(ipList),
		}
		outList = append(outList, outItem)
	}
	out := &dto.ServiceListOutput{
		Total: total,
		List:  outList,
	}

	middleware.ResponseSuccess(c, out) //返回数据
}

// ListPage godoc
// @Summary 服务删除
// @Description 服务删除
// @Tags 服务管理
// @ID /service/service_delete
// @Accept  json
// @Produce  json
// @Param id query string false "服务ID"
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_delete [get]
func (service *ServiceController) ServiceDelete(c *gin.Context) {

	params := &dto.ServiceDeleteInput{} //输出是字符串

	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 从db中读取分页信息
	serviceInfo := &dao.ServiceInfo{
		ID: params.ID,
	}
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	serviceInfo.IsDelete = 1
	if err := serviceInfo.Save(c, tx); err != nil {
		middleware.ResponseError(c, 2003, err)
		return
	}

	middleware.ResponseSuccess(c, "") //返回数据
}

// ListPage godoc
// @Summary 添加HTTP服务
// @Description 添加HTTP服务
// @Tags 服务管理
// @ID /service/service_add_http
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceAddHTTPInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_add_http [post]
func (service *ServiceController) ServiceAddHTTP(c *gin.Context) {
	params := &dto.ServiceAddHTTPInput{}

	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()

	// step 1 : 查询服务名称是否被占用
	serviceInfo := &dao.ServiceInfo{

		ServiceName: params.ServiceName,
		LoadType:    0,
	}
	serviceInfo, _ = serviceInfo.Find(c, tx, serviceInfo)

	if serviceInfo != nil { //如果没错，则说明服务名称已经存在
		middleware.ResponseError(c, 2003, errors.New("该服务名称已经存在"))
		return
	}
	// step 2: 校验字段关联性
	//校验域名或者前缀是否已经被占用
	httpUrl := &dao.HttpRule{
		RuleType: params.RuleType,
		Rule:     params.Rule,
	}
	httpUrl, _ = httpUrl.Find(c, tx, httpUrl)
	if httpUrl != nil { //前缀或者域名已经存在
		middleware.ResponseError(c, 2004, errors.New("前缀或域名已经存在"))
		return
	}

	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	serviceModel := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		ServiceDesc: params.ServiceDesc,
	}
	serviceModel.CreateAt = time.Now()
	serviceModel.UpdateAt = time.Now()

	if err := serviceModel.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2005, err)
		return
	}
	// 写入httpRule表
	httpRule := &dao.HttpRule{
		ServiceID:      serviceModel.ID, //主键
		RuleType:       params.RuleType,
		Rule:           params.Rule, //这里漏了
		Need_Https:     params.NeedHttps,
		Need_Strip_Uri: params.NeedStripURI,
		NeedWebsocket:  params.NeedWebsocket,
		UrlRewrite:     params.URLRewrite,
		HeaderTransfor: params.HeaderTransfor,
	}
	if err := httpRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// 权限控制表
	accessControl := &dao.AccessControl{
		// IP是自增主键
		ServiceID:         serviceModel.ID,
		OpenAuth:          params.OpenAuth,
		BlackList:         params.BlackList,
		WhiteList:         params.WhiteList,
		ClientIPFlowLimit: params.ClientipFlowLimit,
		ServiceFlowLimit:  params.ServiceFlowLimit,
	}
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 负载均衡表
	loadbalance := &dao.LoadBalance{
		ServiceID:              serviceModel.ID,
		RoundType:              params.RoundType,
		IpList:                 params.IpList,
		WeightList:             params.WeightList,
		UpstreamConnectTimeout: params.UpstreamConnectTimeout,
		UpstreamHeaderTimeout:  params.UpstreamHeaderTimeout,
		UpstreamIdleTimeout:    params.UpstreamIdleTimeout,
		UpstreamMaxIdle:        params.UpstreamMaxIdle,
	}
	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2011, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}

// ListPage godoc
// @Summary 更新HTTP服务
// @Description 更新HTTP服务
// @Tags 服务管理
// @ID /service/service_update_http
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceUpdateHTTPInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_update_http [post]
func (service *ServiceController) ServiceUpdateHTTP(c *gin.Context) {
	params := &dto.ServiceUpdateHTTPInput{}

	if err := params.BindValidParam(c); err != nil {
		// dto的"required"标签会在这里发生作用，例如必传的参数未传输
		middleware.ResponseError(c, 2000, err)
		return
	}
	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔(前端用换行分割，将换行转为,)
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()

	// step 1 : 查询服务名称是否被占用 + 合法性校验
	serviceInfo := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		ID:          params.ID, //更新服务需要ID
		LoadType:    0,
	}
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2003, errors.New("服务不存在"))
		return
	}
	serviceDetail, err := serviceInfo.ServiceDetail(c, tx, serviceInfo)
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2004, errors.New("获取服务详情失败"))
		return
	}

	//校验域名或者前缀是否已经被占用
	httpUrl := &dao.HttpRule{
		RuleType: params.RuleType,
		Rule:     params.Rule,
	}
	httpUrl, _ = httpUrl.Find(c, tx, httpUrl)
	if httpUrl != nil && httpUrl.ServiceID != serviceDetail.Info.ID { //前缀或者域名已经存在
		middleware.ResponseError(c, 2005, errors.New("前缀或域名已经存在"))
		return
	}
	// step 2: 将输入参数写入字段表

	info := serviceDetail.Info
	info.ServiceDesc = params.ServiceDesc
	info.ServiceName = params.ServiceName
	info.UpdateAt = time.Now()
	if err := info.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// http rule
	httpRule := serviceDetail.HttpRule
	httpRule.Need_Https = params.NeedHttps
	httpRule.Need_Strip_Uri = params.NeedStripURI
	httpRule.NeedWebsocket = params.NeedWebsocket
	httpRule.UrlRewrite = params.URLRewrite
	httpRule.HeaderTransfor = params.HeaderTransfor

	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	if err := httpRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 权限控制表
	accessControl := serviceDetail.AccessControl
	accessControl.OpenAuth = params.OpenAuth
	accessControl.BlackList = params.BlackList
	accessControl.WhiteList = params.WhiteList
	accessControl.ClientIPFlowLimit = params.ClientipFlowLimit
	accessControl.ServiceFlowLimit = params.ServiceFlowLimit // 字段写入
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 负载均衡表
	loadbalance := serviceDetail.LoadBalance
	loadbalance.RoundType = params.RoundType
	loadbalance.IpList = params.IpList
	loadbalance.WeightList = params.WeightList
	loadbalance.UpstreamConnectTimeout = params.UpstreamConnectTimeout
	loadbalance.UpstreamHeaderTimeout = params.UpstreamHeaderTimeout
	loadbalance.UpstreamIdleTimeout = params.UpstreamIdleTimeout
	loadbalance.UpstreamMaxIdle = params.UpstreamMaxIdle

	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2009, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2010, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}

// ListPage godoc
// @Summary 服务详情
// @Description 服务详情
// @Tags 服务管理
// @ID /service/service_detail
// @Accept  json
// @Produce  json
// @Param id query string false "服务ID"
// @Success 200 {object} middleware.Response{data=dao.ServiceDetail} "success" //返回dao的detail
// @Router /service/service_detail [get]
func (service *ServiceController) ServiceDetail(c *gin.Context) {
	// 复用DeleteInput
	params := &dto.ServiceDeleteInput{} //输出是字符串

	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 从db中读取分页信息
	serviceInfo := &dao.ServiceInfo{
		ID: params.ID,
	}
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	serviceDetail, err := serviceInfo.ServiceDetail(c, tx, serviceInfo) //detail中不会查询info的表，所以我们需要对serviceInfo查询两遍，保证拿到了ServiceInfo的所有字段
	if err != nil {
		middleware.ResponseError(c, 2003, err)
		return
	}

	middleware.ResponseSuccess(c, serviceDetail) //返回数据
}

// ListPage godoc
// @Summary 服务统计
// @Description 服务统计
// @Tags 服务管理
// @ID /service/service_status
// @Accept  json
// @Produce  json
// @Param id query string false "服务ID"
// @Success 200 {object} middleware.Response{data=dto.ServiceStatusOutput} "success"
// @Router /service/service_status [get]
func (service *ServiceController) ServiceStatus(c *gin.Context) {

	params := &dto.ServiceDeleteInput{} //因为只有一个ID值，那么可以直接复用这个结构体

	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 从db中读取基本信息
	serviceInfo := &dao.ServiceInfo{
		ID: params.ID,
	}
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 当真正读取数据源的时候，才会调用
	serviceDetail, err := serviceInfo.ServiceDetail(c, tx, serviceInfo) //detail中不会查询info的表，所以我们需要对serviceInfo查询两遍，保证拿到了ServiceInfo的所有字段
	if err != nil {
		middleware.ResponseError(c, 2003, err)
		return
	}
	// 提前构建统计数据
	serviceCounterKey := public.FlowServicePrefix + serviceDetail.Info.ServiceName //获取ip列表
	counter, err := public.FlowCountHandler.GetCounter(serviceCounterKey)
	if err != nil {
		middleware.ResponseError(c, 2004, err)
		return
	}
	todayList := []int64{}
	currentTime := time.Now()
	for i := 0; i <= time.Now().Hour(); i++ {
		//这里只用了当前日期，所以是24小时为一个统计周期，下同
		dateTime := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), i, 0, 0, 0, lib.TimeLocation)
		hourDate, err := counter.GetHourData(dateTime)
		if err != nil && err.Error() != "redigo: nil returned" {
			//如果返回nil错误，代表数据默认为0
			middleware.ResponseError(c, 2005, err)
			return
		}
		todayList = append(todayList, hourDate)
	}

	yesterdayList := []int64{}
	yesterdayTime := currentTime.Add(-1 * time.Duration(time.Hour*24)) //获取24小时之前的时间戳
	for i := 0; i < 24; i++ {
		dateTime := time.Date(yesterdayTime.Year(), yesterdayTime.Month(), yesterdayTime.Day(), i, 0, 0, 0, lib.TimeLocation)
		hourDate, err := counter.GetHourData(dateTime)
		if err != nil && err.Error() != "redigo: nil returned" {
			//如果返回nil错误，代表数据默认为0
			middleware.ResponseError(c, 2006, err)
			return
		}
		yesterdayList = append(yesterdayList, hourDate)
	}

	middleware.ResponseSuccess(c, &dto.ServiceStatusOutput{
		Today:     todayList,
		Yesterday: yesterdayList,
	}) //返回数据
}

// ListPage godoc
// @Summary 添加TCP服务
// @Description 添加TCP服务
// @Tags 服务管理
// @ID /service/service_add_tcp
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceAddTcpInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_add_tcp [post]
func (service *ServiceController) ServiceAddTcp(c *gin.Context) {
	params := &dto.ServiceAddTcpInput{}

	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}
	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}

	// step 1 : 查询服务名称是否被占用
	serviceInfo := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		LoadType:    1, //服务类型:tcp
	}
	serviceInfo, _ = serviceInfo.Find(c, tx, serviceInfo)

	if serviceInfo != nil { //如果没错，则说明服务名称已经存在
		middleware.ResponseError(c, 2003, errors.New("该服务名称已经存在"))
		return
	}
	// step 2: 校验字段关联性
	//校验域名或者前缀是否已经被占用

	tcpRule := &dao.TcpRule{
		//只校验除了ID以外的信息，因为ID是不会被占用的，是自增主键
		Port: params.Port,
	}

	tcpRule, _ = tcpRule.Find(c, tx, tcpRule)
	if tcpRule != nil { //前缀或者域名已经存在
		middleware.ResponseError(c, 2004, errors.New("端口已被占用"))
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()
	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	serviceModel := &dao.ServiceInfo{ //这一步是为了拿到serviceID
		ServiceName: params.ServiceName,
		ServiceDesc: params.ServiceDesc,
		LoadType:    1,
		CreateAt:    time.Now(),
		UpdateAt:    time.Now(),
	}
	if err := serviceModel.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2005, err)
		return
	}
	// 写入tcpRule表
	tcpRule = &dao.TcpRule{
		ServiceID: serviceModel.ID, //主键
		Port:      params.Port,
	}
	if err := tcpRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// 权限控制表
	accessControl := &dao.AccessControl{
		// IP是自增主键
		ServiceID:         serviceModel.ID,
		OpenAuth:          params.OpenAuth,
		BlackList:         params.BlackList,
		WhiteList:         params.WhiteList,
		ClientIPFlowLimit: params.ClientipFlowLimit,
		ServiceFlowLimit:  params.ServiceFlowLimit,
	}
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 负载均衡表
	loadbalance := &dao.LoadBalance{
		ServiceID: serviceModel.ID,
		RoundType: params.RoundType,
		IpList:    params.IpList,

		WeightList:             params.WeightList,
		UpstreamConnectTimeout: params.UpstreamConnectTimeout,
		UpstreamHeaderTimeout:  params.UpstreamHeaderTimeout,
		UpstreamIdleTimeout:    params.UpstreamIdleTimeout,
		UpstreamMaxIdle:        params.UpstreamMaxIdle,
	}
	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2011, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}

// ListPage godoc
// @Summary 更新TCP服务
// @Description 更新TCP服务
// @Tags 服务管理
// @ID /service/service_update_tcp
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceUpdateTcpInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_update_tcp [post]
func (service *ServiceController) ServiceUpdateTcp(c *gin.Context) {
	params := &dto.ServiceUpdateTcpInput{}

	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()
	serviceInfo := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		ID:          params.ID, //更新服务需要输入ServcieID，并且ServiceID要和ServiceName对应
		LoadType:    1,
	}
	// 先查询服务info
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2003, errors.New("未能找到服务信息")) //服务不存在
		return
	}

	serviceDetail, err := serviceInfo.ServiceDetail(c, tx, serviceInfo) //查询服务详情
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2004, errors.New("服务详情不存在"))
		return
	}
	// step 2: 将输入参数写入字段表

	info := serviceDetail.Info
	info.ServiceDesc = params.ServiceDesc
	info.ServiceName = params.ServiceName
	info.UpdateAt = time.Now() //手动更新update时间
	if err := info.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2005, err)
		return
	}
	// tcp rule
	tcpRule := serviceDetail.TcpRule
	tcpRule.Port = params.Port

	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	if err := tcpRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// 权限控制表
	accessControl := serviceDetail.AccessControl
	accessControl.OpenAuth = params.OpenAuth
	accessControl.BlackList = params.BlackList
	accessControl.WhiteList = params.WhiteList
	accessControl.ClientIPFlowLimit = params.ClientipFlowLimit
	accessControl.ServiceFlowLimit = params.ServiceFlowLimit // 字段写入
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 负载均衡表
	loadbalance := serviceDetail.LoadBalance
	loadbalance.RoundType = params.RoundType
	loadbalance.IpList = params.IpList
	loadbalance.WeightList = params.WeightList
	loadbalance.UpstreamConnectTimeout = params.UpstreamConnectTimeout
	loadbalance.UpstreamHeaderTimeout = params.UpstreamHeaderTimeout
	loadbalance.UpstreamIdleTimeout = params.UpstreamIdleTimeout
	loadbalance.UpstreamMaxIdle = params.UpstreamMaxIdle

	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2009, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}

// --- GRPC代理服务 ---

// ListPage godoc
// @Summary 添加gRCP服务
// @Description 添加gRCP服务
// @Tags 服务管理
// @ID /service/service_add_grpc
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceAddGrpcInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_add_grpc [post]
func (service *ServiceController) ServiceAddGrpc(c *gin.Context) {
	params := &dto.ServiceAddGrpcInput{}

	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}
	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}

	// step 1 : 查询服务名称是否被占用
	serviceInfo := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		LoadType:    2, //服务类型:grpc
	}
	serviceInfo, _ = serviceInfo.Find(c, tx, serviceInfo)

	if serviceInfo != nil { //如果没错，则说明服务名称已经存在
		middleware.ResponseError(c, 2003, errors.New("该服务名称已经存在"))
		return
	}
	// step 2: 校验字段关联性
	//校验域名或者前缀是否已经被占用

	grpcRule := &dao.GrpcRule{
		//只校验除了ID以外的信息，因为ID是不会被占用的，是自增主键
		Port:           params.Port,
		HeaderTransfor: params.HeaderTransfor,
	}

	grpcRule, _ = grpcRule.Find(c, tx, grpcRule)
	if grpcRule != nil { //前缀或者域名已经存在
		middleware.ResponseError(c, 2004, errors.New("端口已被占用"))
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()
	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	serviceModel := &dao.ServiceInfo{ //这一步是为了拿到serviceID
		ServiceName: params.ServiceName,
		ServiceDesc: params.ServiceDesc,
		LoadType:    2,
		CreateAt:    time.Now(),
		UpdateAt:    time.Now(),
	}
	if err := serviceModel.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2005, err)
		return
	}
	// 写入tcpRule表
	grpcRule = &dao.GrpcRule{
		ServiceID:      serviceModel.ID, //主键
		Port:           params.Port,
		HeaderTransfor: params.HeaderTransfor, //这里等于丢弃了前面的grpuRule的数据
	}
	if err := grpcRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// 权限控制表
	accessControl := &dao.AccessControl{
		// IP是自增主键
		ServiceID:         serviceModel.ID,
		OpenAuth:          params.OpenAuth,
		BlackList:         params.BlackList,
		WhiteList:         params.WhiteList,
		ClientIPFlowLimit: params.ClientipFlowLimit,
		ServiceFlowLimit:  params.ServiceFlowLimit,
	}
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 负载均衡表
	loadbalance := &dao.LoadBalance{
		ServiceID:              serviceModel.ID,
		RoundType:              params.RoundType,
		IpList:                 params.IpList,
		WeightList:             params.WeightList,
		UpstreamConnectTimeout: params.UpstreamConnectTimeout,
		UpstreamHeaderTimeout:  params.UpstreamHeaderTimeout,
		UpstreamIdleTimeout:    params.UpstreamIdleTimeout,
		UpstreamMaxIdle:        params.UpstreamMaxIdle,
	}
	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2011, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}

// ListPage godoc
// @Summary 更新GRPC服务
// @Description 更新GRPC服务
// @Tags 服务管理
// @ID /service/service_update_grpc
// @Accept  json
// @Produce  json
// @Param body body dto.ServiceUpdateGrpcInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /service/service_update_grpc [post]
func (service *ServiceController) ServiceUpdateGrpc(c *gin.Context) {
	params := &dto.ServiceUpdateGrpcInput{}

	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 校验IP列表和IP权重数量是否相等
	if len(strings.Split(params.IpList, ",")) != len(strings.Split(params.WeightList, ",")) { //注意是使用逗号分隔
		middleware.ResponseError(c, 2001, errors.New("IP列表与权重列表的数量不一致"))
		return
	}
	// 获取数据库连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 以事务的形式操作数据库
	tx = tx.Begin()
	serviceInfo := &dao.ServiceInfo{
		ServiceName: params.ServiceName,
		ID:          params.ID, //更新服务需要输入ServcieID，并且ServiceID要和ServiceName对应
		LoadType:    2,
	}
	// 先查询服务info
	serviceInfo, err = serviceInfo.Find(c, tx, serviceInfo)
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2003, errors.New("未能找到服务信息")) //服务不存在
		return
	}

	serviceDetail, err := serviceInfo.ServiceDetail(c, tx, serviceInfo) //查询服务详情
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2004, errors.New("服务详情不存在"))
		return
	}
	// step 2: 将输入参数写入字段表

	info := serviceDetail.Info
	info.ServiceDesc = params.ServiceDesc
	info.ServiceName = params.ServiceName
	info.UpdateAt = time.Now() //手动更新update时间
	if err := info.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2005, err)
		return
	}
	// grpc rule
	grpcRule := serviceDetail.GrpcRule
	grpcRule.Port = params.Port
	grpcRule.HeaderTransfor = params.HeaderTransfor

	// step 3: 将数据写入数据库,注意事务的形式
	// 写入ServiceInfo表
	if err := grpcRule.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2006, err)
		return
	}
	// 权限控制表
	accessControl := serviceDetail.AccessControl
	accessControl.OpenAuth = params.OpenAuth
	accessControl.BlackList = params.BlackList
	accessControl.WhiteList = params.WhiteList
	accessControl.ClientIPFlowLimit = params.ClientipFlowLimit
	accessControl.ServiceFlowLimit = params.ServiceFlowLimit // 字段写入
	if err := accessControl.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2007, err)
		return
	}
	// 负载均衡表
	loadbalance := serviceDetail.LoadBalance
	loadbalance.RoundType = params.RoundType
	loadbalance.IpList = params.IpList
	loadbalance.WeightList = params.WeightList
	loadbalance.UpstreamConnectTimeout = params.UpstreamConnectTimeout
	loadbalance.UpstreamHeaderTimeout = params.UpstreamHeaderTimeout
	loadbalance.UpstreamIdleTimeout = params.UpstreamIdleTimeout
	loadbalance.UpstreamMaxIdle = params.UpstreamMaxIdle

	if err := loadbalance.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2008, err)
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2009, err)
		return
	}

	middleware.ResponseSuccess(c, "")
}
