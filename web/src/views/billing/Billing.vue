<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { billingApi, type Subscription, type Invoice } from '../../api/billing'

// Price IDs come from the Stripe dashboard; set by the operator.
const plans = [
  { key: 'starter',  name: 'Starter',  price: '$9 / mo',   emails: '25,000 emails/mo',    priceId: '' },
  { key: 'growth',   name: 'Growth',   price: '$29 / mo',  emails: '100,000 emails/mo',   priceId: '' },
  { key: 'pro',      name: 'Pro',      price: '$99 / mo',  emails: '500,000 emails/mo',   priceId: '' },
  { key: 'business', name: 'Business', price: '$349 / mo', emails: '2,000,000 emails/mo', priceId: '' },
]

const loading    = ref(true)
const checkoutKey = ref('')
const error      = ref('')
const sub        = ref<Subscription | null>(null)
const invoices   = ref<Invoice[]>([])

async function load() {
  loading.value = true
  try {
    const [subRes, invRes] = await Promise.all([
      billingApi.subscription(),
      billingApi.invoices(0, 10),
    ])
    sub.value      = subRes.data.data
    invoices.value = invRes.data.data ?? []
  } finally {
    loading.value = false
  }
}

async function subscribe(priceId: string, key: string) {
  error.value = ''
  if (!priceId) {
    error.value = 'This plan has no Stripe price configured yet.'
    return
  }
  checkoutKey.value = key
  try {
    const res = await billingApi.checkout(priceId)
    window.location.href = res.data.data.url
  } catch {
    error.value = 'Could not start checkout. Please try again.'
  } finally {
    checkoutKey.value = ''
  }
}

function fmtAmount(cents: number, currency: string) {
  return (cents / 100).toLocaleString('en-US', { style: 'currency', currency: currency.toUpperCase() })
}

function statusColor(s: string) {
  if (s === 'active' || s === 'trialing') return 'green'
  if (s === 'past_due' || s === 'unpaid') return 'red'
  return 'gray'
}

onMounted(load)
</script>

<template>
  <div class="billing">
    <h1>Billing</h1>
    <p v-if="loading">Loading…</p>

    <template v-else>
      <!-- Active subscription banner -->
      <section v-if="sub" class="sub-banner">
        <span>Current plan: <b>{{ sub.status }}</b></span>
        <span v-if="sub.current_period_end" class="period">
          Renews {{ new Date(sub.current_period_end).toLocaleDateString() }}
        </span>
        <span class="badge" :class="statusColor(sub.status)">{{ sub.status }}</span>
      </section>

      <!-- Plan cards -->
      <p v-if="error" class="error">{{ error }}</p>
      <div class="plans">
        <div v-for="p in plans" :key="p.key" class="plan">
          <h2>{{ p.name }}</h2>
          <div class="price">{{ p.price }}</div>
          <div class="emails">{{ p.emails }}</div>
          <button :disabled="checkoutKey === p.key" @click="subscribe(p.priceId, p.key)">
            {{ checkoutKey === p.key ? 'Redirecting…' : 'Subscribe' }}
          </button>
        </div>
      </div>

      <!-- Invoice history -->
      <section class="invoices">
        <h2>Invoice history</h2>
        <p v-if="!invoices.length" class="empty">No invoices yet.</p>
        <table v-else>
          <thead><tr><th>Date</th><th>Amount</th><th>Status</th><th></th></tr></thead>
          <tbody>
            <tr v-for="inv in invoices" :key="inv.id">
              <td>{{ new Date(inv.created_at).toLocaleDateString() }}</td>
              <td>{{ fmtAmount(inv.amount_due, inv.currency) }}</td>
              <td>{{ inv.status }}</td>
              <td><a v-if="inv.hosted_url" :href="inv.hosted_url" target="_blank">View</a></td>
            </tr>
          </tbody>
        </table>
      </section>
    </template>
  </div>
</template>

<style scoped>
.sub-banner { display: flex; align-items: center; gap: 1rem; padding: 0.75rem 1rem; background: #f0f4ff; border-radius: 8px; margin-bottom: 1rem; }
.period { color: #777; font-size: 0.9rem; }
.badge { padding: 0.2rem 0.6rem; border-radius: 999px; font-size: 0.8rem; text-transform: capitalize; }
.badge.green { background: #d4f4e3; color: #1a7f4b; }
.badge.red   { background: #fde8e8; color: #c0392b; }
.badge.gray  { background: #eee;    color: #555; }
.error { color: #c0392b; margin-bottom: 0.5rem; }
.plans { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin: 1rem 0; }
.plan  { border: 1px solid #eee; border-radius: 10px; padding: 1.25rem; text-align: center; }
.price { font-size: 1.6rem; font-weight: 700; margin: 0.5rem 0; }
.emails { color: #777; margin-bottom: 1rem; }
button { padding: 0.5rem 1rem; cursor: pointer; }
.invoices { margin-top: 2rem; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 0.5rem; border-bottom: 1px solid #f0f0f0; }
.empty { color: #777; }
</style>
