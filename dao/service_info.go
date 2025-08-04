package dao

// 总的而言，控制层要全局地控制所需要的任何内容，起到承上启下的作用；而dao层仅处理对数据库的查询与写入
// 为什么要这么分？一是为了复用查数据库的函数，二是为了清晰的将业务逻辑和抽象数据分开，因为这往往不是简单的一对一的关系
import (
	"github.com/21Mile/go_MSA_gateway/dto"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ServiceInfo struct {
	ID          int64     `json:"id" gorm:"primary_key"`
	LoadType    int       `json:"load_type" gorm:"column:load_type" description:"负载类型 0=http 1=tcp 2=grpc"`
	ServiceName string    `json:"service_name" gorm:"column:service_name" description:"服务名称"`
	ServiceDesc string    `json:"service_desc" gorm:"column:service_desc" description:"服务描述"`
	UpdateAt    time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateAt    time.Time `json:"create_at" gorm:"column:create_at" description:"添加时间"` //注意必须要ed的形式（过去式）才可以和mysql的自动更新配对;这里采用手动更新的方式了
	IsDelete    int8      `json:"is_delete" gorm:"column:is_delete" description:"是否已删除; 0: 否; 1: 是"`
}

func (t *ServiceInfo) TableName() string {
	return "gateway_service_info"
}

// --- 成员方法 ---
// 注意，这里的Find只查找一条数据 ;理论上应该是First返回第一条数据，Find返回所有符合条件的数据的slice
func (t *ServiceInfo) Find(c *gin.Context, tx *gorm.DB, search *ServiceInfo) (*ServiceInfo, error) {
	out := &ServiceInfo{}
	// 这里版本有更新,现在可以自动跟踪上下文
	// find := tx.WithContext(c).Where(search).Find(out)
	find := tx.WithContext(c).Where(search).First(out)
	err := find.Error
	if err != nil { // 查找出现错误
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}

	return out, nil
}

func (t *ServiceInfo) Save(c *gin.Context, tx *gorm.DB) error {

	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Save(t).Error
	return err
}

func (t *ServiceInfo) ServiceDetail(c *gin.Context, tx *gorm.DB, search *ServiceInfo) (*ServiceDetail, error) {
	// TODO: 这里的查询顺序和返回的逻辑我认为有问题，比如一个http服务就不会有grpcrule->只有不是NotFound的错误才会返回

	// 0. 查询服务名称等字段
	if search.ServiceName == "" { //如果未输入名称，则根据ID查找
		info, err := t.Find(c, tx, search)
		if err != nil {
			return nil, err
		}
		search = info
	}

	// 1.http rule 查询
	httpRule := &HttpRule{ServiceID: search.ID}
	httpRule, err := httpRule.Find(c, tx, httpRule) //查询字段
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	// 2.grpc rule 查询
	grpcRule := &GrpcRule{ServiceID: search.ID}
	grpcRule, err = grpcRule.Find(c, tx, grpcRule) //查询字段
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	// 3.access control查询
	accessControl := &AccessControl{ServiceID: search.ID}
	accessControl, err = accessControl.Find(c, tx, accessControl) //查询字段
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	// 4.load balance 查询
	loadBalance := &LoadBalance{ServiceID: search.ID}
	loadBalance, err = loadBalance.Find(c, tx, loadBalance) //查询字段
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 5. tcp rule 查询 (其实这个应该放在前面)
	tcpRule := &TcpRule{ServiceID: search.ID}
	tcpRule, err = tcpRule.Find(c, tx, tcpRule) //查询字段
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	detail := &ServiceDetail{
		Info:          search,
		HttpRule:      httpRule,
		TcpRule:       tcpRule,
		GrpcRule:      grpcRule,
		LoadBalance:   loadBalance,
		AccessControl: accessControl,
	}
	return detail, nil
}

// 分页查询方法
func (t *ServiceInfo) PageList(c *gin.Context, tx *gorm.DB, param *dto.ServiceListInput) ([]ServiceInfo, int64, error) {
	total := int64(0)
	list := []ServiceInfo{}
	// 注意这里是一页一页查询的，所以计算偏移量
	offset := (param.PageNo - 1) * param.PageSize //从前往后的累计偏移量
	query := tx.WithContext(c)                    //查询的入口
	query = query.Table(t.TableName()).Where("is_delete=0")
	if param.Info != "" { //如果要查询的内容不为空（如果为空则默认查找出所有的服务）
		// query = query.Where("(service_name like %?% or service_desc like %?%)", param.Info)
		query = query.Where("(service_name LIKE ? OR service_desc LIKE ?)", "%"+param.Info+"%", "%"+param.Info+"%")

	}
	// 添加排序规则，降序排序
	if err := query.Limit(param.PageSize).Offset(offset).Order("id desc").Find(&list).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, 0, err
	}

	query.Limit(param.PageSize).Offset(offset).Count(&total)

	return list, total, nil
}

// 分页查询方法+根据服务分组逻辑
func (t *ServiceInfo) GroupByServiceType(c *gin.Context, tx *gorm.DB) ([]dto.DashServiceStatusItemOutput, int64, error) {
	total := int64(0)
	list := []dto.DashServiceStatusItemOutput{}

	// 注意这里是一页一页查询的，所以计算偏移量
	query := tx.WithContext(c) //查询的入口
	query = query.Table(t.TableName()).Where("is_delete=0")

	query = query.Select("load_type , count(*) as value").Group("load_type").Scan(&list)

	// 添加排序规则，降序排序
	if err := query.Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}
