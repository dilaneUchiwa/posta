<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { billingApi, type Subscription, type Invoice, type Usage } from '../../api/billing'

// Price IDs come from the Stripe dashboard; set by the operator.
const plans = [
  { key: 'starter',  name: 'Starter',  price: '$9 / mo',   emails: '25,000 emails/mo',    priceId: '' },
  { key: 'growth',   name: 'Growth',   price: '$29 / mo',  emails: '100,000 emails/mo',   priceId: '' },
  { key: 'pro',      name: 'Pro',      price: '$99 / mo',  emails: '500,000 emails/mo',   priceId: '' },
  { key: 'business', name: 'Business', price: '$349 / mo', emails: '2,000,000 emails/mo', priceId: '' },
]

const loading      = ref(true)
const checkoutKey  = ref('')
const portalLoading = ref(false)
const error        = ref('')
const sub          = ref<Subscription | null>(null)
const usage        = ref<Usage | null>(null)
const invoices     = ref<Invoice[]>([])

const usageBar = computed(() => {
  if (!usage.value || usage.value.limit === 0) return null
  const pct = Math.min(usage.value.percent, 100)
  const color = pct >= 90 ? '#c0392b' : pct >= 70 ? '#e67e22' : '#27ae60'
  return { pct, color }
})

async function load() {
  loading.value = true
  try {
    const [subRes, usageRes, invRes] = await Promise.all([
      billingApi.subscription(),
      billingApi.usage(),
      billingApi.invoices(0, 10),
    ])
    sub.value      = subRes.data.data
    usage.value    = usageRes.data.data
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

async function openPortal() {
  error.value = ''
  portalLoading.value = true
  try {
    const res = await billingApi.portal()
    window.location.href = res.data.data.url
  } catch {
    error.value = 'Could not open billing portal. Please try again.'
  } finally {
    portalLoading.value = false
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
        <div class="sub-left">
          <span>Subscription: <b>{{ sub.status }}</b></span>
          <span v-if="sub.current_period_end" class="period">
            · renews {{ new Date(sub.current_period_end).toLocaleDateString() }}
          </span>
          <span class="badge" :class="statusColor(sub.status)">{{ sub.status }}</span>
        </div>
        <button class="btn-secondary" :disabled="portalLoading" @click="openPortal">
          {{ portalLoading ? 'Opening…' : 'Manage subscription' }}
        </button>
      </section>

      <!-- Usage bar -->
      <section v-if="usage && usage.limit > 0" class="usage">
        <div class="usage-header">
          <span>Emails this month</span>
          <span><b>{{ usage.sent.toLocaleString() }}</b> / {{ usage.limit.toLocaleString() }}</span>
        </div>
        <div class="bar-track">
          <div
            class="bar-fill"
            :style="{ width: usageBar!.pct + '%', background: usageBar!.color }"
          />
        </div>
        <p v-if="usageBar && usageBar.pct >= 90" class="warn-usage">
          You are near your monthly limit. Upgrade to avoid rejected sends.
        </p>
      </section>
      <section v-else-if="usage && usage.limit === 0 && usage.sent > 0" class="usage">
        <span>Emails this month: <b>{{ usage.sent.toLocaleString() }}</b> (unlimited plan)</span>
      </section>

      <!-- Plan cards -->
      <h2 class="plans-heading">{{ sub ? 'Change plan' : 'Choose a plan' }}</h2>
      <p v-if="error" class="error">{{ error }}</p>
      <div class="plans">
        <div v-for="p in plans" :key="p.key" class="plan">
          <h3>{{ p.name }}</h3>
          <div class="price">{{ p.price }}</div>
          <div class="emails">{{ p.emails }}</div>
          <button :disabled="checkoutKey === p.key" @click="subscribe(p.priceId, p.key)">
            {{ checkoutKey === p.key ? 'Redirecting…' : (sub ? 'Switch' : 'Subscribe') }}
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
.sub-banner  { display: flex; justify-content: space-between; align-items: center; padding: 0.75rem 1rem; background: #f0f4ff; border-radius: 8px; margin-bottom: 1rem; }
.sub-left    { display: flex; align-items: center; gap: 0.5rem; }
.period      { color: #777; font-size: 0.9rem; }
.badge       { padding: 0.2rem 0.6rem; border-radius: 999px; font-size: 0.8rem; text-transform: capitalize; }
.badge.green { background: #d4f4e3; color: #1a7f4b; }
.badge.red   { background: #fde8e8; color: #c0392b; }
.badge.gray  { background: #eee;    color: #555; }
.btn-secondary { padding: 0.4rem 0.9rem; border: 1px solid #ccc; border-radius: 6px; background: #fff; cursor: pointer; }
.usage         { margin: 1rem 0; }
.usage-header  { display: flex; justify-content: space-between; margin-bottom: 0.4rem; font-size: 0.9rem; color: #555; }
.bar-track     { height: 8px; background: #eee; border-radius: 999px; overflow: hidden; }
.bar-fill      { height: 100%; border-radius: 999px; transition: width 0.4s; }
.warn-usage    { color: #e67e22; font-size: 0.85rem; margin-top: 0.4rem; }
.plans-heading { margin: 1.5rem 0 0.75rem; }
.error         { color: #c0392b; margin-bottom: 0.5rem; }
.plans         { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin: 1rem 0; }
.plan          { border: 1px solid #eee; border-radius: 10px; padding: 1.25rem; text-align: center; }
.price         { font-size: 1.6rem; font-weight: 700; margin: 0.5rem 0; }
.emails        { color: #777; margin-bottom: 1rem; }
button         { padding: 0.5rem 1rem; cursor: pointer; }
.invoices      { margin-top: 2rem; }
table          { width: 100%; border-collapse: collapse; }
th, td         { text-align: left; padding: 0.5rem; border-bottom: 1px solid #f0f0f0; }
.empty         { color: #777; }
</style>
