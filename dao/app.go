package dao

import (
	"errors"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/21Mile/go_MSA_gateway/dto"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	ID        int64     `json:"id" gorm:"primary_key"`
	AppID     string    `json:"app_id" gorm:"column:app_id" description:"租户id"`
	Name      string    `json:"name" gorm:"column:name" description:"租户名称	"`
	Secret    string    `json:"secret" gorm:"column:secret" description:"密钥"`
	WhiteIPS  string    `json:"white_ips" gorm:"column:white_ips" description:"ip白名单,支持前缀匹配"`
	Qpd       int64     `json:"qpd" gorm:"column:qpd" description:"日请求量限制"`
	Qps       int64     `json:"qps" gorm:"column:qps" description:"每秒请求量限制"`
	CreatedAt time.Time `json:"create_at" gorm:"column:create_at" description:"添加时间	"`
	UpdatedAt time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	IsDelete  int8      `json:"is_delete" gorm:"column:is_delete" description:"是否已删除;0:否;1:是"`
}

func (t *App) TableName() string {
	return "gateway_app"
}

func (t *App) Find(c *gin.Context, tx *gorm.DB, search *App) (*App, error) {
	model := &App{}
	err := tx.WithContext(c).Where(search).Find(model).Error
	if err != nil { // 查找出现错误
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}
	if model.AppID == "" && model.Name == "" {
		return nil, gorm.ErrRecordNotFound
	}

	return model, nil
}

func (t *App) First(c *gin.Context, tx *gorm.DB, search *App) (*App, error) {
	model := &App{}
	err := tx.WithContext(c).Where(search).First(model).Error
	if err != nil { // 查找出现错误
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}
	if model.AppID == "" && model.Name == "" { //TODO 这个写法有一点问题，但是目前没想到更好的解决方式，来区分找不到(model不为nil但数据为空)
		return nil, gorm.ErrRecordNotFound
	}

	return model, nil
}

func (t *App) Save(c *gin.Context, tx *gorm.DB) error {
	if err := tx.WithContext(c).Save(t).Error; err != nil {
		return err
	}
	return nil
}

// 分页查询方法
func (t *App) PageList(c *gin.Context, tx *gorm.DB, param *dto.AppListInput) ([]App, int64, error) {
	// 参数安全验证
	if param.PageNo < 1 {
		param.PageNo = 1
	}
	if param.PageSize < 1 || param.PageSize > 100 {
		param.PageSize = 10 // 设置默认分页大小
	}

	total := int64(0)
	list := []App{}
	offset := (param.PageNo - 1) * param.PageSize

	// 创建新的查询会话（避免污染原始tx）
	baseQuery := tx.Session(&gorm.Session{NewDB: true}).WithContext(c)
	query := baseQuery.Table(t.TableName()).Where("is_delete = 0")

	// 应用搜索条件
	if param.Info != "" {
		query = query.Where("(name LIKE ? OR app_id LIKE ?)",
			"%"+param.Info+"%",
			"%"+param.Info+"%")
	}

	// 单次查询获取数据和总数（优化性能）
	err := query.
		Count(&total). // 先获取总数
		Limit(param.PageSize).
		Offset(offset).
		Order("id DESC").
		Find(&list).Error

	// 错误处理（包含无记录情况）
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, 0, err
	}

	// 当无记录时返回空列表和0总数
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return []App{}, 0, nil
	}

	return list, total, nil
}

// --- 业务逻辑：租户管理 ---

// @brief http代理服务器类型
var AppManagerHandler *AppManager

func init() {
	AppManagerHandler = NewAppManager() //加载dao层的时候，自动初始化
}

type AppManager struct {
	AppMap   map[string]*App
	AppSlice []*App
	Locker   sync.RWMutex
	init     sync.Once //单例模式，只初始化一次
	err      error     //错误信息
}

// ​​缓存更新机制缺失​​：当数据库中的服务配置更新后，内存中的缓存不会自动刷新。
// ​​长期运行问题​​：服务启动后，除非重启，否则缓存的服务数据不会更新。
// TODO 将所有的Loadonce更新，使用redis来缓存数据，每次mysql的数据更新，刷新redis缓存
// 我将为您设计一个完整的Redis缓存同步方案，确保服务数据在MySQL更新后能及时刷新Redis缓存。这个方案结合了主动更新和被动通知机制，保证数据一致性
func NewAppManager() *AppManager {
	return &AppManager{
		AppMap:   map[string]*App{}, //字面常量初始化，等价于make空的map
		AppSlice: []*App{},
		Locker:   sync.RWMutex{},
		init:     sync.Once{},
	}
}

// @brief 只执行一次加载
func (am *AppManager) LoadOnce() error {

	am.init.Do(
		func() {

			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			tx, err := lib.GetGormPool("default")
			if err != nil { //拉取数据库连接池
				am.err = err
				return
			}
			params := &dto.AppListInput{PageNo: 1, PageSize: 99999}
			//基于AppDetail的api，拉取服务信息
			AppInfo := &App{}
			list, _, err := AppInfo.PageList(ctx, tx, params)
			am.Locker.Lock() //map不是线程安全的，必须加锁
			for _, listItem := range list {
				tmpItem := listItem //局部作用域，更安全

				am.AppMap[listItem.AppID] = &tmpItem
				am.AppSlice = append(am.AppSlice, &tmpItem) //添加到切片里
			}
			am.Locker.Unlock()
		},
	)
	return am.err
}

// @brief 只执行一次加载
func (am *AppManager) GetAppList() []*App {

	return am.AppSlice
}
