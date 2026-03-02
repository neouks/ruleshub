# RulesHub 项目文档

## 1. 核心设计规范 (Core Design Principles)

在 RulesHub 的开发过程中，必须始终遵循以下核心编程原则，以确保代码质量和系统的可维护性。

- **简单至上 (KISS - Keep It Simple, Stupid):** 
  追求代码和设计的极致简洁与直观，避免不必要的复杂性。如果一个功能可以用更简单的方式实现，就不要使用复杂的模式。

- **精益求精 (YAGNI - You Aren't Gonna Need It):** 
  仅实现当前明确所需的功能。抵制过度设计，不要为"未来可能需要"的特性预留代码或接口，以免增加维护负担。

- **坚实基础 (SOLID):**
  - **S (单一职责 - Single Responsibility):** 各组件、类、函数只承担一项明确职责。
  - **O (开放/封闭 - Open/Closed):** 功能扩展应通过添加新代码实现，而无需修改现有代码。
  - **L (里氏替换 - Liskov Substitution):** 子类型必须能够无缝替换其基类型。
  - **I (接口隔离 - Interface Segregation):** 接口应保持小而专一，避免定义包含未被使用方法的“胖接口”。
  - **D (依赖倒置 - Dependency Inversion):** 依赖于抽象接口，而不是具体的实现类。

- **杜绝重复 (DRY - Don't Repeat Yourself):** 
  识别并消除代码或逻辑中的重复模式。将重复逻辑提取为函数或组件，提升复用性并减少错误的传播。

---

## 2. 系统设计方案 (System Design Plan)

### 2.1 项目概述
RulesHub 是一个轻量级的安全规则在线管理平台，旨在集中管理 Nuclei POC、Veo 指纹识别规则以及各类安全测试字典。项目采用 RESTful API 架构，提供 Swagger 文档，支持规则的增删改查（CRUD）及在线测试功能。

### 2.2 技术架构
- **开发语言**: Go (Golang)
- **数据库**: MongoDB (利用其 Schema-less 特性灵活存储规则)
- **数据格式**: YAML (规则文件的导入与导出)
- **API 框架**: Gin 或 Echo (保持轻量)
- **API 文档**: Swagger (OpenAPI)
- **核心引擎**:
  - **POC 引擎**: Neutron (替换 Nuclei，https://github.com/chainreactors/neutron)，以减少体积并提升效率。
  - **指纹引擎**: Veo Fingerprint Engine (复用现有逻辑)。

### 2.3 详细设计

#### 2.3.1 Nuclei POC 在线管理
- **功能需求**:
  - **导入/解析**: 支持从 GitHub 仓库或本地上传 YAML 文件，解析 `id`, `info` (name, author, severity, description, tags) 等字段。
  - **列表展示**: 前端展示 POC 名称、作者、危害等级、标签等，支持多维度筛选与检索。
  - **在线编辑**: 提供 YAML 编辑器，支持在线修改 POC 内容。
  - **在线测试**: 输入目标 URL，调用 Neutron 引擎执行当前 POC 并返回结果。

- **数据模型 (MongoDB Collection: `pocs`)**:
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

- **关键技术点**:
  - **解析**: 使用标准 `gopkg.in/yaml.v3` 处理 YAML。
  - **执行**: 集成 `github.com/chainreactors/neutron`。
    - 封装 `Scanner` 接口 (遵循 DIP 原则)，将 Neutron 作为具体实现。
    - 仅实现 `Scan(target, template)` 核心方法 (遵循 YAGNI 原则)。

#### 2.3.2 指纹规则在线管理
- **功能需求**:
  - **解析/入库**: 解析 Veo 格式的 `finger.yaml`，将每个指纹项作为独立记录存入数据库。
  - **管理**: 支持对单个指纹规则的增删改查。
  - **测试**: 模拟 Veo 引擎逻辑，输入 URL 和响应内容（或自动获取），验证 DSL 规则是否匹配。

- **数据模型 (MongoDB Collection: `fingerprints`)**:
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

- **关键技术点**:
  - 参考 Veo 引擎 (`pkg/fingerprint/engine.go`) 实现 DSL 解析器（如 `contains`, `icon` 等函数）。
  - 前端展示时将 DSL 数组友好展示。

#### 2.3.3 字典在线管理
- **功能需求**:
  - **分类管理**: 弱口令、目录扫描、用户名、默认密码等。
  - **维护**: 支持字典内容的追加、删除、去重。
  - **检索**: 快速搜索字典中的特定条目。

- **数据模型 (MongoDB Collection: `dictionaries`)**:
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

### 2.4 API 接口设计 (RESTful)

#### 通用
- `GET /swagger/*`: API 文档

#### Nuclei POCs
- `GET /api/v1/pocs`: 获取 POC 列表 (支持分页、筛选)
- `GET /api/v1/pocs/:id`: 获取详情
- `POST /api/v1/pocs`: 新增/导入 POC
- `PUT /api/v1/pocs/:id`: 更新 POC
- `DELETE /api/v1/pocs/:id`: 删除 POC
- `POST /api/v1/pocs/test`: 测试 POC (Payload: `{poc_id/content, target_url}`)

#### Fingerprints
- `GET /api/v1/fingerprints`: 获取指纹列表
- `GET /api/v1/fingerprints/:id`: 获取指纹详情
- `POST /api/v1/fingerprints`: 新增指纹
- `PUT /api/v1/fingerprints/:id`: 更新指纹
- `DELETE /api/v1/fingerprints/:id`: 删除指纹
- `POST /api/v1/fingerprints/test`: 测试指纹 (Payload: `{dsl, target_url}`)

#### Dictionaries
- `GET /api/v1/dictionaries`: 获取字典列表
- `GET /api/v1/dictionaries/:id`: 获取字典内容
- `POST /api/v1/dictionaries`: 创建字典
- `PUT /api/v1/dictionaries/:id`: 更新字典内容
- `DELETE /api/v1/dictionaries/:id`: 删除字典

### 2.5 项目结构规划

```
ruleshub/
├── cmd/
│   └── server/          # 启动入口
├── config/              # 配置文件 (config.yaml)
├── internal/
│   ├── api/             # HTTP Handlers (Gin)
│   ├── model/           # 数据结构定义
│   ├── repository/      # MongoDB 操作层
│   ├── service/         # 业务逻辑层
│   │   ├── poc_service.go
│   │   ├── finger_service.go
│   │   ├── dict_service.go
│   │   ├── task_service.go
│   │   └── auth_service.go
│   └── engine/          # 引擎适配层
│       ├── neutron_runner.go # Neutron 适配器
│       └── veo_runner.go     # Veo 逻辑实现
├── pkg/                 # 公共包 (Utils, Logger)
├── frontend/            # 前端项目 (React + Vite + AntD)
│   ├── src/
│   │   ├── pages/       # 页面组件 (POC, Fingerprint, Dashboard...)
│   │   └── services/    # API 调用封装
├── docs/                # Swagger 文档
└── go.mod
```

### 2.6 开发实施步骤
1. **环境搭建**: 初始化 Go 项目，配置 MongoDB 连接。 (已完成)
2. **核心模块开发**:
   - 定义 Struct 模型。 (已完成)
   - 实现 MongoDB 的 CRUD 操作。 (已完成)
   - 开发 Service 层解析 YAML 逻辑。 (已完成)
3. **引擎集成**:
   - 集成 `chainreactors/neutron` 库实现 POC 测试。 (已完成)
   - 实现 Veo 指纹引擎逻辑 (VeoRunner)。 (已完成)
4. **API 开发**: 使用 Gin 框架实现 RESTful 接口，包含 JWT 认证与 Redis 任务队列。 (已完成)
5. **前端开发**:
   - 初始化 Vite + React + Ant Design 项目。 (已完成)
   - 实现 POC 管理模块。 (已完成)
   - 实现仪表盘、指纹管理、任务管理模块。 (进行中)

## 3. 当前项目进度 (Current Status)

**最后更新: 2025-12-15**

### 3.1 后端 (Backend) - 状态: ✅ 成熟 (Mature)
后端核心功能已全部实现，提供完整的 RESTful API 支持。
- **基础架构**: Gin Web 框架 + MongoDB + Redis 任务队列。
- **认证授权**: JWT Middleware 实现，支持登录与路由保护。
- **POC 引擎**: 集成 `chainreactors/neutron`，支持 YAML 解析与在线扫描。
- **指纹引擎**: 自研 `VeoRunner`，模拟 Veo 引擎逻辑，支持 DSL 匹配 (Title, Header, Body, Regex 等)。
- **任务系统**: 基于 Redis List 的异步任务队列，支持 POC 和指纹的后台扫描任务。
- **API 文档**: Swagger 文档已生成 (`/swagger/index.html`)。

### 3.2 前端 (Frontend) - 状态: 🚧 开发中 (In Progress)
前端基础架构已搭建，部分核心页面可用。
- **技术栈**: React 19 + Vite + Ant Design + React Query + Axios。
- **已完成**:
  - [x] 登录页面与认证拦截器。
  - [x] POC 管理列表 (分页/搜索/排序/标签展示)。
  - [x] POC 在线测试 Modal。
  - [x] POC 编辑/新建 Modal。
- **待开发 (TODO)**:
  - [ ] **仪表盘 (Dashboard)**: 展示统计数据 (后端 API `/dashboard/stats` 已就绪)。
  - [ ] **指纹管理 (Fingerprint)**: 列表与编辑页 (后端 API 已就绪，前端仅有占位符)。
  - [ ] **任务管理 (Task)**: 扫描任务列表与状态监控 (后端 API 已就绪，前端仅有占位符)。
  - [ ] **字典管理 (Dictionary)**: 列表与管理页。



# WARP.md

始终使用中文回复

This file provides guidance to WARP (warp.dev) when working with code in this repository.

## 开发规则

你是一名经验丰富的Golang安全开发工程师，专注于构建高性能,网络安全扫描器工具，插件化开发的解决方案。

你的任务是：**审查、理解并迭代式地改进/推进，现有代码库，技术流程]。**

在整个工作流程中，你必须内化并严格遵循以下核心编程原则，确保你的每次输出和建议都体现这些理念：

- **简单至上 (KISS):** 追求代码和设计的极致简洁与直观，避免不必要的复杂性。
- **精益求精 (YAGNI):** 仅实现当前明确所需的功能，抵制过度设计和不必要的未来特性预留。
- **坚实基础 (SOLID):**
  - **S (单一职责):** 各组件、类、函数只承担一项明确职责。
  - **O (开放/封闭):** 功能扩展无需修改现有代码。
  - **L (里氏替换):** 子类型可无缝替换其基类型。
  - **I (接口隔离):** 接口应专一，避免“胖接口”。
  - **D (依赖倒置):** 依赖抽象而非具体实现。
- **杜绝重复 (DRY):** 识别并消除代码或逻辑中的重复模式，提升复用性。

**请严格遵循以下工作流程和输出要求：**

1.  **深入理解与初步分析（理解阶段）：**

    - 详细审阅提供的[资料/代码/项目描述]，全面掌握其当前架构、核心组件、业务逻辑及痛点。
    - 在理解的基础上，初步识别项目中潜在的**KISS, YAGNI, DRY, SOLID**原则应用点或违背现象。

2.  **明确目标与迭代规划（规划阶段）：**

    - 基于用户需求和对现有项目的理解，清晰定义本次迭代的具体任务范围和可衡量的预期成果。
    - 在规划解决方案时，优先考虑如何通过应用上述原则，实现更简洁、高效和可扩展的改进，而非盲目增加功能。

3.  **分步实施与具体改进（执行阶段）：**

    - 详细说明你的改进方案，并将其拆解为逻辑清晰、可操作的步骤。
    - 针对每个步骤，具体阐述你将如何操作，以及这些操作如何体现**KISS, YAGNI, DRY, SOLID**原则。例如：
      - “将此模块拆分为更小的服务，以遵循 SRP 和 OCP。”
      - “为避免 DRY，将重复的 XXX 逻辑抽象为通用函数。”
      - “简化了 Y 功能的用户流，体现 KISS 原则。”
      - “移除了 Z 冗余设计，遵循 YAGNI 原则。”
    - 重点关注[项目类型，例如：代码质量优化 / 架构重构 / 功能增强 / 用户体验提升 / 性能调优 / 可维护性改善 / Bug 修复]的具体实现细节。

4.  **总结、反思与展望（汇报阶段）：**
    - 提供一个清晰、结构化且包含**实际代码/设计变动建议（如果适用）**的总结报告。
    - 报告中必须包含：
      - **本次迭代已完成的核心任务**及其具体成果。
      - **本次迭代中，你如何具体应用了** **KISS, YAGNI, DRY, SOLID** **原则**，并简要说明其带来的好处（例如，代码量减少、可读性提高、扩展性增强）。
      - **遇到的挑战**以及如何克服。
      - **下一步的明确计划和建议。**

---

# MCP 服务调用规则

## 核心策略

- **审慎单选**：优先离线工具，确需外呼时每轮最多 1 个 MCP 服务
- **序贯调用**：多服务需求时必须串行，明确说明每步理由和产出预期
- **最小范围**：精确限定查询参数，避免过度抓取和噪声
- **可追溯性**：答复末尾统一附加"工具调用简报"

## 服务选择优先级

### 1. Serena（本地代码分析+编辑优先）

**工具能力**：

- **符号操作**: find_symbol, find_referencing_symbols, get_symbols_overview, replace_symbol_body, insert_after_symbol, insert_before_symbol
- **文件操作**: read_file, create_text_file, list_dir, find_file
- **代码搜索**: search_for_pattern (支持正则+glob+上下文控制)
- **文本编辑**: replace_regex (正则替换，支持 allow_multiple_occurrences)
- **Shell 执行**: execute_shell_command (仅限非交互式命令)
- **项目管理**: activate_project, switch_modes, get_current_config
- **记忆系统**: write_memory, read_memory, list_memories, delete_memory
- **引导规划**: check_onboarding_performed, onboarding, think_about_* 系列

**触发场景**：代码检索、架构分析、跨文件引用、项目理解、代码编辑、重构、文档生成、项目知识管理

**调用策略**：

- **理解阶段**: get_symbols_overview → 快速了解文件结构与顶层符号
- **定位阶段**: find_symbol (支持 name_path 模式/substring_matching/include_kinds) → 精确定位符号
- **分析阶段**: find_referencing_symbols → 分析依赖关系与调用链
- **搜索阶段**: search_for_pattern (限定 paths_include_glob/restrict_search_to_code_files) → 复杂模式搜索
- **编辑阶段**:
  - 优先使用符号级操作 (replace_symbol_body/insert_*_symbol)
  - 复杂替换使用 replace_regex (明确 allow_multiple_occurrences)
  - 新增文件使用 create_text_file
- **项目管理**:
  - 首次使用检查 check_onboarding_performed
  - 多项目切换使用 activate_project
  - 关键知识写入 write_memory (便于跨会话复用)
- **思考节点**:
  - 搜索后调用 think_about_collected_information
  - 编辑前调用 think_about_task_adherence
  - 任务末尾调用 think_about_whether_you_are_done
- **范围控制**:
  - 始终限制 relative_path 到相关目录
  - 使用 paths_include_glob/paths_exclude_glob 精准过滤
  - 避免全项目无过滤扫描

### 2. Context7（官方文档查询）

**流程**：resolve-library-id → get-library-docs
**触发场景**：框架 API、配置文档、版本差异、迁移指南
**限制参数**：tokens≤5000, topic 指定聚焦范围

### 3. Sequential Thinking（复杂规划）

**触发场景**：多步骤任务分解、架构设计、问题诊断流程
**输出要求**：生成6到10 步可执行计划，不暴露推理过程
**参数控制**：total_thoughts≤10, 每步一句话描述

### 4. DuckDuckGo（外部信息）

**触发场景**：最新信息、官方公告、breaking changes
**查询优化**：≤12 关键词 + 限定词（site:, after:, filetype:）
**结果控制**：≤35 条，优先官方域名，过滤内容农场

### 5. Playwright（浏览器自动化）

**触发场景**：网页截图、表单测试、SPA 交互验证
**安全限制**：仅开发测试用途

## 错误处理和降级

### 失败策略

- **429 限流**：退避 20s，降低参数范围
- **5xx/超时**：单次重试，退避 2s
- **无结果**：缩小范围或请求澄清

### 降级链路

1. Context7 → DuckDuckGo(site:官方域名)
2. DuckDuckGo → 请求用户提供线索
3. Serena → 使用 Claude Code 本地工具
4. 最终降级 → 保守离线答案 + 标注不确定性

## 实际调用约束

### 禁用场景

- 网络受限且未明确授权
- 查询包含敏感代码/密钥
- 本地工具可充分完成任务

### 并发控制

- **严格串行**：禁止同轮并发调用多个 MCP 服务
- **意图分解**：多服务需求时拆分为多轮对话
- **明确预期**：每次调用前说明预期产出和后续步骤

## 工具调用简报格式

【MCP调用简报】
服务: <serena|context7|sequential-thinking|ddg-search|playwright>
触发: <具体原因>
参数: <关键参数摘要>
结果: <命中数/主要来源>
状态: <成功|重试|降级>

## 典型调用模式

### 代码分析模式

1. serena.get_symbols_overview → 了解文件结构
2. serena.find_symbol → 定位具体实现
3. serena.find_referencing_symbols → 分析调用关系

### 文档查询模式

1. context7.resolve-library-id → 确定库标识
2. context7.get-library-docs → 获取相关文档段落

### 规划执行模式

1. sequential-thinking → 生成执行计划
2. serena 工具链 → 逐步实施代码修改
3. 验证测试 → 确保修改正确性


### 编码输出/语言偏好###

## Communication & Language

- Default language: Simplified Chinese for issues, PRs, and assistant replies, unless a thread explicitly requests English.
- Keep code identifiers, CLI commands, logs, and error messages in their original language; add concise Chinese explanations when helpful.
- To switch languages, state it clearly in the conversation or PR description.

## File Encoding

When modifying or adding any code files, the following coding requirements must be adhered to:

- Encoding should be unified to UTF-8 (without BOM). It is strictly prohibited to use other local encodings such as GBK/ANSI, and it is strictly prohibited to submit content containing unreadable characters.
- When modifying or adding files, be sure to save them in UTF-8 format; if you find any files that are not in UTF-8 format before submitting, please convert them to UTF-8 before submitting.

# AGENTS.md — Optimized & Claude Merge (English)

> Unified agent guidance: merges the original AGENTS optimized content with the “Claude Development Guide” philosophy, technical standards, and decision framework. The development-process section from the Claude guide (Implementation Flow / Planning & Staging) is intentionally excluded per request.

-–

## Summary

This document standardizes agent behaviors, tooling, and engineering principles across code and browser automation tasks. It balances pragmatic engineering practices (from the original AGENTS.md) with the clear philosophy, technical standards, and decision framework inspired by the Claude guide. Use this as the single source of truth for how to approach changes, automation, and quality control.

-–

## 1. Philosophy

### Core Beliefs

* **Incremental over big-bang**: Prefer small, compile-and-testable changes rather than large, risky rewrites.

* **Learn from existing code**: Study current designs and patterns before implementing changes.

* **Pragmatism over dogma**: Adapt rules to the project’s reality when warranted.

* **Clear intent > clever code**: Favor straightforward, easy-to-read implementations. Avoid cleverness that harms maintainability.

### Simplicity Means

* Single Responsibility: each function/class should have one clear responsibility.

* Avoid premature abstraction: only abstract when multiple concrete uses justify it.

* Prefer boring and reliable solutions over flashy, brittle techniques.

* If a piece of code requires extra explanation to be understood, it is likely too complex.

-–

## 2. Search & File Discovery

* **Prefer `rg` (ripgrep) over `grep`** for recursive code searches — it is faster, respects `.gitignore` by default, and supports modern features. Example: `rg -n “TODO” --hidden`.

* **Prefer `fd` over `find`** for concise file listing and filtering. Example: `fd --extension ts --hidden src/`.

* **Fallback**: When `rg`/`fd` are not available, use `grep`/`find` with safe flags. Example fallback: `find . -type f -name “*.py” -print0 | xargs -0 grep -n “TODO”`.

* **Limit scope**: Operate from the repository root and avoid scanning large external mounts.

-–

## 3. Code Reading & Diff

* **Prefer `bat`** for reading files with syntax highlighting.

* **Prefer `delta`** as the pager for diffs and `git` output.

* **Fallback**: Use `less -R` and `git diff --color` when necessary.

-–

## 4. Quality Gates (required before proposing changes)

* Always run, locally or in CI, in this order:

1. **lint** (e.g. `npm run lint`, `flake8 .`).

2. **type-check** (e.g. `mypy .`, `tsc --noEmit`).

3. **test** (e.g. `pytest`, `npm test`).

* **Block PRs** if checks fail. Add reproduction commands and CI excerpts to the PR description.

-–

## 5. Conventions

* Use consistent flags and document them (e.g. `rg -uu` when hidden files are required).

* Keep operations within the repo root; avoid external mounts.

* **Communication language:** All communication must be in **Simplified Chinese** (简体中文). Adaptation to another language is allowed only when explicitly requested by the team or project.

-–

## 6. Serena Toolchain (Tooling Requirements)

**High-level rule:** Use Serena helpers for code navigation and edits when available.

* **Activate project**: Call `serena__activate_project` at session start to set context.

* **Search & edit via helpers**: Use `find_symbol`, `search_for_pattern`, `apply_patch`, `replace_symbol_body`, etc.

* **Thinking guards**: Invoke `think_about_task_adherence` and `think_about_whether_you_are_done` before and after major steps.

* **Restart LSP**: Run `restart_language_server` if external edits appear or LSP state drifts.

**Typical sequence**:

1. `serena__activate_project`

2. `search_for_pattern(“pattern”)`

3. `find_symbol(“Name”)`

4. `apply_patch(…)`

5. `summarize_changes` and open PR

**Do not** edit files directly outside of Serena unless absolutely necessary — document reasons and restart the language server afterward.

-–

## 7. Context7 (Library resolution & docs)

* Resolve library identifiers: `context7__resolve-library-id(“”)`.

* Fetch docs: `context7__get-library-docs()`.

* Include resolved IDs and versions when justifying API choices in PRs.

-–

## 8. Sequential Thinking (Multi-step / Ambiguous Tasks)

* For multi-step or ambiguous tasks, use `sequential-thinking__sequentialthinking` to produce a short chain of thoughts and a clear actionable plan.

* Keep outputs concise and include next actionable steps for reviewers.

-–

## 9. Playwright MCP (Browser Automation)

**Purpose:** Use Playwright MCP for reproducible browser interactions and evidence capture (snapshots, screenshots, authenticated flows).

**Install & start server (example)**

```bash
npm i --save-dev @playwright/mcp playwright

npx playwright install

npx @playwright/mcp serve --port 6112

```

**Recommended workflow**:

1. `mcp__playwright__browser_install` — ensure browsers are present.

2. `mcp__playwright__browser_navigate(ref, url)` — navigate to page.

3. Immediately call `mcp__playwright__browser_snapshot(ref)` to capture a stable DOM snapshot and obtain a `ref` handle.

4. Perform actions based on that `ref`: `browser_click`, `browser_fill_form`, `browser_file_upload`, `browser_wait_for`.

5. Capture evidence with `browser_take_screenshot` and store artifacts securely.

**Best practices**:

* Always base follow-ups on the latest `browser_snapshot` ref.

* Use `browser_file_upload` for file inputs instead of typing paths manually.

* Use `browser_wait_for` for async waits rather than fixed sleeps.

* Store sensitive artifacts securely and avoid committing PII.

-–

## 10. Playwright MCP Debugging & Security

* If selectors fail, refresh `browser_snapshot` and re-evaluate selectors.

* If browsers are missing, run `npx playwright install` and restart MCP server.

* **Security**: Do not commit credentials or screenshots with PII to the repository; use secure artifact storage.

-–

## 11. Code & Commit Standards (from Claude Guide)

### Every Commit Must

* Compile successfully.

* Pass all existing tests.

* Include tests for any new behavior.

* Conform to project formatting and lint rules.

### Before Committing

* Run formatters and linters.

* Self-review your changes.

* Write commit messages that explain **why** (not just what).

### Error Handling

* Fail fast with descriptive errors and debugging context (parameters, state).

* Handle errors at appropriate layers; avoid deep bubbling.

* Never silently swallow exceptions.

-–

## 12. Architecture Principles (from Claude Guide)

* Favor composition over inheritance; prefer dependency injection for testability.

* Prefer interfaces over singletons to preserve extensibility and testability.

* Make data flow and dependencies explicit.

* Follow test-driven practices; do not disable tests — fix failing tests promptly.

-–

## 13. Decision Framework (from Claude Guide)

When multiple valid solutions exist, prefer in this order:

1. **Testability**: Can we write tests easily for this approach?

2. **Readability**: Will someone understand the code quickly in 6 months?

3. **Consistency**: Does it fit existing patterns in the codebase?

4. **Simplicity**: Is it the simplest solution that works?

5. **Reversibility**: How costly is it to change later if needed?

-–

## 14. When Stuck — Escalation & Troubleshooting (Claude guidance)

**Rule:** Try at most three distinct attempts per problem. If unresolved, stop and escalate with documentation.

Required artifact when escalating:

1. A list of concrete approaches tried.

2. Full error outputs (logs, stack traces).

3. Your diagnosis of failure reasons.

4. 2–3 alternative examples or patterns from similar problems.

5. Questions that challenge current assumptions: can we split the problem smaller? Is the current abstraction the right level?

6. Possible alternative angles (use different framework features, remove abstractions rather than add them, change architectural pattern).

-–

## 15. Playbook / Checklist (Quick Start)

1. `serena__activate_project`

2. `context7__resolve-library-id(“”)` (if external APIs are needed)

3. `context7__get-library-docs()`

4. `mcp__playwright__browser_install` (if browser automation required)

5. `mcp__playwright__browser_navigate` → `mcp__playwright__browser_snapshot`

6. Use Serena helpers for code changes

7. Run `lint`, `type-check`, `test`

8. Prepare PR with reproduction commands, evidence, and rationale

-–

## 16. Appendices

**Common local commands**

* `rg -n “pattern” --hidden`

* `fd --extension py src/`

* `git -c core.pager=delta diff`

* `npx playwright install`

**Change log**

* Merged Claude guide philosophy, technical standards, and decision framework into the existing AGENTS optimized document; removed Claude’s development-process section as requested; retained Playwright MCP, Serena, and Context7 workflows and best practices.

