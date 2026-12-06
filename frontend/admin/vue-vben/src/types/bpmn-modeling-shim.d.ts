/**
 * bpmn-js Modeling 类型 stub：@go-wind/flow-designer-core 的 designer.d.ts
 * 引用 `bpmn-js/lib/features/modeling/Modeling`，而 diagram-js 以 .ts 源码
 * 随包发布——bundler 解析优先 .ts，把整个 diagram-js 源码卷进 typecheck，
 * 在本仓 verbatimModuleSyntax 下报 TS1484（ele 无该开关所以不发病）。
 * 宿主只用 FlowDesigner 的 getDocument/getXML，Modeling 内部结构无需真实
 * 类型——以空类 stub 掐断整条 bpmn-js→diagram-js 类型链。
 */
declare class Modeling {
  // stub：仅占位，宿主不直接消费该类型
}

export default Modeling;
