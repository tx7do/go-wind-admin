// Package task 工作流超时扫描任务的系统级常驻定义。
package task

// WorkflowTimeoutScanTaskType 是工作流待办超时扫描任务的类型常量。
// 该任务为系统级常驻定时任务（不写入 sys_tasks 表），由 asynq 调度器按固定 cron 周期触发，
// handler 为 WorkflowTimeoutScheduler.AsyncTimeoutScan。
const WorkflowTimeoutScanTaskType = "workflow_timeout_scan"

// WorkflowTimeoutScanCronSpec 是工作流超时扫描的系统级 cron 表达式（每小时整点）。
// 该任务不进入 sys_tasks 表，规避 typeName 去重问题，由 NewAsynqServer 启动时注册。
const WorkflowTimeoutScanCronSpec = "0 * * * *"

// WorkflowTimeoutScanTaskData 工作流超时扫描任务的载荷（当前无参数）。
type WorkflowTimeoutScanTaskData struct{}
