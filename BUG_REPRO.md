# Bug 复现说明

## Bug 是什么

HTML 导出直接拼接体系名称、描述和请求携带的页眉页脚，运行时标记会改变页面结构并执行不应执行的内容。

## 如何触发

创建包含 HTML 标记的体系名称和描述，再通过导出请求携带页眉或页脚标记。访问 HTML 导出接口后，输入会原样出现在 HTML 文档中。

## 根因

1、`internal/handler/export_handler.go` 将请求中的标题、页眉和页脚直接写入导出模型，形成跨 HTTP 入口到导出服务的数据流。
2、`internal/model/currency_system.go` 增加了多个承载运行时导出文本的字段，但没有在模型边界建立安全编码约束。
3、`internal/service/export_service.go` 的 `ExportService.Export` 在 HTML 生成过程中直接拼接名称、描述、标题、页眉和页脚，没有统一的 HTML 转义边界。
4、外部输入因此被当作 HTML 结构而不是文本输出，导致页面结构可被改变并可能触发脚本；表格、JSON 和文本格式则不应被同一修复误伤。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestHTMLExportEscapesRuntimeContent$' -count=1
go test ./internal/handler -v -run '^TestTextExportRegression$' -count=1
```

## 错误信息

HTML 导出测试检测到运行时标记未被转义并失败；文本导出回归用例通过。

## 错误堆栈

```text
=== RUN   TestHTMLExportEscapesRuntimeContent
    export_html_test.go:65: HTML export emitted unescaped runtime markup: <!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title><b>title</b> <system-name></title>...
--- FAIL: TestHTMLExportEscapesRuntimeContent (0.01s)
FAIL
FAIL	currency-generator/internal/handler	0.484s
```
