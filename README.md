# pipeline-dag

CI 流水线 DSL 解析与 DAG 调度引擎（纯标准库实现，无第三方依赖）。

读取一份简单的流水线描述文件，构建**有向无环图（DAG）**，完成：

- **DSL 解析**：`job <name> [needs <a> <b> ...]` 声明任务及其依赖
- **环检测**：依赖成环时报错（含自依赖）
- **拓扑排序**：给出满足依赖顺序的执行序列
- **并行分层（调度）**：按"波次"划分可同时执行的任务

## 用法

```bash
go run . example/pipeline.txt
```

文件格式示例：

```
# 注释以 # 开头
job compile
job lint needs compile
job test needs compile
job build needs lint test
job deploy needs build
```

不传参数会打印用法并以退出码 2 退出（受控错误，非崩溃）。

## 实现说明

- `internal/dsl`：DSL 解析（重复定义 / 未知依赖 / 自依赖均受控报错）
- `internal/dag`：图构建、环检测、拓扑排序、并行分层
- `internal/scheduler`：调度计划聚合（每一层内的任务互不依赖）
