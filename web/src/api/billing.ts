import api from './client'
import type { ApiResponse, PaginatedResponse } from './types'

export interface CheckoutResult {
  url: string
}

export interface Subscription {
  id: number
  user_id: number
  workspace_id: number | null
  stripe_customer_id: string
  stripe_subscription_id: string
  status: 'active' | 'trialing' | 'past_due' | 'canceled' | 'unpaid'
  current_period_end: string | null
  created_at: string
  updated_at: string
}

export interface Invoice {
  id: number
  stripe_invoice_id: string
  amount_due: number
  currency: string
  status: string
  hosted_url: string
  created_at: string
}

export interface Usage {
  sent: number
  limit: number
  percent: number
}

export const billingApi = {
  subscription() {
    return api.get<ApiResponse<Subscription | null>>('/workspaces/current/billing/subscription')
  },

  usage() {
    return api.get<ApiResponse<Usage>>('/workspaces/current/billing/usage')
  },

  invoices(page = 0, size = 20) {
    return api.get<PaginatedResponse<Invoice>>('/workspaces/current/billing/invoices', {
      params: { page, size },
    })
  },

  checkout(priceId: string) {
    return api.post<ApiResponse<CheckoutResult>>('/workspaces/current/billing/checkout', {
      price_id: priceId,
    })
  },

  portal() {
    return api.post<ApiResponse<CheckoutResult>>('/workspaces/current/billing/portal', {})
  },
}
