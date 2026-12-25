import api from './client'
import type { PaginatedResponse, ApiResponse } from './types'

export interface Reputation {
  sent: number
  bounces: number
  complaints: number
  bounce_rate: number
  complaint_rate: number
  status: 'healthy' | 'warning' | 'critical'
}

export interface DMARCReport {
  id: number
  domain: string
  org_name: string
  report_id: string
  range_begin: string
  range_end: string
  total_count: number
  pass_count: number
  fail_count: number
  created_at: string
}

export const deliverabilityApi = {
  reputation() {
    return api.get<ApiResponse<Reputation>>('/workspaces/current/deliverability/reputation')
  },
  listDMARC(page = 0, size = 20) {
    return api.get<PaginatedResponse<DMARCReport>>('/workspaces/current/deliverability/dmarc/reports', {
      params: { page, size },
    })
  },
  ingestDMARC(xml: string) {
    return api.post<ApiResponse<DMARCReport>>('/workspaces/current/deliverability/dmarc/reports', xml, {
      headers: { 'Content-Type': 'application/xml' },
    })
  },
}
