本目录保留发布实际字节证据。大于 1 MiB 的原始或派生文本采用可逆 gzip 保存，未改变 CRLF、终端 padding 或正文；raw-compression.json 记录原始与存储双摘要，解压即可复核原始 artifact。sha256.json 覆盖实际 Git 文件，单独排除自身。原始云端 artifact 受留存期约束，来源 ID 与摘要见发布报告。
