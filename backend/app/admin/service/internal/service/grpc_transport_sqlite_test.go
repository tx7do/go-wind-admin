package service

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-admin/api/gen/go/dict/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"github.com/tx7do/go-utils/trans"
	"go-wind-admin/pkg/middleware/auth"
)

// gRPC 传输层契约测试（bufconn 进程内打样）。
//
// 背景：本服务生产只挂 HTTP（grpc-gateway 的 RegisterXxxServiceHTTPServer），
// 没有 gRPC server，也没有 dial 外部 gRPC 上游——因此不存在"要 mock 的 gRPC 客户端"。
// 但 proto 生成的 *_grpc.pb.go 客户端与我们的服务实现之间仍有一条隐式契约：
// 服务方法签名必须与 gRPC Server 接口逐一对齐。本测试用
//
//	桥接 struct（嵌入 UnimplementedXxxServiceServer 补齐 mustEmbed 私有方法）
//	→ 真 gRPC server（bufconn，无网络栈）
//	→ 生成的 XxxServiceClient 走真 protobuf 序列化往返
//
// 把这条契约钉住：任何一侧签名漂移（proto 重新生成后参数/返回类型变化）都会让
// 桥接 struct 编译失败或断言失败，而不是等到运行期才发现。

// grpcLanguageBridge 用 Unimplemented 嵌入补齐 gRPC 接口的 mustEmbed 私有方法，
// 其余方法逐个显式委托给真实服务实现——不能靠嵌入直接提升：Unimplemented 与
// *LanguageService 各自提供同名方法会产生 ambiguous selector 编译错误。
type grpcLanguageBridge struct {
	adminV1.UnimplementedLanguageServiceServer
	*LanguageService
}

func (b *grpcLanguageBridge) List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListLanguageResponse, error) {
	return b.LanguageService.List(ctx, req)
}

func (b *grpcLanguageBridge) Get(ctx context.Context, req *dictV1.GetLanguageRequest) (*dictV1.Language, error) {
	return b.LanguageService.Get(ctx, req)
}

func (b *grpcLanguageBridge) Create(ctx context.Context, req *dictV1.CreateLanguageRequest) (*emptypb.Empty, error) {
	return b.LanguageService.Create(ctx, req)
}

func (b *grpcLanguageBridge) Update(ctx context.Context, req *dictV1.UpdateLanguageRequest) (*emptypb.Empty, error) {
	return b.LanguageService.Update(ctx, req)
}

func (b *grpcLanguageBridge) Delete(ctx context.Context, req *dictV1.DeleteLanguageRequest) (*emptypb.Empty, error) {
	return b.LanguageService.Delete(ctx, req)
}

func (b *grpcLanguageBridge) BatchCreate(ctx context.Context, req *dictV1.BatchCreateLanguagesRequest) (*emptypb.Empty, error) {
	return b.LanguageService.BatchCreate(ctx, req)
}

// newGrpcTestServerForService 在 bufconn 上起真 gRPC server 并返回生成的客户端。
func newGrpcTestServerForService(t *testing.T, register func(registrar grpc.ServiceRegistrar)) adminV1.LanguageServiceClient {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)
	grpcSrv := grpc.NewServer(
		// 模拟生产 JWT 认证中间件：真实部署里 auth 拦截器把令牌载荷写进 context，
		// 这里直接注入系统操作人载荷，与 pkg/middleware/auth 解出的上下文同构。
		grpc.ChainUnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			// 与测试环境其余用例一致：系统 viewer 先入 context，认证载荷再叠上去。
			return handler(auth.NewContext(enttest.NewSystemContext(ctx), &authenticationV1.UserTokenPayload{
				UserId:          7,
				IsPlatformAdmin: trans.Ptr(true),
			}), req)
		}),
	)
	register(grpcSrv)
	go func() {
		_ = grpcSrv.Serve(lis) // 测试结束时 Stop() 会触发返回，Serve 错误无需断言
	}()
	t.Cleanup(grpcSrv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return adminV1.NewLanguageServiceClient(conn)
}

// TestGrpcTransport_LanguageServiceRoundTripViaBufconn 用生成的 gRPC 客户端经 bufconn
// 调用真实服务实现：Create → List → Get 全链路 protobuf 序列化往返。
func TestGrpcTransport_LanguageServiceRoundTripViaBufconn(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := &LanguageService{
		log:          bLogger.NewHelper(bLogger.NopLogger()),
		languageRepo: data.NewLanguageRepoForTest(entClient),
	}
	ctx := enttest.NewSystemContext(context.Background())
	svc.init()

	client := newGrpcTestServerForService(t, func(reg grpc.ServiceRegistrar) {
		adminV1.RegisterLanguageServiceServer(reg, &grpcLanguageBridge{LanguageService: svc})
	})

	// 经 gRPC wire 创建一条语言
	_, err := client.Create(ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{
			LanguageName: trans.Ptr("gRPC 线上创建"),
			LanguageCode: trans.Ptr("grpc-RT"),
		},
	})
	require.NoError(t, err, "经 bufconn gRPC 调用 Create 应成功")

	// List 走分页请求（nil PagingRequest = 全量），protobuf 往返后字段不丢
	listResp, err := client.List(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1), "List 应至少含播种+新增的语言")

	// 按 code 定位刚创建的行，验证序列化往返保真
	var created *dictV1.Language
	for _, item := range listResp.GetItems() {
		if item.GetLanguageCode() == "grpc-RT" {
			created = item
			break
		}
	}
	require.NotNil(t, created, "List 往返后应能找到经 gRPC 创建的语言")
	require.Equal(t, "gRPC 线上创建", created.GetLanguageName(), "protobuf 往返不应丢失字段")

	// Get 单条详情
	got, err := client.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
	require.Equal(t, "grpc-RT", got.GetLanguageCode())

	// 删除后再 Get 应报错（生成错误经 gRPC wire 传回仍是可识别 error）
	_, err = client.Delete(ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)

	deadCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = client.Get(deadCtx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: created.GetId()}})
	require.Error(t, err, "已删除的语言 Get 应返回错误")
}

// TestGrpcTransport_LanguageServiceBridgeRejectsNilId 桥接后服务自身的参数校验
// 经 gRPC wire 依然生效（错误对象跨 wire 变成 status error 但不应是 panic/断连）。
func TestGrpcTransport_LanguageServiceBridgeRejectsNilId(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := &LanguageService{
		log:          bLogger.NewHelper(bLogger.NopLogger()),
		languageRepo: data.NewLanguageRepoForTest(entClient),
	}
	ctx := enttest.NewSystemContext(context.Background())
	svc.init()

	client := newGrpcTestServerForService(t, func(reg grpc.ServiceRegistrar) {
		adminV1.RegisterLanguageServiceServer(reg, &grpcLanguageBridge{LanguageService: svc})
	})

	_, err := client.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: 0}})
	require.Error(t, err, "id=0 应被服务校验拒绝")

	_, err = client.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: 99999}})
	require.Error(t, err, "不存在的 id 应返回错误而非 panic")
}

// 编译期断言：桥接 struct 必须满足生成代码的 gRPC Server 接口。
// 这行保证了"我们的服务实现 + Unimplemented 嵌入"与 gRPC 契约不漂移。
var _ adminV1.LanguageServiceServer = (*grpcLanguageBridge)(nil)
