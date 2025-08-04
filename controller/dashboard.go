package controller

import (
	"errors"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
)

type DashboardController struct{}

// 路由注册
func DashboardRegister(group *gin.RouterGroup) {
	dashboard := &DashboardController{}
	group.GET("/panel_group_data", dashboard.PanelGroupData)
	group.GET("/flow_status", dashboard.FlowStatus)
	// 服务类型占比
	group.GET("/service_status", dashboard.ServiceStatus)
}

// 获取Service列表

// ListPage godoc
// @Summary 大盘指标统计
// @Description 获取大盘指标统计
// @Tags 大盘
// @ID /dashboard/panel_group_data
// @Accept  json
// @Produce  json
// @Success 200 {object} middleware.Response{data=dto.PanelGroupDataOutput} "success"
// @Router /dashboard/panel_group_data [get]
func (dashboard *DashboardController) PanelGroupData(c *gin.Context) {
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 获取Service数量
	serviceInfo := &dao.ServiceInfo{}
	_, serviceNum, err := serviceInfo.PageList(c, tx, &dto.ServiceListInput{
		PageSize: 1,
		PageNo:   1,
	})
	if err != nil {
		middleware.ResponseError(c, 2002, err)
		return
	}
	// 获取租户数量
	appInfo := &dao.App{}
	_, appNum, err := appInfo.PageList(c, tx, &dto.AppListInput{
		PageNo:   1,
		PageSize: 1,
	})
	if err != nil {
		middleware.ResponseError(c, 2003, err)
		return
	}
	// 获取counter
	counter, err := public.FlowCountHandler.GetCounter(public.FlowTotal) //全站统计
	if err != nil {
		middleware.ResponseError(c, 2004, err)
		return
	}
	out := &dto.PanelGroupDataOutput{
		ServiceNum:      serviceNum,
		AppNum:          appNum, //租户数量
		TodayRequestNum: counter.TotalCount,
		CurrentQPS:      counter.QPS,
	}

	middleware.ResponseSuccess(c, out) //返回数据
}

// @Summary 大盘流量统计
// @Description 获取大盘流量统计
// @Tags 大盘
// @ID /dashboard/flow_status
// @Accept  json
// @Produce  json
// @Success 200 {object} middleware.Response{data=dto.FlowStatusOutput} "success"
// @Router /dashboard/flow_status [get]
func (dashboard *DashboardController) FlowStatus(c *gin.Context) {

	// 提前构建统计数据
	// 获取counter
	counter, err := public.FlowCountHandler.GetCounter(public.FlowTotal) //全站统计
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

	middleware.ResponseSuccess(c, &dto.FlowStatusOutput{
		Today:     todayList,
		Yesterday: yesterdayList,
	}) //返回数据
}

// ListPage godoc
// @Summary 大盘服务类型占比
// @Description 获取大盘服务类型占比
// @Tags 大盘
// @ID /dashboard/service_status
// @Accept  json
// @Produce  json
// @Success 200 {object} middleware.Response{data=dto.DashServiceStatusOutput} "success"
// @Router /dashboard/service_status [get]
func (dashboard *DashboardController) ServiceStatus(c *gin.Context) {
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}

	serviceInfo := &dao.ServiceInfo{}
	list, _, err := serviceInfo.GroupByServiceType(c, tx)

	legend := []string{}
	for index, item := range list {
		name, ok := public.LoadTypeMap[item.LoadType]
		if !ok {
			middleware.ResponseError(c, 2002, errors.New("服务类型出现错误"))
			return
		}
		list[index].Name = name
		legend = append(legend, name)
	}

	out := &dto.DashServiceStatusOutput{
		Data:   list,
		Legend: legend,
	}

	middleware.ResponseSuccess(c, out) //返回数据
}
