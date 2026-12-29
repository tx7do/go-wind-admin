// repo_testkit16.go 测试专用构造器（ForTest 契约：与生产构造器逐字段一致，
// 仅 log 换 NopLogger；entClient 由调用方传入）。编号 16 刻意跳过 15——
// 15 预留给并行的 data 层低覆盖批次，避免同批改动撞文件。
package data

import (
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	entCrud "github.com/tx7do/go-crud/entgo"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/leaverequest"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"
	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
)

// NewLeaveRequestRepoForTest 逐字段复刻 leave_request_repo.go 的 NewLeaveRequestRepo
//（log 换 NopLogger，含 repository 装配与 converter 注册），。
func NewLeaveRequestRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *LeaveRequestRepo {
	r := &LeaveRequestRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[demoV1.LeaveRequest, ent.LeaveRequest](),
		statusConverter: mapper.NewEnumTypeConverter[demoV1.LeaveStatus, leaverequest.Status](
			demoV1.LeaveStatus_name, demoV1.LeaveStatus_value,
		),
		leaveTypeConverter: mapper.NewEnumTypeConverter[demoV1.LeaveType, leaverequest.LeaveType](
			demoV1.LeaveType_name, demoV1.LeaveType_value,
		),
	}

	r.repository = entCrud.NewRepository[
		ent.LeaveRequestQuery, ent.LeaveRequestSelect,
		ent.LeaveRequestCreate, ent.LeaveRequestCreateBulk,
		ent.LeaveRequestUpdate, ent.LeaveRequestUpdateOne,
		ent.LeaveRequestDelete,
		predicate.LeaveRequest,
		demoV1.LeaveRequest, ent.LeaveRequest,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.leaveTypeConverter.NewConverterPair())

	return r
}
