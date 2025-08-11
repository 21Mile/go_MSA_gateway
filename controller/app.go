package controller

import (
	"errors"
	"fmt"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type APPController struct{}

// 路由注册
func AppRegister(group *gin.RouterGroup) {
	app := &APPController{}
	group.GET("/app_list", app.AppList)
	group.GET("/app_detail", app.AppDetail)
	group.GET("/app_stat", app.AppStatus)
	group.GET("/app_delete", app.AppDelete)
	group.POST("/app_add", app.AppAdd)
	group.POST("/app_update", app.AppUpdate)

}

// app_list godoc
// @Summary 租户列表
// @Description 获取租户列表
// @Tags 租户管理
// @ID /app/app_list
// @Accept  json
// @Produce  json
// @Param info query string false "关键词" //true代表的是必传
// @Param page_size query int true "关键词" //true代表的是必传
// @Param page_no query int true "关键词" //true代表的是必传
// @Success 200 {object} middleware.Response{data=dto.AppListOutput} "success"
// @Router /app/app_list [get]
func (a *APPController) AppList(c *gin.Context) {

	params := &dto.AppListInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 2000, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	tx, err := lib.GetGormPool("default") //list不使用事务
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 从db中读取分页信息
	app := &dao.App{}
	list, total, err := app.PageList(c, tx, params) // 查询一页数据
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 格式化输出信息
	outList := []dto.AppListItemOutput{} //利用dto层的数据模型，来转换输出的数据
	for _, listItem := range list {
		// appServiceCounter : 服务流量统计
		appCounterKey := public.FlowAppPrefix + listItem.AppID //添加租户的信息
		appCounter, err := public.FlowCountHandler.GetCounter(appCounterKey)
		if err != nil {
			middleware.ResponseError(c, 2003, err)
			c.Abort()
			return
		}
		// 添加数据
		outList = append(outList, dto.AppListItemOutput{
			ID:       listItem.ID,
			AppID:    listItem.AppID,
			Name:     listItem.Name,
			Secret:   listItem.Secret,
			WhiteIPS: listItem.Secret,
			Qpd:      listItem.Qpd,
			Qps:      listItem.Qps,
			//其他字段
			RealQpd: appCounter.TotalCount,
			RealQps: appCounter.QPS,
		})
		// counter有一个bug：在某些情况下，QPS的数值有可能等于TotalCount，且双方均不为0
		if appCounter.QPS == appCounter.TotalCount && appCounter.QPS != 0 && appCounter.TotalCount != 0 {
			fmt.Println("err")
		}

	}
	out := &dto.AppListOutput{
		Total: total,
		List:  outList,
	}

	middleware.ResponseSuccess(c, out) //返回数据
}

// app_detail godoc
// @Summary 租户详情
// @Description 获取租户详情
// @Tags 租户管理
// @ID /app/app_detail
// @Accept  json
// @Produce  json
// @Param app_id query string true "租户ID(AppID)"
// @Success 200 {object} middleware.Response{data=dao.App} "success"
// @Router /app/app_detail [get]
func (a *APPController) AppDetail(c *gin.Context) {

	params := &dto.AppInput{}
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
	detail := &dao.App{ID: params.ID}
	//这里还有App_ID的信息
	detail, err = detail.Find(c, tx, detail) // 查询数据
	if err != nil || params.AppID != detail.AppID {
		middleware.ResponseError(c, 2002, err)
		return
	}
	if detail.IsDelete == 1 {
		middleware.ResponseError(c, 2003, errors.New("该用户已注销"))
		return
	}

	middleware.ResponseSuccess(c, detail) //返回数据 （返回dao层的数据模型也是允许的）

}

// appDelete godoc
// @Summary 租户删除
// @Description 租户删除
// @Tags 租户管理
// @ID /app/app_delete
// @Accept  json
// @Produce  json
// @Param app_id query string true "租户ID(AppID)"
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /app/app_delete [get]
func (a *APPController) AppDelete(c *gin.Context) {

	params := &dto.AppDeleteInput{}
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
	detail := &dao.App{ID: params.ID}
	detail, err = detail.First(c, tx, detail) // 查询数据
	if err == gorm.ErrRecordNotFound || err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	tx = tx.Begin()     //事务开始
	detail.IsDelete = 1 //写入删除字段
	err = detail.Save(c, tx)
	if err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2003, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2004, err)
		return
	}

	middleware.ResponseSuccess(c, "") //返回数据 （返回dao层的数据模型也是允许的）
}

// app_add godoc
// @Summary 租户添加
// @Description 租户添加
// @Tags 租户管理
// @ID /app/app_add
// @Accept  json
// @Produce  json
// @Param body body dto.AppAddHttpInput true "租户ID(AppID)"
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /app/app_add [post]
func (a *APPController) AppAdd(c *gin.Context) {

	params := &dto.AppAddHttpInput{}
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
	// 验证app id 是否被占用

	search := &dao.App{AppID: params.AppID}
	search, err = search.First(c, tx, search) // 查询数据
	if err != nil && err != gorm.ErrRecordNotFound {
		middleware.ResponseError(c, 2002, errors.New("查找数据库出现错误"))
		return
	}
	if search != nil && search.IsDelete == 0 {
		middleware.ResponseError(c, 2003, errors.New("租户ID被占用,请重新输入"))
		return
	}
	if params.Secret == "" {
		params.Secret = public.MD5(params.AppID + time.Now().String()) //基于appID和时间戳生成密钥
	}
	info := &dao.App{ //主键自动分配：ID
		AppID:     params.AppID,
		Name:      params.Name,
		Secret:    params.Secret,
		WhiteIPS:  params.WhiteIPS,
		Qps:       params.Qps,
		Qpd:       params.Qpd,
		CreatedAt: time.Now(),
	}
	tx = tx.Begin() // 事务开始
	if err = info.Save(c, tx); err != nil {
		tx.Rollback() //回滚操作
		middleware.ResponseError(c, 2004, errors.New("写入数据库失败"))
		return
	}
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2005, err)
		return
	}
	middleware.ResponseSuccess(c, "") //返回数据 （返回dao层的数据模型也是允许的）

}

// app_update godoc
// @Summary 租户更新
// @Description 租户更新
// @Tags 租户管理
// @ID /app/app_update
// @Accept  json
// @Produce  json
// @Param body body dto.AppUpdateHttpInput true "租户ID"
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /app/app_update [post]
func (a *APPController) AppUpdate(c *gin.Context) {

	params := &dto.AppUpdateHttpInput{}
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

	// 验证租户是否存在
	search := &dao.App{ID: params.ID, AppID: params.AppID} //通过AppId和ID来查找租户
	search, err = search.First(c, tx, search)              // 查询数据
	if err == gorm.ErrRecordNotFound || search == nil {
		middleware.ResponseError(c, 2002, errors.New("数据不存在"))
		return
	}
	if params.Secret == "" {
		params.Secret = public.MD5(params.AppID + time.Now().String()) //基于appID和时间戳生成密钥
	}
	info := &dao.App{
		ID:        search.ID,
		AppID:     search.AppID, //租户ID不允许更改
		Name:      params.Name,
		Secret:    params.Secret,
		WhiteIPS:  params.WhiteIPS,
		Qps:       params.Qps,
		Qpd:       params.Qpd,
		CreatedAt: search.CreatedAt,
		UpdatedAt: time.Now(),
	}
	tx = tx.Begin() //事务开始
	if err = info.Save(c, tx); err != nil {
		tx.Rollback()
		middleware.ResponseError(c, 2003, errors.New("写入数据库失败"))
		return
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		middleware.ResponseError(c, 2009, err)
		return
	}
	middleware.ResponseSuccess(c, "") //返回数据 （返回dao层的数据模型也是允许的）

}

// ListPage godoc
// @Summary 租户统计
// @Description 租户统计
// @Tags 租户管理
// @ID /app/app_stat
// @Accept  json
// @Produce  json
// @Param app_id query string false "租户ID(AppID)"
// @Success 200 {object} middleware.Response{data=dto.AppStatusOutput} "success"
// @Router /app/app_stat [get]
func (a *APPController) AppStatus(c *gin.Context) {

	params := &dto.AppStatusInput{} //因为只有一个ID值，那么可以直接复用这个结构体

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
	appInfo := &dao.App{
		ID: params.ID,
	}
	appInfo, err = appInfo.Find(c, tx, appInfo)
	if err != nil || params.AppID != appInfo.AppID {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 获取流量统计
	appCounterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息
	appCounter, err := public.FlowCountHandler.GetCounter(appCounterKey)
	if err != nil {
		middleware.ResponseError(c, 2003, err)
		c.Abort()
		return
	}
	// 提前构建统计数据
	todayList := []int64{}
	currentTime := time.Now()
	for i := 0; i <= time.Now().Hour(); i++ {
		//这里只用了当前日期，所以是24小时为一个统计周期，下同
		dateTime := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), i, 0, 0, 0, lib.TimeLocation)
		hourDate, err := appCounter.GetHourData(dateTime)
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
		hourDate, err := appCounter.GetHourData(dateTime)
		if err != nil && err.Error() != "redigo: nil returned" {
			//如果返回nil错误，代表数据默认为0
			middleware.ResponseError(c, 2006, err)
			return
		}
		yesterdayList = append(yesterdayList, hourDate)
	}
	middleware.ResponseSuccess(c, &dto.AppStatusOutput{
		Today:     todayList,
		Yesterday: yesterdayList,
	}) //返回数据
}
