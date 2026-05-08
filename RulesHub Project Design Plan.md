# RulesHub 系统设计方案
## 1. 项目概述
RulesHub 是一个基于 Go 语言和 MongoDB 开发的安全规则在线管理平台，旨在集中管理 POC、指纹识别规则以及各类安全测试字典。项目采用 RESTful API 架构，提供离线 Swagger 文档（`swagger.yaml` / `swagger.json`），支持规则的增删改查（CRUD）及在线测试功能。
## 2. 技术架构
* **开发语言**: Go (Golang)
* **数据库**: MongoDB (存储 POC、指纹规则、字典数据)
* **数据格式**: YAML (规则文件的导入与导出)
* **API 规范**: RESTful API
* **API 文档**: Swagger (OpenAPI，离线分发)
* **核心依赖**:
    * POC 扫描适配层（当前采用占位符实现，后续可替换为真实引擎）
    * Veo Fingerprint Engine (用于指纹测试)
## 3. 详细设计
### 3.1 POC 在线管理
#### 3.1.1 功能需求
* **导入/解析**: 支持从 GitHub 仓库或本地上传 YAML 文件，解析 `id`, `info` (name, author, severity, description, tags) 等字段。
* **列表展示**: 前端展示 POC 名称、作者、危害等级、标签等，支持多维度筛选与检索。
* **在线编辑**: 提供 YAML 编辑器，支持在线修改 POC 内容。
* **在线测试**: 输入目标 URL，调用 POC 扫描适配层执行当前 POC 并返回结果（当前为占位符实现）。
#### 3.1.2 数据模型 (MongoDB Collection: `pocs`)
```json
{
  "_id": "ObjectId",
  "template_id": "string (YAML中的id)",
  "info": {
    "name": "string",
    "author": "string",
    "severity": "string",
    "description": "string",
    "tags": ["string"],
    "reference": ["string"]
  },
  "raw_content": "string (完整YAML内容)",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```
#### 3.1.3 关键技术点
* 使用 `gopkg.in/yaml.v3` 解析 YAML。
* 封装 `POCScanner` 接口，当前使用占位符实现；后续可替换为 Nuclei/Neutron 等真实扫描引擎。
### 3.2 指纹规则在线管理
#### 3.2.1 功能需求
* **解析/入库**: 解析 Veo 格式的 `finger.yaml`，将每个指纹项作为独立记录存入数据库。
* **管理**: 支持对单个指纹规则的增删改查。
* **测试**: 模拟 Veo 引擎逻辑，输入 URL 和响应内容（或自动获取），验证 DSL 规则是否匹配。
#### 3.2.2 数据模型 (MongoDB Collection: `fingerprints`)
```json
{
  "_id": "ObjectId",
  "name": "string (指纹名称，如 apache-activemq)",
  "dsl": ["string (匹配规则表达式)"],
  "tags": ["string"],
  "path": ["string (请求路径)"],
  "condition": "string (and/or)",
  "raw_yaml": "string (该规则的YAML片段)",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```
#### 3.2.3 关键技术点
* 参考 Veo 引擎 (`pkg/fingerprint/engine.go`) 实现 DSL 解析器（如 `contains`, `icon` 等函数）。
* 前端展示时将 DSL 数组友好展示。
### 3.3 字典在线管理
#### 3.3.1 功能需求
* **分类管理**: 弱口令、目录扫描、用户名、默认密码等。
* **维护**: 支持字典内容的追加、删除、去重。
* **检索**: 快速搜索字典中的特定条目。
#### 3.3.2 数据模型 (MongoDB Collection: `dictionaries`)
```json
{
  "_id": "ObjectId",
  "name": "string (字典名称)",
  "type": "string (weak_pass, directory, username, etc.)",
  "content": ["string (字典条目列表)"],
  "count": "int (条目数量)",
  "description": "string",
  "updated_at": "datetime"
}
```
## 4. API 接口设计 (RESTful)
### 4.1 通用
* 离线 API 文档：`swagger.yaml`、`swagger.json`（仓库根目录与 `docs/` 目录）
### 4.2 POCs
* `GET /api/v1/pocs`: 获取 POC 列表 (支持分页、筛选)
* `GET /api/v1/pocs/:id`: 获取详情
* `POST /api/v1/pocs`: 新增/导入 POC
* `PUT /api/v1/pocs/:id`: 更新 POC
* `DELETE /api/v1/pocs/:id`: 删除 POC
* `POST /api/v1/pocs/test`: 测试 POC (Payload: `{poc_id/content, target_url}`)
### 4.3 Fingerprints
* `GET /api/v1/fingerprints`: 获取指纹列表
* `GET /api/v1/fingerprints/:id`: 获取指纹详情
* `POST /api/v1/fingerprints`: 新增指纹
* `PUT /api/v1/fingerprints/:id`: 更新指纹
* `DELETE /api/v1/fingerprints/:id`: 删除指纹
* `POST /api/v1/fingerprints/test`: 测试指纹 (Payload: `{dsl, target_url}`)
### 4.4 Dictionaries
* `GET /api/v1/dictionaries`: 获取字典列表
* `GET /api/v1/dictionaries/:id`: 获取字典内容
* `POST /api/v1/dictionaries`: 创建字典
* `PUT /api/v1/dictionaries/:id`: 更新字典内容
* `DELETE /api/v1/dictionaries/:id`: 删除字典
## 5. 项目结构规划
```warp-runnable-command
ruleshub/
├── cmd/
│   └── server/          # 启动入口
├── config/              # 配置文件 (config.yaml)
├── internal/
│   ├── api/             # HTTP Handlers (Gin/Echo)
│   ├── model/           # 数据结构定义
│   ├── repository/      # MongoDB 操作层
│   ├── service/         # 业务逻辑层
│   │   ├── poc_service.go
│   │   ├── finger_service.go
│   │   └── dict_service.go
│   └── engine/          # 规则引擎封装
│       ├── poc_runner.go
│       └── veo_runner.go
├── pkg/                 # 公共包 (Utils, Logger)
├── frontend/            # 前端源码
│   └── src/
├── docs/                # Swagger 文档
└── go.mod
```
## 6. 开发实施步骤
1. **环境搭建**: 初始化 Go 项目，配置 MongoDB 连接。
2. **核心模块开发**:
    * 定义 Struct 模型。
    * 实现 MongoDB 的 CRUD 操作。
    * 开发 Service 层解析 YAML 逻辑。
3. **引擎集成**:
    * 先实现 POC 扫描占位符适配器，保留统一接口，后续平滑替换真实引擎。
    * 移植/引用 Veo 指纹引擎代码。
4. **API 开发**: 使用 Gin 或 Echo 框架实现 RESTful 接口。
5. **文档与测试**: 维护离线 Swagger 文档（`swagger.yaml` / `swagger.json`），进行接口测试。
