package def

// 搜索请求预制包
import "time"

type FilePathReq struct {
	FilePath string `json:"file_path"`
}
type URLReq struct {
	URL string `json:"url"`
}
type OwnerReq32 struct {
	OwnerID int32 `json:"-" swagger:"name:ownerId;in:query;description:所有者ID;required:false;example:4001"` //所有者的 ID, 用于统一在各种只查询个人相关表单的查询中, 在逻辑层添加
}

func (o *OwnerReq32) SetOwner(id int32) {
	o.OwnerID = id
}

type OwnerReq64 struct {
	OwnerID int64 `json:"-" swagger:"name:ownerId;in:query;description:所有者ID;required:false;example:4001"` //所有者的 ID, 用于统一在各种只查询个人相关表单的查询中, 在逻辑层添加
}

func (o *OwnerReq64) SetOwner(id int64) {
	o.OwnerID = id
}

type OwnerReqStr struct {
	OwnerID string `json:"-" swagger:"name:ownerId;in:query;description:所有者ID;required:false;example:4001"` //所有者的 ID, 用于统一在各种只查询个人相关表单的查询中, 在逻辑层添加
}

func (o *OwnerReqStr) SetOwner(id string) {
	o.OwnerID = id
}

type ListReq struct {
	Page int `form:"page,default=1" swagger:"name:page;in:query;description:页码;required:false;default:1;minimum:1"`                 //页码
	Size int `form:"size,default=10" swagger:"name:size;in:query;description:每页数量;required:false;default:10;minimum:1;maximum:100"` //每页数量
}
type IDSReq struct {
	IDs []string `form:"id"`
}
type UserReq struct {
	UserID      *int64  `form:"userId" swagger:"name:userId;in:query;description:用户ID;required:false;example:4001"`                          //用户ID
	UserName    *string `form:"userName" swagger:"name:userName;in:query;description:用户名;required:false;example:王五"`                         //用户名
	UserUnionID *string `form:"userUnionId" swagger:"name:userUnionId;in:query;description:用户UnionID;required:false;example:union_user_000"` // 用户UnionID
}
type AuthReq struct {
	Username string `json:"username" swagger:"name:username;in:query;description:用户名;required:false;example:admin"` //用户名
	Password string `json:"password" swagger:"name:password;in:query;description:密码;required:false;example:123456"` //密码
}

// DateRangeReq 日期范围请求（yymmdd）
type DateRangeReq struct {
	StartDate   *string `form:"startDate" swagger:"name:startDate;in:query;description:开始日期（格式：yymmdd）;required:false;example:251101"` // 开始日期（格式：yymmdd）
	EndDate     *string `form:"endDate" swagger:"name:endDate;in:query;description:结束日期（格式：yymmdd）;required:false;example:251130"`     // 结束日期（格式：yymmdd）
	Date        *string `form:"date" swagger:"name:date;in:query;description:单个日期（格式：yymmdd，与日期范围二选一）;required:false;example:251119"`  // 单个日期（格式：yymmdd，与日期范围二选一）
	Today       *bool   `form:"today" swagger:"name:today;in:query;description:查询今天的;required:false;example:true"`                     // 查询今天的
	ThreeDays   *bool   `form:"threeDays" swagger:"name:threeDays;in:query;description:查询最近3天的;required:false;example:true"`           // 查询最近3天的
	SevenDays   *bool   `form:"sevenDays" swagger:"name:sevenDays;in:query;description:查询最近7天的;required:false;example:true"`           // 查询最近7天的
	FifteenDays *bool   `form:"fifteenDays" swagger:"name:fifteenDays;in:query;description:查询最近15天的;required:false;example:true"`      // 查询最近15天的
	ThirtyDays  *bool   `form:"thirtyDays" swagger:"name:thirtyDays;in:query;description:查询最近30天的;required:false;example:true"`        // 查询最近30天的
}

type TimeRangeReq struct {
	StartTime *string `form:"startTime" swagger:"name:startTime;in:query;description:开始时间（格式：yymmddHHMMSS）;required:false;example:251119000000"` // 开始时间（格式：yymmddHHMMSS）
	EndTime   *string `form:"endTime" swagger:"name:endTime;in:query;description:结束时间（格式：yymmddHHMMSS）;required:false;example:251119120000"`     // 结束时间（格式：yymmddHHMMSS）
}
type EnableReq struct {
	Enable bool `form:"enable" swagger:"name:enable;in:query;description:是否启用;required:false;example:true"` // 是否启用
}
type StatusReq struct {
	Status string `form:"status" swagger:"name:status;in:query;description:状态;required:false;example:enabled"` // 状态
}
type NameReq struct {
	Name string `params:"name"`
}
type KeywordReq struct {
	Keyword string `form:"keyword" swagger:"name:keyword;in:query;description:关键词;required:false;example:张三"` // 关键词
}

func (t *KeywordReq) Like() string {
	if t.Keyword == "" {
		return ""
	}
	return "%" + t.Keyword + "%"
}

type IdReq struct {
	Id int64 `params:"id"`
}
type UUIDReq struct {
	Id string `params:"id"`
}

func (t *DateRangeReq) GetTimeRange() (time.Time, time.Time) {
	startTime, _ := time.Parse("20060102150405", "00000000000000")
	endTime, _ := time.Parse("20060102150405", "30001231235959")
	if t.Today != nil && *t.Today {
		now := time.Now()
		startTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		endTime = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
		return startTime, endTime
	}
	// 处理日期范围
	if t.ThreeDays != nil && *t.ThreeDays {
		startTime = time.Now().AddDate(0, 0, -2)
		endTime = time.Now()
		return startTime, endTime
	}
	if t.SevenDays != nil && *t.SevenDays {
		startTime = time.Now().AddDate(0, 0, -6)
		endTime = time.Now()
		return startTime, endTime
	}
	if t.FifteenDays != nil && *t.FifteenDays {
		startTime = time.Now().AddDate(0, 0, -14)
		endTime = time.Now()
		return startTime, endTime
	}
	if t.ThirtyDays != nil && *t.ThirtyDays {
		startTime = time.Now().AddDate(0, 0, -29)
		endTime = time.Now()
		return startTime, endTime
	}
	if t.Date != nil {
		tt, err := time.Parse("20060102", *t.Date)
		if err == nil {
			startTime = tt
		}
		tt, err = time.Parse("20060102", *t.Date)
		if err == nil {
			endTime = tt.AddDate(0, 0, 1)
		}
		return startTime, endTime
	}
	if t.StartDate != nil {
		tt, err := time.Parse("20060102", *t.StartDate)
		if err == nil {
			startTime = tt
		}
	}
	if t.EndDate != nil {
		tt, err := time.Parse("20060102", *t.EndDate)
		if err == nil {
			endTime = tt
		}
	}
	return startTime, endTime
}
func (t *DateRangeReq) IsInRange(tm time.Time) bool {
	startTime, endTime := t.GetTimeRange()
	return tm.After(startTime) && tm.Before(endTime)
}

func (t *TimeRangeReq) IsInRange(tm time.Time) bool {
	startTime, endTime := t.GetTimeRange()
	return tm.After(startTime) && tm.Before(endTime)
}
func (t *TimeRangeReq) GetTimeRange() (time.Time, time.Time) {
	startTime, _ := time.Parse("20060102150405", "00000000000000")
	endTime, _ := time.Parse("20060102150405", "30001231235959")
	if t.StartTime != nil {
		tt, err := time.Parse("20060102150405", *t.StartTime)
		if err == nil {
			startTime = tt
		}
	}
	if t.EndTime != nil {
		tt, err := time.Parse("20060102150405", *t.EndTime)
		if err == nil {
			endTime = tt
		}
	}
	return startTime, endTime
}
