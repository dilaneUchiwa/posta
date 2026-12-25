import api from './client'
import type { ApiResponse } from './types'

export interface CheckoutResult {
  url: string
}

export const billingApi = {
  checkout(priceId: string) {
    return api.post<ApiResponse<CheckoutResult>>('/workspaces/current/billing/checkout', {
      price_id: priceId,
    })
  },
}
