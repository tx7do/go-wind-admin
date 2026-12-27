module go-wind-admin

go 1.26.11

require (
	entgo.io/ent v0.14.6
	github.com/alicebob/miniredis/v2 v2.39.0
	github.com/envoyproxy/protoc-gen-validate v1.3.3
	github.com/expr-lang/expr v1.17.8
	github.com/getkin/kin-openapi v0.149.0
	github.com/glebarez/sqlite v1.11.0
	github.com/go-kratos/kratos/v2 v2.9.2
	github.com/go-sql-driver/mysql v1.11.0
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/google/gnostic v0.7.1
	github.com/hibiken/asynq v0.26.0
	github.com/jackc/pgx/v5 v5.14.0
	github.com/jinzhu/copier v0.4.0
	github.com/jinzhu/inflection v1.0.0
	github.com/lib/pq v1.12.3
	github.com/mileusna/useragent v1.3.5
	github.com/minio/minio-go/v7 v7.3.0
	github.com/pquerna/otp v1.5.0
	github.com/redis/go-redis/v9 v9.24.1
	github.com/sashabaranov/go-openai v1.41.2
	github.com/stretchr/testify v1.12.1
	github.com/tx7do/go-crud/api v0.0.7
	github.com/tx7do/go-crud/entgo v0.2.6
	github.com/tx7do/go-crud/gorm v0.2.1
	github.com/tx7do/go-crud/pagination v0.1.0
	github.com/tx7do/go-crud/viewer v0.0.9
	github.com/tx7do/go-scripts v0.2.0
	github.com/tx7do/go-scripts/javascript v0.0.10
	github.com/tx7do/go-scripts/lua v0.0.13
	github.com/tx7do/go-utils v1.1.46
	github.com/tx7do/go-utils/aggregator v0.0.5
	github.com/tx7do/go-utils/captcha v0.0.4
	github.com/tx7do/go-utils/copierutil v0.0.8
	github.com/tx7do/go-utils/crypto v0.0.6
	github.com/tx7do/go-utils/doctext v0.1.0
	github.com/tx7do/go-utils/eventbus v0.1.0
	github.com/tx7do/go-utils/fieldperm v0.1.0
	github.com/tx7do/go-utils/geoip v1.1.8
	github.com/tx7do/go-utils/id v0.0.7
	github.com/tx7do/go-utils/jwtutil v0.0.5
	github.com/tx7do/go-utils/mailer v0.1.1
	github.com/tx7do/go-utils/mapper v0.0.4
	github.com/tx7do/go-utils/netutil v0.2.0
	github.com/tx7do/go-utils/notify v0.0.6
	github.com/tx7do/go-utils/password v0.1.0
	github.com/tx7do/go-utils/sqlutil v0.1.0
	github.com/tx7do/go-wind v0.0.3
	github.com/tx7do/go-wind-flow v0.2.1
	github.com/tx7do/go-wind-flow/contrib/exprlang v0.0.0-20261104015217-ed1408dda3a7
	github.com/tx7do/go-wind-plugins/ai/openai v0.0.1
	github.com/tx7do/go-wind-toolkit/protoc-gen-go-redact v0.0.0-20260831125122-5bb4931991b2
	github.com/tx7do/kratos-authn v1.1.11
	github.com/tx7do/kratos-authn/engine/jwt v1.1.11
	github.com/tx7do/kratos-authz v1.1.8
	github.com/tx7do/kratos-authz/middleware v1.1.13
	github.com/tx7do/kratos-bootstrap/api v0.0.45
	github.com/tx7do/kratos-bootstrap/bootstrap v0.1.17
	github.com/tx7do/kratos-bootstrap/cache/redis v0.1.2
	github.com/tx7do/kratos-bootstrap/database/ent v0.1.6
	github.com/tx7do/kratos-bootstrap/logger v0.1.3
	github.com/tx7do/kratos-bootstrap/oss/minio v0.1.3
	github.com/tx7do/kratos-bootstrap/rpc v0.1.4
	github.com/tx7do/kratos-bootstrap/transport/asynq v0.0.7
	github.com/tx7do/kratos-bootstrap/transport/sse v0.0.5
	github.com/tx7do/kratos-swagger-ui v0.0.1
	github.com/tx7do/kratos-transport/transport/asynq v1.3.14
	github.com/tx7do/kratos-transport/transport/sse v1.3.8
	github.com/xuri/excelize/v2 v2.9.1
	github.com/yuin/gopher-lua v1.1.2
	go.opentelemetry.io/otel/trace v1.48.0
	google.golang.org/genproto v0.0.0-20261221170044-6871568f69e5
	google.golang.org/genproto/googleapis/api v0.0.0-20261221170044-6871568f69e5
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
	gorm.io/datatypes v1.2.7
	gorm.io/gorm v1.31.2
	modernc.org/sqlite v1.64.0
)

require (
	github.com/apache/arrow-go/v18 v18.9.0 // indirect
	github.com/chromedp/cdproto v0.157.8 // indirect
	github.com/chromedp/chromedp v0.21.0 // indirect
	github.com/go-json-experiment/json v0.0.0-20260213210345-44df1a37e875 // indirect
	github.com/pandatix/go-abnf v0.6.0 // indirect
	github.com/tx7do/go-crud/vector v0.0.1 // indirect
	github.com/tx7do/kratos-authz/engine/casbin v1.1.12 // indirect
	github.com/tx7do/kratos-authz/engine/opa v1.1.15 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
)

require (
	ariga.io/atlas v1.3.0 // indirect
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20260825204119-511051f7f437.2 // indirect
	buf.build/go/protovalidate v1.4.0 // indirect
	cel.dev/cel-go v0.32.0 // indirect
	cel.dev/expr v0.25.3 // indirect
	cloud.google.com/go v0.123.0 // indirect
	cloud.google.com/go/auth v0.24.8 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.1 // indirect
	cloud.google.com/go/bigquery v1.87.0 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	cloud.google.com/go/iam v1.16.0 // indirect
	dario.cat/mergo v1.0.2 // indirect
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/ClickHouse/ch-go v0.76.0 // indirect
	github.com/ClickHouse/clickhouse-go/v2 v2.53.0 // indirect
	github.com/HuaweiCloudDeveloper/gaussdb-go v1.0.0-rc1 // indirect
	github.com/XSAM/otelsql v0.44.0 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/agnivade/levenshtein v1.2.1 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	github.com/apache/arrow/go/v15 v15.0.2 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/apparentlymart/go-textseg/v17 v17.0.1 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/bmatcuk/doublestar v1.3.4 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.0 // indirect
	github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc // indirect
	github.com/bwmarrin/snowflake v0.3.0 // indirect
	github.com/casbin/casbin/v2 v2.135.0 // indirect
	github.com/casbin/govaluate v1.10.0 // indirect
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/dlclark/regexp2/v2 v2.6.0 // indirect
	github.com/dop251/goja v0.0.0-20260806115107-493f22071ef6 // indirect
	github.com/dop251/goja_nodejs v0.0.0-20260212111938-1f56ff5bcf14 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/glebarez/go-sqlite v1.23.0 // indirect
	github.com/go-faster/city v1.0.1 // indirect
	github.com/go-faster/errors v0.8.0 // indirect
	github.com/go-kratos/aegis v0.2.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-openapi/inflect v1.0.0 // indirect
	github.com/go-openapi/jsonpointer v1.0.0 // indirect
	github.com/go-playground/form/v4 v4.3.1 // indirect
	github.com/go-sourcemap/sourcemap v2.1.4+incompatible // indirect
	github.com/go-test/deep v1.0.8 // indirect
	github.com/gobwas/glob v0.2.3 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/golang-sql/civil v0.0.0-20220223132316-b832511892a9 // indirect
	github.com/golang-sql/sqlexp v0.1.0 // indirect
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
	github.com/google/flatbuffers v26.12.11+incompatible // indirect
	github.com/google/gnostic-models v0.7.3 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261016150608-1facf8f91b50 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/google/subcommands v1.2.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.27.1 // indirect
	github.com/gorilla/handlers v1.5.2 // indirect
	github.com/gorilla/mux v1.8.1 // indirect
	github.com/graph-gophers/dataloader/v7 v7.1.3 // indirect
	github.com/grpc-ecosystem/go-grpc-middleware v1.4.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.30.0 // indirect
	github.com/hashicorp/go-version v1.9.0 // indirect
	github.com/hashicorp/hcl/v2 v2.24.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/klauspost/crc32 v1.3.0 // indirect
	github.com/ledongthuc/pdf v0.0.0-20260907135840-6c8c28e0e8a0 // indirect
	github.com/lestrrat-go/blackmagic v1.0.4 // indirect
	github.com/lestrrat-go/dsig v1.2.1 // indirect
	github.com/lestrrat-go/dsig-secp256k1 v1.0.0 // indirect
	github.com/lestrrat-go/httpcc v1.0.1 // indirect
	github.com/lestrrat-go/httprc/v3 v3.0.5 // indirect
	github.com/lestrrat-go/jwx/v3 v3.0.13 // indirect
	github.com/lestrrat-go/option/v2 v2.0.0 // indirect
	github.com/lithammer/shortuuid/v4 v4.3.0 // indirect
	github.com/lufia/plan9stats v0.0.0-20260802145828-341c2f0c90b5 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.28 // indirect
	github.com/mattn/go-sqlite3 v1.14.55 // indirect
	github.com/microsoft/go-mssqldb v1.12.0 // indirect
	github.com/minio/crc64nvme v1.1.1 // indirect
	github.com/minio/md5-simd v1.1.2 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/mojocn/base64Captcha v1.3.8 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/ncruces/go-strftime v1.2.2 // indirect
	github.com/oasdiff/yaml v0.1.1 // indirect
	github.com/oasdiff/yaml3 v0.0.14 // indirect
	github.com/olekukonko/cat v0.0.0-20250911104152-50322a0618f6 // indirect
	github.com/olekukonko/errors v1.3.0 // indirect
	github.com/olekukonko/ll v0.1.8 // indirect
	github.com/olekukonko/tablewriter v1.1.4 // indirect
	github.com/open-policy-agent/opa v1.15.2 // indirect
	github.com/openzipkin/zipkin-go v0.4.3 // indirect
	github.com/oschwald/geoip2-golang v1.13.0 // indirect
	github.com/oschwald/maxminddb-golang v1.13.1 // indirect
	github.com/paulmach/orb v0.15.0 // indirect
	github.com/philhofer/fwd v1.2.0 // indirect
	github.com/pierrec/lz4/v4 v4.2.0 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/power-devops/perfstat v0.0.0-20260805114148-88456608a4f6 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.75.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/rcrowley/go-metrics v0.0.0-20250401214520-65e299d6c5c9 // indirect
	github.com/redis/go-redis/extra/rediscmd/v9 v9.22.0 // indirect
	github.com/redis/go-redis/extra/redisotel/v9 v9.22.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/richardlehane/mscfb v1.0.4 // indirect
	github.com/richardlehane/msoleps v1.0.4 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	github.com/rs/xid v1.6.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/segmentio/ksuid v1.0.4 // indirect
	github.com/shirou/gopsutil/v3 v3.24.5 // indirect
	github.com/shoenig/go-m1cpu v0.2.2 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/sony/sonyflake v1.3.0 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/swaggest/swgui v1.8.5 // indirect
	github.com/tchap/go-patricia/v2 v2.3.3 // indirect
	github.com/tengattack/gluacrypto v0.0.0-20240324200146-54b58c95c255 // indirect
	github.com/tiendc/go-deepcopy v1.6.0 // indirect
	github.com/tinylib/msgp v1.6.4 // indirect
	github.com/tjfoc/gmsm v1.4.1 // indirect
	github.com/tklauser/go-sysconf v0.4.0 // indirect
	github.com/tklauser/numcpus v0.12.0 // indirect
	github.com/tx7do/go-crud/audit v0.0.4 // indirect
	github.com/tx7do/go-crud/cache v0.0.2 // indirect
	github.com/tx7do/go-scripts/hostmodule v0.0.3
	github.com/tx7do/go-utils/auditutil v0.3.0
	github.com/tx7do/go-utils/authorizer v0.1.0
	github.com/tx7do/go-utils/converter v0.2.0
	github.com/tx7do/go-utils/ossutil v0.1.0
	github.com/tx7do/go-utils/printrender v0.1.1
	github.com/tx7do/go-wind-plugins/encoding v0.0.1 // indirect
	github.com/tx7do/go-wind-plugins/encoding/json v0.0.1 // indirect
	github.com/tx7do/kratos-bootstrap/config v0.2.3 // indirect
	github.com/tx7do/kratos-bootstrap/registry v0.2.3 // indirect
	github.com/tx7do/kratos-bootstrap/tracer v0.1.5 // indirect
	github.com/tx7do/kratos-transport/broker v1.3.3 // indirect
	github.com/tx7do/kratos-transport/tracing v1.1.2 // indirect
	github.com/tx7do/kratos-transport/transport v1.3.4 // indirect
	github.com/tx7do/kratos-transport/transport/keepalive v1.3.5 // indirect
	github.com/vadv/gopher-lua-libs v0.8.0 // indirect
	github.com/valyala/fastjson v1.6.10 // indirect
	github.com/vearutop/statigz v1.5.0 // indirect
	github.com/vektah/gqlparser/v2 v2.5.32 // indirect
	github.com/wenlng/go-captcha/v2 v2.0.5 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20190905194746-02993c407bfb // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
	github.com/xuri/efp v0.0.1 // indirect
	github.com/xuri/nfp v0.0.1 // indirect
	github.com/yashtewari/glob-intersection v0.2.0 // indirect
	github.com/yuin/gluamapper v0.0.0-20150323120927-d836955830e7 // indirect
	github.com/yusufpapurcu/wmi v1.2.4 // indirect
	github.com/zclconf/go-cty v1.19.0 // indirect
	github.com/zclconf/go-cty-yaml v1.2.0 // indirect
	github.com/zeebo/xxh3 v1.2.1 // indirect
	go.einride.tech/aip v0.87.0 // indirect
	go.mongodb.org/mongo-driver/v2 v2.11.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.73.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.46.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.46.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.46.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.46.0 // indirect
	go.opentelemetry.io/otel/exporters/zipkin v1.45.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/proto/otlp v1.11.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/exp v0.0.0-20261221221335-b60be12c2001 // indirect
	golang.org/x/image v0.40.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	google.golang.org/api v0.319.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	gopkg.in/cenkalti/backoff.v1 v1.1.0 // indirect
	gopkg.in/ini.v1 v1.67.3 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	gorm.io/driver/bigquery v1.2.1 // indirect
	gorm.io/driver/clickhouse v0.7.0 // indirect
	gorm.io/driver/gaussdb v0.1.0 // indirect
	gorm.io/driver/mysql v1.6.0 // indirect
	gorm.io/driver/postgres v1.6.3 // indirect
	gorm.io/driver/sqlite v1.6.0 // indirect
	gorm.io/driver/sqlserver v1.6.4 // indirect
	gorm.io/plugin/dbresolver v1.6.2 // indirect
	gorm.io/plugin/opentelemetry v0.1.16 // indirect
	gorm.io/plugin/prometheus v0.1.0 // indirect
	layeh.com/gopher-luar v1.0.11 // indirect
	modernc.org/libc v1.83.5 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.2 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)
