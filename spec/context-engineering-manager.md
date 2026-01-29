# context-engineering-manager.spec
# 功能：上下文工程管理能力 —— 统一管理提示词模板、版本、A/B测试与效果评估

name: ContextEngineeringManager
version: 1.0
description: |
  提供完整的提示词（Prompt）上下文工程生命周期管理，
  包括模板创建、多版本控制、A/B测试配置、效果评估日志与数据持久化。

capabilities:
  - template_crud:
      description: 创建、读取、更新、删除提示词模板（含元信息）
      inputs:
        - intent: str          # 模板意图标识，如 "customer_support"
        - name: str            # 模板名称
        - content: str         # 模板内容（含变量占位符，如 {{query}}）
        - author: str          # 作者ID
        - description: str?    # 可选描述
      outputs:
        - template_id: str     # 全局唯一模板ID
        - version_id: str      # 初始版本ID

  - version_control:
      description: 为已有模板添加新版本，并支持按版本ID查询内容
      inputs:
        - template_id: str
        - new_content: str
        - version: str         # 语义化版本号，如 "2.1"
      outputs:
        - version_id: str

  - ab_test_management:
      description: 配置和管理A/B测试实验
      inputs:
        - intent: str
        - versions: List[Dict] # [{version_id: str, weight: float}]
        - strategy: str = "random" # 分流策略
      outputs:
        - active: bool

  - get_active_version_for_intent:
      description: 根据意图和A/B配置，返回当前应使用的版本ID
      inputs:
        - intent: str
        - user_id: str?        # 用于一致性分流（可选）
      outputs:
        - version_id: str
        - content: str
        - test_group: str?     # A/B组别（如 "A", "B"）

  - log_evaluation:
      description: 记录某次模板调用的效果评估结果
      inputs:
        - version_id: str
        - response: str
        - metrics: Dict[str, float]  # 如 {"fluency": 4.5, "relevance": 4.2}
        - human_score: float?        # 人工评分（1-5）
      outputs:
        - log_id: str

storage:
  backend: sqlite
  schema:
    - templates (id, intent, name, description, author, created_at)
    - template_versions (id, template_id, version, content, created_at)
    - ab_tests (intent, active, strategy, created_at)
    - ab_test_versions (intent, version_id, weight)
    - evaluation_logs (version_id, response, metrics_json, human_score, timestamp)

interfaces:
  - web_api:
      - POST /templates
      - GET /templates/{id}
      - POST /ab-test/configure
      - GET /ab-test/{intent}
      - POST /evaluate