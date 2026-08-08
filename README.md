# go-counter

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

## 用法

```bash
go run .              # 从标准输入读，敲完按 Ctrl+D（或 Ctrl+Z）结束
go run . a.txt        # 直接传一个文件路径，会去统计那个文件
cat a.txt | go run .  # 也支持管道
```

## 说明

- 完全用 Go 标准库，不依赖任何第三方包
- 字符数按 Unicode 码点算，中文也算一个
