package service

import (
	"context"
	"errors"
	"fmt"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"

	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
)

type MenuService struct {
	adminV1.MenuServiceHTTPServer

	log *bLogger.Helper

	menuRepo *data.MenuRepo
}

func NewMenuService(ctx *bootstrap.Context, menuRepo *data.MenuRepo) *MenuService {
	svc := &MenuService{
		log:      ctx.NewLoggerHelper("menu/service/admin-service"),
		menuRepo: menuRepo,
	}

	svc.init()

	return svc
}

func (s *MenuService) init() {
	ctx := viewer.WithSystemContext(context.Background())
	if count, _ := s.menuRepo.Count(ctx, nil); count == 0 {
		// 播种失败必须带出原始错误（不吞错铁律）：此前 `_ =` 吞掉后 fresh 库
		// 只播种出前缀行（32/62）且无任何日志线索。
		if err := s.createDefaultMenus(ctx); err != nil {
			s.log.Errorf(ctx, "create default menus failed: %v", err)
		}
	}

	// 种子是带显式 ID 插入的，PG 的 identity 序列不会因此前进；不对齐的话
	// 「新建菜单」与菜单同步的新增分支必撞 sys_menus_pkey（HTTP 500）。
	// 放在 count==0 守卫之外：已部署实例的序列同样落后，需要每次启动自愈。
	if err := s.menuRepo.AlignIdentitySequence(ctx); err != nil {
		s.log.Errorf(ctx, "菜单 id 序列对齐失败: %v", err)
	}
}

func (s *MenuService) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListMenuResponse, error) {
	ret, err := s.menuRepo.List(ctx, req, false)
	if err != nil {

		return nil, err
	}

	return ret, nil
}

func (s *MenuService) Get(ctx context.Context, req *permissionV1.GetMenuRequest) (*permissionV1.Menu, error) {
	ret, err := s.menuRepo.Get(ctx, req)
	if err != nil {

		return nil, err
	}

	return ret, nil
}

func (s *MenuService) Create(ctx context.Context, req *permissionV1.CreateMenuRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	// 菜单是全局定义（影响全平台前端展示），租户操作者不可增删改。
	if err = requirePlatformAdmin(ctx, s.log, "menu management"); err != nil {
		return nil, err
	}

	if err = s.menuRepo.Create(ctx, req); err != nil {

		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *MenuService) Update(ctx context.Context, req *permissionV1.UpdateMenuRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	// 与 Create 同口径：全局菜单仅平台管理员可改。
	if err = requirePlatformAdmin(ctx, s.log, "menu management"); err != nil {
		return nil, err
	}

	if err = s.menuRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *MenuService) Delete(ctx context.Context, req *permissionV1.DeleteMenuRequest) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.OperatorId = trans.Ptr(operator.UserId)

	if err := requirePlatformAdmin(ctx, s.log, "menu management"); err != nil {
		return nil, err
	}

	if err := s.menuRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// SyncMenus 同步菜单：将前端推送的路由树按模式合并进数据库。
// REPLACE（缺省）= 清空重建（菜单 ID 全变，角色授权失效）；MERGE = 按全路径增量合并（保留 ID 与角色授权）。
// 两模式均在单个事务内执行（见 MenuRepo.SyncMenus）。
func (s *MenuService) SyncMenus(ctx context.Context, req *permissionV1.SyncMenusRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 菜单同步是平台级运维操作（REPLACE 会清空重建全平台菜单），仅平台管理员。
	if err = requirePlatformAdmin(ctx, s.log, "menu management"); err != nil {
		return nil, err
	}

	count, err := s.menuRepo.SyncMenus(ctx, req.GetItems(), req.GetMode(), operator.UserId)
	if err != nil {
		return nil, err
	}

	s.log.Infof(ctx, "sync menus success, mode: %s, total: %d", req.GetMode().String(), count)

	return &emptypb.Empty{}, nil
}

func (s *MenuService) createDefaultMenus(ctx context.Context) error {
	// 种子清单存在"父行定义在子行之后"的编排（如 id130 MonitorManagement 定义在
	// 62 号位，其子菜单在 33/43/44/50 号位）——FK 约束下按清单序直插会在中途撞
	// parent 缺失而中止，fresh 库只播种出前缀行（2026-12-29 实测 32/62，且
	// init() 吞错无感知）。这里按拓扑序补齐：每轮插入"父已就位"的行，无进展
	// 且有剩余即报错（悬空 ParentId 的种子是数据问题，fail-loud）。
	pending := make([]*permissionV1.Menu, 0, len(constants.DefaultMenus))
	for _, m := range constants.DefaultMenus {
		// ComponentToModule 对 BasicLayout/未归类组件返回 UNSPECIFIED：
		// proto 枚举零值经 converter 落成 "NUL" 撞 ent 枚举校验
		//（SetNillable 需零值守卫），BasicLayout 目录行的 module 留 NULL。
		if mod := constants.ComponentToModule(m.GetComponent()); mod != identityV1.Module_MODULE_UNSPECIFIED {
			m.Module = trans.Ptr(mod)
		} else {
			m.Module = nil
		}
		pending = append(pending, m)
	}

	seeded := make(map[int64]bool, len(pending))
	var failed []error
	for len(pending) > 0 {
		rest := pending[:0]
		progressed := false
		for _, m := range pending {
			parentReady := m.GetParentId() == 0 || seeded[m.GetParentId()]
			if !parentReady {
				rest = append(rest, m)
				continue
			}
			if err := s.menuRepo.Create(ctx, &permissionV1.CreateMenuRequest{Data: m}); err != nil {
				// 单条失败不中止整批（一条坏种子不应饿死其余 61 行）：
				// 带出条目身份与原始错误，最终 errors.Join 汇总上抛。
				s.log.Errorf(ctx, "create default menu [%d %s] err: %v", m.GetId(), m.GetName(), err)
				failed = append(failed, fmt.Errorf("menu [%d %s]: %w", m.GetId(), m.GetName(), err))
				continue
			}
			seeded[m.GetId()] = true
			progressed = true
		}
		if !progressed {
			ids := make([]int64, 0, len(rest))
			for _, m := range rest {
				ids = append(ids, m.GetId())
			}
			failed = append(failed, fmt.Errorf("default menus stuck without parents: %v", ids))
			break
		}
		pending = rest
	}
	return errors.Join(failed...)
}
