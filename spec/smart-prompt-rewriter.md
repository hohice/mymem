# smart-prompt-rewriter.spec
# 功能：智能提示词改写 —— 基于上下文和反馈，自动生成优化建议

name: SmartPromptRewriter
version: 1.0
description: |
  利用大语言模型（LLM）分析现有提示词模板的问题，
  并生成可操作的优化建议。支持团队投票反馈机制，
  形成人机协同的持续优化闭环。

capabilities:
  - analyze_and_suggest:
      description: 分析原始提示词，输出问题诊断与改写建议
      inputs:
        - original_prompt: str
        - usage_context: str   # 使用场景描述，如 "客服回复需更专业"
        - performance_data: Dict? # 可选：历史评估数据
      outputs:
        - suggestion_id: str   # 唯一建议ID
        - analysis: str        # 问题分析（如“缺乏角色定义”）
        - suggestions: List[str] # 具体改进建议列表
        - optimized_prompt: str # 改写后的完整提示词

  - vote_on_suggestion:
      description: 允许用户对AI建议进行打分和评论
      inputs:
        - suggestion_id: str
        - user_id: str
        - score: int           # 1-5 星
        - comment: str?        # 可选评论
      outputs:
        - success: bool

  - get_suggestion_feedback:
      description: 获取某条建议的聚合投票统计与评论
      inputs:
        - suggestion_id: str
      outputs:
        - avg_score: float
        - total_votes: int
        - comments: List[Dict] # {user_id, score, comment, timestamp}

  - should_adopt_suggestion:
      description: 基于投票数据判断是否应采纳该建议
      logic: |
        if total_votes >= 3 and avg_score >= 4.0:
            return True
        else:
            return False

storage:
  backend: sqlite (same as ContextEngineeringManager)
  schema:
    - suggestion_votes (suggestion_id, user_id, score, comment, timestamp)

integration:
  - depends_on: ContextEngineeringManager
  - can_trigger: ContextEngineeringManager.add_version(template_id, optimized_prompt, "auto_vX")

interfaces:
  - web_api:
      - POST /optimize
      - POST /vote/{suggestion_id}
      - GET /vote/feedback/{suggestion_id}