import api from './client'
import type { PaginatedResponse, ApiResponse } from './types'

export interface SandboxMessage {
  id: number
  from: string
  to: string[]
  subject: string
  html_body: string
  text_body: string
  raw: string
  spam_score: number
  created_at: string
}

export const sandboxApi = {
  list(page = 0, size = 20) {
    return api.get<PaginatedResponse<SandboxMessage>>('/workspaces/current/sandbox/messages', {
      params: { page, size },
    })
  },
  get(id: number) {
    return api.get<ApiResponse<SandboxMessage>>(`/workspaces/current/sandbox/messages/${id}`)
  },
  delete(id: number) {
    return api.delete(`/workspaces/current/sandbox/messages/${id}`)
  },
  clear() {
    return api.delete('/workspaces/current/sandbox/messages')
  },
}
