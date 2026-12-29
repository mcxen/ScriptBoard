# Shared readout · 数据中心演示

从仓库根目录运行 `go run ./src/cmd/sba pack -in examples/sba/data-center-readout -out readout.sba` 并将它拖入支持 SBA v1 的宿主。菜单和 Card 显示 30。现有数据中心可发现作者**明确声明**的 `readout-example.total.v1`；输入 `{"items":[10,20]}` 时得到 `{"amount":30}`。这是同一个纯函数，不是把 app 的数据库、实时视图或文件默认发布为服务。无需 SQLite、账号或远端请求。
