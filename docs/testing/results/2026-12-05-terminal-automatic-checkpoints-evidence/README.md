# 自动checkpoint本机证据

基线`0cf31a5f`；代码／边界见[报告](../2026-12-05-terminal-automatic-checkpoints.md)。所有输入是隔离fixture的公开合成数据，不是用户终端／Agent记录。未连接Windows、部署、推送或发布。

原根`/private/tmp/asd-v2-auto-view-20261205`。`evidence-*`为第一阶段，`evidence-final-*`为无回显通用修复后的完整最终门禁；两者不相加。33个冻结角色有别名与既有故障来源，不是33个本轮构建。109个自有Rust模块、正常／私有各218份prepared源与未改Cargo.lock保留来源摘要。

01/04/13/21/43/44为可核对RED；12/20/25/30/35/45/46及最终门禁为相应GREEN。11的旧Go临时提取失败、19的legacy行断言错误、31/33的共享Cargo缓存错误产物、37的错误Go目标保留为工具／构建失败，不伪装为产品根因。

结构字节与计数仅指所测条件；126B是单条完成通知含24B信封，不是完整画面。pool=0不是RSS或Windows资源结论。编译日志不是Windows执行、portable发布或8小时闲置验收。

附件为gzip原文；[index.json](index.json)记录每份压缩文件的大小及SHA256，解压例如`gzip -dc 文件.gz`。无原始生产终端输出、输入、剪贴板、认证信息或可用二进制。

| 文件 | 压缩bytes | SHA256 |
| --- | ---: | --- |
| [01-custody-red.log.gz](01-custody-red.log.gz) | 250 | `fbddcbe7eb9c9933da00275e20a73ae08cf12f854e8f55ba6eb83499533c6645` |
| [02-custody-green.log.gz](02-custody-green.log.gz) | 511 | `9114c85a2c639bf3688c68b42cbdce78b6b2a58cd40db3fe074f56e24e10e296` |
| [03-custody-green.log.gz](03-custody-green.log.gz) | 427 | `845f0d8ab841437b49de56b995e661b442442e5dc91f54d49d0f0dc26facf20e` |
| [04-notify-red.log.gz](04-notify-red.log.gz) | 222 | `2984edbbcfeda041ceedb8eb1c0e0c820d9b8d6397d82941bc2711d93f8b591b` |
| [05-notify-peer-green.log.gz](05-notify-peer-green.log.gz) | 218 | `fd966d1a66af19bd9221b54854753d0c70d1c661b8fdb67cd40a926d98793b57` |
| [06-base.log.gz](06-base.log.gz) | 82 | `1f5d69cd0f1516b6806cb71836b2212a33d361ba21a5689cb4f7c7fe41cc6b7e` |
| [07-prepare.log.gz](07-prepare.log.gz) | 79 | `c2add584bc71ca3c73e651df157bbe0787306a469cc4c6e8fed1425e2368bc96` |
| [08-fixture.log.gz](08-fixture.log.gz) | 81 | `fac83b7b4e86f9230104da704afa1dd016ffe4aa189e204cfb8753532d9418fd` |
| [09-peer-green.log.gz](09-peer-green.log.gz) | 454 | `ece686cdd479e5ff5a24e56b7a2424a3ad3af955c35cd783645797cd3bd3024c` |
| [10-native-build.log.gz](10-native-build.log.gz) | 2128 | `bc77b6eb20ff8b231cecb0b66f80537fca3739b7cd66cfe0c21d3be0808489de` |
| [11-custody-native-red.log.gz](11-custody-native-red.log.gz) | 93 | `5761a78cc9f5a2b6ada951ac66ba018e3cd4d4560e34de5e6640388958f48e1d` |
| [12-custody-native-green.log.gz](12-custody-native-green.log.gz) | 265 | `1255a3f60ffbe1831564034674bc6399103c31aabf1ffebdb4c71bac99d9d4b6` |
| [13-custody-native-red.log.gz](13-custody-native-red.log.gz) | 256 | `c21e826648aba75f86280ad42285be3893177eb274becf1aa531d1ba1b1a0abe` |
| [14-prepare-final.log.gz](14-prepare-final.log.gz) | 83 | `fec1a4b1c42bf2f198cd042803e1b9823d447790ceb070f040f227b4134e7b27` |
| [15-fixture-final.log.gz](15-fixture-final.log.gz) | 85 | `1bcf315c1ed12444491634484d24d8b948c70e0fc942b32103bc1a855e4e54be` |
| [16-native-final-build.log.gz](16-native-final-build.log.gz) | 1216 | `1ca2049b842834e6aec75c14074f675b2eb23ca968cfb4eea75910ef4f3ff697` |
| [17-notify-unit.log.gz](17-notify-unit.log.gz) | 390 | `fd5bea5193972017e751b07454413b6e83e44c28020d56993b0655d5c554607e` |
| [18-source-limits.log.gz](18-source-limits.log.gz) | 67 | `e95992fefb82ba24fdf0ea5cc75ba7ae09e18cf3ebf2c81d48c97008c6527b4b` |
| [19-notify-native.log.gz](19-notify-native.log.gz) | 350 | `fcb9c4232ddcf80d3c6bb2a11377aabf6957f8a8a4375cd4e5debce4c2296241` |
| [20-notify-native.log.gz](20-notify-native.log.gz) | 377 | `4a676f67f2b1a505c87728d106a05e576a248d04a8a00cee41ba4a78eaa9d937` |
| [21-notify-metadata-red.log.gz](21-notify-metadata-red.log.gz) | 238 | `670d0ff7392664c5b8d90b4ebefbe59b07cffc848e17de45580937122b294b3e` |
| [22-prepare-metadata.log.gz](22-prepare-metadata.log.gz) | 83 | `36829ffd3f4602e799eceb735ea1d1a5158512c4927d281378c625cd901dd13e` |
| [23-fixture-metadata.log.gz](23-fixture-metadata.log.gz) | 87 | `fb4eb18589326cdcd00e44a1028b70c64929598a9b153db8ed371cb9f4fe9e6f` |
| [24-native-metadata-build.log.gz](24-native-metadata-build.log.gz) | 1217 | `7432e4b48f8c00d2edd40513976eb5e89c8dd08159498e4472f6b7d31e2701d0` |
| [25-notify-metadata-native.log.gz](25-notify-metadata-native.log.gz) | 414 | `5f26f42970e656d77e7306893b950efa0492ab08199c1489a9cbd1ceec9de443` |
| [26-prepare-complete.log.gz](26-prepare-complete.log.gz) | 85 | `757e2e3cdc43f5f55ebbcf2ca15a9cc675d69ab2a50d97b4ff234f1be1a5f58f` |
| [27-fixture-complete.log.gz](27-fixture-complete.log.gz) | 86 | `b5cd4155f362c3eb5f9dc4a240b6a744c88131cb4750a8501eaf73a9f180e1b3` |
| [28-native-complete-build.log.gz](28-native-complete-build.log.gz) | 1217 | `c6916c9454e7d222a95fcaa7edc7bd56d9f153110f369965baf5121671f50f92` |
| [29-source-limits.log.gz](29-source-limits.log.gz) | 67 | `e95992fefb82ba24fdf0ea5cc75ba7ae09e18cf3ebf2c81d48c97008c6527b4b` |
| [30-notify-complete-native.log.gz](30-notify-complete-native.log.gz) | 632 | `3c65f0f8d488695b4d746dfea31af4556b0f542279f3565644612553b5cd091e` |
| [31-normal-native-build.log.gz](31-normal-native-build.log.gz) | 1158 | `37ab2e613f1c57ff56e07ba89d489b84a9e63e3b50af8ae6c014f25d58ee7242` |
| [32-windows-normal-build.log.gz](32-windows-normal-build.log.gz) | 486 | `8cb48b1c7d36c95535d9e03091ad37b0125f1aa59870b4b77eae29edaf9e2227` |
| [33-normal-registration-check.log.gz](33-normal-registration-check.log.gz) | 210 | `a858fde746f0c1347c78cc01a5e3b57d64b4666897a3a5b7d418137edfd1f286` |
| [34-normal-separated-build.log.gz](34-normal-separated-build.log.gz) | 2133 | `a28e2c78bdd4e51d6297225b57301220c14b9dc21d8b62db486fcf9a56b43685` |
| [35-normal-registration-green.log.gz](35-normal-registration-green.log.gz) | 169 | `af2d76e0050bdd58b8539d877adc9006d4572e77caa403b356f044ca3d1dd2bb` |
| [36-full-go-checks.log.gz](36-full-go-checks.log.gz) | 153 | `a18d86d6f69b624cb403616895544c1994866ba34e5b4000afa343035d20e719` |
| [37-go-windows-build.log.gz](37-go-windows-build.log.gz) | 151 | `4d8465f27abd635194cb95864be072212dfb1177c4234aef35b7350938bb891c` |
| [38-go-windows-build-correct-targets.log.gz](38-go-windows-build-correct-targets.log.gz) | 304 | `ed84760e0fd76809c1565a7d730b7df57fe4c6773e0813a8ba62edf66a8e3038` |
| [39-catalog-check.log.gz](39-catalog-check.log.gz) | 197 | `0821ee7acf8a6b1f740ac04013128f0a5143ea6ad3845aa9c1a23850bb4b7ba1` |
| [40-final-source-limits.log.gz](40-final-source-limits.log.gz) | 67 | `e95992fefb82ba24fdf0ea5cc75ba7ae09e18cf3ebf2c81d48c97008c6527b4b` |
| [41-final-catalog.log.gz](41-final-catalog.log.gz) | 197 | `0821ee7acf8a6b1f740ac04013128f0a5143ea6ad3845aa9c1a23850bb4b7ba1` |
| [42-final-diff.log.gz](42-final-diff.log.gz) | 20 | `9ceffb7310338057cfe71a4ae1e2c98d2c485d81cdef906532a801f457a38d64` |
| [43-input-receipt-red.log.gz](43-input-receipt-red.log.gz) | 312 | `9ae068dcf7c1df554fb426211e93aeb4c79ca82a3a68e0584194207f636bc749` |
| [44-native-noecho-red.log.gz](44-native-noecho-red.log.gz) | 233 | `c5f719a76760df88cecd8ab9a5051fc7adf6a7846fc1b368a62400faf22a277a` |
| [45-input-receipt-green.log.gz](45-input-receipt-green.log.gz) | 166 | `5c1860787fff7b8ef3ecba70fda67ee7b2a658d46673438606fc95297b1b7b7b` |
| [46-native-noecho-green.log.gz](46-native-noecho-green.log.gz) | 266 | `e21dc88fecbb78fee2080b97f97a85617917168d5442b5ba96bd02f2d62fef60` |
| [47-final-go-checks.log.gz](47-final-go-checks.log.gz) | 153 | `25ec1d8e9998a482a793203da60ed3a344f3bbb881ed6b40c2d1a054689eebd1` |
| [48-final-go-windows-build.log.gz](48-final-go-windows-build.log.gz) | 310 | `57d5c688462bede48013f5775e894a645ee037eb24f52389780a038778859df5` |
| [49-rust-provenance.log.gz](49-rust-provenance.log.gz) | 125 | `f83116c2de2ba2f08976f7696402950b238aac8969078c47b489b7749e04bc94` |
| [50-final-source-limits.log.gz](50-final-source-limits.log.gz) | 67 | `e95992fefb82ba24fdf0ea5cc75ba7ae09e18cf3ebf2c81d48c97008c6527b4b` |
| [51-final-catalog.log.gz](51-final-catalog.log.gz) | 197 | `0821ee7acf8a6b1f740ac04013128f0a5143ea6ad3845aa9c1a23850bb4b7ba1` |
| [52-final-diff.log.gz](52-final-diff.log.gz) | 20 | `9ceffb7310338057cfe71a4ae1e2c98d2c485d81cdef906532a801f457a38d64` |
| [53-final-counts.json.gz](53-final-counts.json.gz) | 245 | `7459925824bf9cf18970bec16f1a76b9121b049438534fb90b42a585dcb9fbb5` |
| [54-owned-image-audit.json.gz](54-owned-image-audit.json.gz) | 173 | `7174650541ed974a90e28577f47f2b49806baeff932c66ab3bfd53623be17f99` |
| [55-tool-versions.log.gz](55-tool-versions.log.gz) | 107 | `236b2b1ad39dec2776a2d420f6fd2935fd0578a0bae93e1d37e6d6151d3c0325` |
| [baseline-preparation-note.txt.gz](baseline-preparation-note.txt.gz) | 82 | `1f5d69cd0f1516b6806cb71836b2212a33d361ba21a5689cb4f7c7fe41cc6b7e` |
| [evidence-final-go-check-results.json.gz](evidence-final-go-check-results.json.gz) | 130 | `9abafdc5e53d5fcffbe4b94c8fdc570db40334100596a56b56b26b98af2cf729` |
| [evidence-final-mod-verify.txt.gz](evidence-final-mod-verify.txt.gz) | 41 | `4699dce40a065353f016ef7eb2c309ee9dee73281263a6b29287016349618a1b` |
| [evidence-final-normal-test.jsonl.gz](evidence-final-normal-test.jsonl.gz) | 192240 | `f3306412fb1acbe3ef91957c4a0b809e8308835ad96ffaaf1e39451de94ca2c3` |
| [evidence-final-race-test.jsonl.gz](evidence-final-race-test.jsonl.gz) | 204552 | `2e936dc7de23bd7ca4f3db740fefb53d1615c5b46343b99a0abb5697f54a5aa8` |
| [evidence-final-test-expectations.json.gz](evidence-final-test-expectations.json.gz) | 77 | `da9bebe6a49dc64df440d38113b00e02d3e117f87f55f062464f4558238eb783` |
| [evidence-final-verified-go-after.json.gz](evidence-final-verified-go-after.json.gz) | 44285 | `39fb8775084391541ede53ccac6902f2cbd0c4781c425f5db831f885d9917907` |
| [evidence-final-verified-go-before.json.gz](evidence-final-verified-go-before.json.gz) | 44285 | `39fb8775084391541ede53ccac6902f2cbd0c4781c425f5db831f885d9917907` |
| [evidence-final-verified-native-after.json.gz](evidence-final-verified-native-after.json.gz) | 1982 | `12311968a8235e0a1a6541f6f0eed600afa97a5af71c91a8ea72209d50cfa18f` |
| [evidence-final-verified-native-before.json.gz](evidence-final-verified-native-before.json.gz) | 1982 | `12311968a8235e0a1a6541f6f0eed600afa97a5af71c91a8ea72209d50cfa18f` |
| [evidence-final-vet.txt.gz](evidence-final-vet.txt.gz) | 20 | `9ceffb7310338057cfe71a4ae1e2c98d2c485d81cdef906532a801f457a38d64` |
| [evidence-go-check-results.json.gz](evidence-go-check-results.json.gz) | 131 | `9831070c0d8fe569c6af9929eaf43f7d2c7f2cb3fdafc651317bfe80b3addd3b` |
| [evidence-mod-verify.txt.gz](evidence-mod-verify.txt.gz) | 41 | `4699dce40a065353f016ef7eb2c309ee9dee73281263a6b29287016349618a1b` |
| [evidence-normal-test.jsonl.gz](evidence-normal-test.jsonl.gz) | 191439 | `369e5a6c6986adf04fbebf55d7c444b3442f01090d83309321859a758e6f1359` |
| [evidence-race-test.jsonl.gz](evidence-race-test.jsonl.gz) | 201542 | `a1cb5c21096bba8f6482b3f7a15908da5788c3b6c612d11810c75bf8a3e58ee2` |
| [evidence-test-expectations.json.gz](evidence-test-expectations.json.gz) | 77 | `da9bebe6a49dc64df440d38113b00e02d3e117f87f55f062464f4558238eb783` |
| [evidence-verified-go-after.json.gz](evidence-verified-go-after.json.gz) | 44195 | `615ba25b1018b808dcd0461855537eb4fedfd052dea801b42c979d36c69bbb28` |
| [evidence-verified-go-before.json.gz](evidence-verified-go-before.json.gz) | 44195 | `615ba25b1018b808dcd0461855537eb4fedfd052dea801b42c979d36c69bbb28` |
| [evidence-verified-native-after.json.gz](evidence-verified-native-after.json.gz) | 1982 | `12311968a8235e0a1a6541f6f0eed600afa97a5af71c91a8ea72209d50cfa18f` |
| [evidence-verified-native-before.json.gz](evidence-verified-native-before.json.gz) | 1982 | `12311968a8235e0a1a6541f6f0eed600afa97a5af71c91a8ea72209d50cfa18f` |
| [evidence-vet.txt.gz](evidence-vet.txt.gz) | 20 | `9ceffb7310338057cfe71a4ae1e2c98d2c485d81cdef906532a801f457a38d64` |
| [go-windows-final-manifest.json.gz](go-windows-final-manifest.json.gz) | 328 | `7cd9a55bd248a820240216cff5873b7b1182b733ae162aa01676caa8e0a6af03` |
| [prepared-source-manifest.json.gz](prepared-source-manifest.json.gz) | 11364 | `57e83a04d7328e2d99f72134b07b0dac310226e656b08974c689858133c5a19d` |
| [registered-fixture-manifest.json.gz](registered-fixture-manifest.json.gz) | 10711 | `4d4cdf1093268cb0823eb2dece087a2727e40a29ed6eab68176a004e8fcb32f5` |
| [rust-windows-normal-manifest.json.gz](rust-windows-normal-manifest.json.gz) | 134 | `e5f36c6d6daaf27d5819356b9654654c44f880a682a3b010a1fdc153ddf238c2` |
