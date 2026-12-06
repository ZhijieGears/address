# address

地址与参考数据：行政区划（带有效期）、邮政编码、地址解析。每个操作收一批值（行政区划的列表最多 100 个查询，其余最多 1000 个值），按顺序给出每个值的结果；值查不到、读不出是正常的结果（`status`、`problems`），不是错误；错误只用于整个请求无法处理的情况。先做中国与西班牙，契约与数据包都按国家拆，加国家只是加数据与这个国家的解析。不记录请求的内容（地址、电话是个人信息）。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/<操作>.json`，一个操作一个文件（`operation`、`cases`）。每个用例是一批里的一项：`params` 是整批共用的参数，`gear_test.go` 的 `batch` 写明哪几个字段组成请求里的一项（`a_text:a` 把用例的 `a_text` 放进那一项的 `a`），其余字段是这一项的结果；`batch` 的字段为空时，用例的 `request` 是整个请求，其余字段是整个响应。`note` 是用例的说明，不参与比较。同一组 `params` 的用例合成一批发出，超过契约里那个字段的 `maxItems` 时分成几批。
- Go：`github.com/ZhijieGears/address`；`address.New(数据目录, 配置)` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。操作的错误响应引用契约里的 `#/components/responses/Problem`，`Gear.NewError` 用 `gearkit.ProblemFor` 填它。
- 单独运行：`gear-address serve --socket PATH` 或 `--port N`，有数据时加 `--data DIR`，有模型时加 `--models DIR`，配置用 `--config FILE`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。
- 加载单位（数据包、原始文件、模型与从代码或数据建出来的东西）在 `New` 里登记进 `gearkit.Units`，默认启动时加载，配置的 `lazy` 改成第一次用到时；测试在两种方式下各跑一遍。数据包与原始文件的构建程序在 `data/`：`go run ./data/build`（用法见 gearkit 的 README）。

功能目录分给这个 Gear 的功能：

- 地址解析与规范化（按国家的地址结构，例如中国的省市区与门牌、美国的州与 ZIP）
- 各国行政区划代码与历史变更（ISO 3166-2，各国自己的区划码，例如中国的区划码与统计区划）
- 各国邮政编码的格式与查询
- 从一段文字里拆出姓名、电话、地址

每个功能做到了哪一步、依据哪些标准与法规、五类候选找到了什么、比过哪些、选了哪个：[`candidates.yaml`](candidates.yaml)（写法见 devkit 的 README）。

## 行政区划

`lookupDivisions` 按代码查区划，`listDivisions` 按上级与级别列出下级。代码默认是国家自己的（`key: national`：中国是民政部的 6 位代码，西班牙是 INE 的代码），也可以是 ISO 3166-2（`key: iso`，含连字符，例如 `CN-GD`、`ES-M`）。结果给名称、ISO 3166-2、级别、上级（从最高一级排起）、后继与有效期，并按查询日（`date`，默认今天）给出状态：`valid`、`withdrawn`（已撤销，带 `valid_to` 与后继）、`not_yet_valid`、`unknown`。

| 国家 | 级别 | 来源与历史 |
| --- | --- | --- |
| 中国 | `province` 省级、`prefecture` 地级、`county` 县级 | 民政部 2020–2023 年县以上行政区划代码表；变更从相邻两张表的差异算出，记在后一张表那年的 1 月 1 日（来源只到年）。级别照 GB/T 2260 的代码形式；县的上级是地级，没有地级的（直辖市的区、省直辖县级市）是省级 |
| 西班牙 | `autonomous_community` 自治区、`province` 省、`municipality` 市镇 | INE 的自治区与省代码表（2001 年以来没有变更）、2026 年市镇代码表与 2001–2026 年每年的市镇变更（新设、撤并、改名，带官方公报上的生效日期；2012 年以前的表没有日期：第 Y 年的页列的是 Y−1 年里的变更，记在 Y−1 年的 1 月 1 日）。自治区与省的代码都是 2 位，查自治区时给 `level` |

已知的缺口：

- 中国暂时停在 2023 年年底：民政部网站上 2024 年以后的县以上代码不再是网页，只在“全国行政区划信息查询平台”（dmfw.mca.gov.cn）的接口 `xzqh/getVersionList`、`xzqh/getCodeList` 里；从本机取时 CDN 回 502，再取被工具的权限拦下，等能取到时再加，此前 2024 年以后变更的区划按 2023 年年底的样子回答；2020 年以前的表网址也不在网站上。
- 中国的后继不记：民政部的表只给每年的代码，不说撤销的区划并进了哪里（下城区撤销，没有写并进拱墅区）。
- 以上两条在 v0.1.0 之后一起补：中国的来源改成 `yescallop/areacodes`（CC0，1981 年以来每年的县以上代码与新旧代码的对应，2024 年以后来自民政部的新表与 dmfw 接口），构建时与民政部每年的表逐条核对，有不一致就构建失败。
- 中国的乡镇与村（国家统计局的统计用区划代码）没有：统计局的网页取不到（404）。

## 邮政编码

`checkPostalCodes` 按国家查格式：去掉两头的空白、连续的空白并成一个、转大写，给出规范化的写法与 `valid`、`malformed`、`not_in_subdivision`（给了 ISO 3166-2 的一级行政区而前缀不合）或 `no_postal_codes`（这个国家不用邮政编码）。格式来自 Google libaddressinput 的地址元数据，覆盖全世界。

`lookupPostalCodes` 查一个邮政编码服务的地点：名称、各级行政区的代码与名称、坐标，来自 GeoNames 的邮政编码文件。GeoNames 的中国文件只有末两位是 00 的编码（它的 readme），所以中国大多查不到。

## 地址解析

`parseAddresses` 把一段地址拆成区划（按查询日在用的，带代码，从最高一级排起）、邮政编码与其余部分：

- 中国：省、地、县三级与详细地址。名称可以是全称或简称（去掉“省”“市”“自治州”这类通名与民族名，民族名照 GB/T 3304 的 56 个民族），可以缺上级；半角与全角、空白、开头的“中国”“中华人民共和国”都可以。
- 西班牙：自治区、省、市镇，以及街道类型（缩写展开，例如 `C/` 读成 `Calle`；含加泰罗尼亚语、加利西亚语、巴斯克语的写法）、街道名、门牌号、楼层与门。市镇名可以是 INE 名称的任一写法（双语名的任一半、冠词前置或后置、去掉重音），邮政编码的前两位就是省。

读不准时在 `problems` 里说明：`no_division`（没有认出区划）、`ambiguous_division`（同名的区划不止一个，只给共同的上级）、`postal_code_mismatch`（邮政编码与区划不合）、`no_street`（西班牙地址没有认出街道）。以前或以后的名称读成同一个代码现在的区划（`Palma de Mallorca` 读成 `Palma`）。

## 从一段文字里拆出姓名、电话、地址

`extractContacts` 从一段收件信息（快递单、订单上的“姓名 电话 地址”）里拆出姓名、电话与地址：

- 电话由 identifier Gear 读（清单的 `needs`，契约主版本 3；在进程内经它的 Go 模块 `github.com/ZhijieGears/identifier/v3` 的公开接口调 `CheckPhone`，按 libphonenumber 的号码计划）：数字、空格、连字符、点与括号连成的一段（可带 +），整段或其中按空格分开的一节有效就是电话。identifier 没有“在文字里找号码”的操作（libphonenumber 的 findNumbers），所以找候选的这一步在这里做，判断仍由 identifier。
- 去掉标签（姓名、收货人、电话、手机、地址；Nombre、Teléfono、Móvil、Dirección……），按国家的分隔切开：中国按空白与标点，西班牙按逗号、分号、换行与两边有空格的连字符。
- 姓名在人名的 Gear 做出来以前是启发式：中国是两到四个汉字、不是区划名、末字不像地址（路、号、园、区……）的第一段；西班牙是一到五个不含数字的词、每个词大写开头或是 de、del、la、y 这类小词、不是街道、市镇或省的第一段。
- 其余各段按原来的次序连起来（中国直接连，西班牙用“, ”），照 `parseAddresses` 解析。

identifier 用它自己的数据包 `phonemeta`，与这个 Gear 的包装在同一个数据目录里（`needs` 带进来的 Gear 的数据一起装）；没装时文字里有电话候选的请求报 `gear.data_missing`，没有候选的照常回答。

## 数据

三张表，都不用模型与基础服务；装了哪些包由部署决定，没装的只让用到它的操作报 `gear.data_missing`（503）。

| 表 | 包 | 内容 | 许可 |
| --- | --- | --- | --- |
| `divisions` | `divisions-country-CN`、`divisions-country-ES` | 每行是一个区划的一段有效期 | 中国：公有领域（国家机关的文件不受著作权保护，著作权法第五条）；西班牙：CC BY 4.0，署名 INE |
| `postalformat` | `postalformat` | 每个国家的格式与一级行政区的前缀，快照 | Apache-2.0，libaddressinput（钉在一个提交） |
| `postcodes` | `postcodes-country-CN`、`postcodes-country-ES` | 每行是一个邮政编码与它服务的地点，快照 | CC BY 4.0，署名 GeoNames |

加载单位就是这些包，每个包连同从它建出的东西（区划的下级与名称索引、编译好的格式）是一个单位，另加 `contacts`（`extractContacts` 的正则）与 `identifier`（打开 identifier Gear，它的单位由它自己管）；默认在启动时加载，配置的 `lazy` 改成第一次用到时。

更新：在仓库根目录 `go run ./data/build fetch <表> data/<表>/sources` 取来源当天的文件，`go run ./data/build build <表> data/<表>/sources <输出目录>` 构建，`go run ./data/build list <表> <输出目录> https://github.com/ZhijieGears/address gear.yaml` 写进清单，再跑测试。数据包的发布标签是 `data/<表>/<版本>`，版本是最晚的取回日期。两个来源 `fetch` 可能取不到，这时用 `curl` 下载到来源目录，照同样的格式在 `sources.json` 记下文件名、网址、取回日期与 sha256：

- `www.mca.gov.cn` 在有的网络里解析不到：用别的 DNS 查到地址，`curl --resolve www.mca.gov.cn:443:<地址>`。
- `www.ine.es` 不发 FNMT 的中间证书：把 `http://www.cert.fnmt.es/certs/ACCOMP.crt` 转成 PEM，与系统的根证书合成一份给 `curl --cacert`。

民政部再发新一年的表时，在 `data/divisions.go` 的 `mcaLists` 加上它的网址；INE 发新一年的代码表（1 月 1 日的状态）与上一年的市镇变更时，改 `ineLatestList` 并在来源里加那一年的变更页。

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。`bench/` 是单独的模块，候选库不进这个 Gear 的依赖：每个部分的用例在 `bench/cases`，每个候选怎样调在 `bench/adapt/<候选>`（`Prepare` 把用例变成它的输入，在计时之外；计时的只有 `Run`，一次处理一个用例，自己的实现也经 `Gear` 的操作一次一个值），部分与比较的办法在 [`bench/compare/`](bench/compare/)；常驻内存由 `bench/footprint/` 里每个候选单独的程序量，自己的实现按需加载，所以只算这个部分用到的包。别的语言按原生方式量的候选列在 `bench/native.yaml`（jionlp，`bench/native/`）。

还没有读数，每个部分的候选、用例通过数与没测的理由见 `candidates.yaml`。到目前的结论：

- 行政区划：中国比 `issue9/cnregion`（统计局 2009–2023 年的表，没有 ISO 3166-2，载入后常驻约 370 MB），用例 9/11；按代码查名称的库（`jimyag/cn-idcard-area` 等）不给状态与有效期，不测。数据集 `yescallop/areacodes`（CC0）的 2020–2023 年与这里的数据逐条一致，只多出民政部表里没印代码的西沙区、南沙区；它还有 1981–2019、2024、2025 年与新旧代码的对应。西班牙没有带 INE 代码与历史的库。两国的 ISO 3166-2 与 pycountry 26.2.16 全部对得上（中国 34 个、西班牙 69 个）。
- 邮政编码的格式：比 `Boostport/address`（14/15，每次校验重新编译正则）、`bojanz/address`（13/15，没有一级行政区的前缀）与 `matriphe/postcode`（14/15，没有一级行政区的前缀）。
- 邮政编码查询：比 `TerraTech/zipcodes`（4/4，读同一份 GeoNames 文件，整个文件读进内存）；pgeocode 用同一份 GeoNames，西班牙的查得到与查不到一致，它不认中国。
- 地址解析：中国比 `pupuk/addr`（7/15）、`ChrisMuir/address-parse-china`（11/15，只给省、市、县，不给详细地址）与 jionlp（9/15，Python）；西班牙能用的库都是 libpostal 一类的模型（默认模型 1.8 GB 载入内存），只给标签不给 INE 代码，不装；参照用西班牙官方的地理编码服务 Cartociudad，只拿用例里公开的地址在检查时手工查，不进 CI，不发请求里的数据。
- 拆出姓名、电话、地址：中国比 `pupuk/addr`（5/8：带空格的号码认不出，只有姓名与电话时认不出姓名）；西班牙没有拆收件信息的库，没有参照。
- 只有自己的实现的部分（行政区划：西班牙、地址解析：西班牙、拆出姓名、电话、地址：西班牙）没有可比的候选，不测。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
