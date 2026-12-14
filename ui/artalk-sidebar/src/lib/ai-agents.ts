import { api } from './api'

export type AgentTriggerMode = 'mention' | 'auto' | 'reply'
export type AgentContextMode = 'thread' | 'page' | 'both' | 'none'

export interface AIAgent {
  id: number
  name: string
  email: string
  link: string
  enabled: boolean
  priority: number
  site_names: string[]
  path_patterns: string[]
  out_of_scope_reply: string
  trigger_mode: AgentTriggerMode
  wake_words: string[]
  prompt: string
  content_selector: string
  exclude_selectors: string[]
  context_mode: AgentContextMode
  max_context_messages: number
  max_rounds: number
  max_page_chars: number
  max_reply_chars: number
  draft: boolean
  api_type: string
  base_url: string
  api_key_set: boolean
  model: string
  max_tokens: number
  disable_thinking: boolean | null
  daily_limit: number
  user_hourly_limit: number
  rate_limit_message: string
  user_id: number
  created_at: string
  updated_at: string
}

export interface AIAgentSave extends Partial<Omit<AIAgent, 'id' | 'api_key_set' | 'user_id' | 'created_at' | 'updated_at'>> {
  name: string
  email: string
  api_key?: string
  clear_api_key?: boolean
}

export interface AIAgentPreview {
  path: string
  in_scope: boolean
  matched_pattern: string
  scope_reason: string
  selector: string
  text: string
  text_length: number
  error: string
}

export interface AIAgentLog {
  id: number
  agent_id: number
  agent_name: string
  comment_id: number
  reply_comment_id: number
  user_id: number
  site_name: string
  page_key: string
  page_url: string
  trigger: string
  status: string
  model: string
  response: string
  error: string
  created_at: string
}

export const aiAgentApi = {
  list: () => api<{ count: number; enabled: boolean; ready: boolean; agents: AIAgent[] }>('/ai-agents'),
  create: (body: AIAgentSave) => api<AIAgent>('/ai-agents', { method: 'POST', body }),
  update: (id: number, body: AIAgentSave) => api<AIAgent>(`/ai-agents/${id}`, { method: 'PUT', body }),
  remove: (id: number) => api<unknown>(`/ai-agents/${id}`, { method: 'DELETE' }),
  test: (id: number, body: { url: string; site_name?: string }) =>
    api<AIAgentPreview>(`/ai-agents/${id}/test`, { method: 'POST', body }),
  logs: (query: { agent_id?: number; status?: string; limit?: number; offset?: number } = {}) =>
    api<{ count: number; logs: AIAgentLog[] }>('/ai-agents/logs', { query }),
}
