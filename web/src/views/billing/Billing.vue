<script setup lang="ts">
import { ref } from 'vue'
import { billingApi } from '../../api/billing'

// Price IDs come from the Stripe dashboard; wired here as the public plan catalogue.
const plans = [
  { key: 'starter', name: 'Starter', price: '$9 / mo', emails: '25,000 emails', priceId: '' },
  { key: 'growth', name: 'Growth', price: '$29 / mo', emails: '100,000 emails', priceId: '' },
  { key: 'pro', name: 'Pro', price: '$99 / mo', emails: '500,000 emails', priceId: '' },
  { key: 'business', name: 'Business', price: '$349 / mo', emails: '2,000,000 emails', priceId: '' },
]

const loading = ref('')
const error = ref('')

async function subscribe(priceId: string, key: string) {
  error.value = ''
  if (!priceId) {
    error.value = 'This plan has no Stripe price configured yet.'
    return
  }
  loading.value = key
  try {
    const res = await billingApi.checkout(priceId)
    window.location.href = res.data.data.url
  } catch {
    error.value = 'Could not start checkout. Please try again.'
  } finally {
    loading.value = ''
  }
}
</script>

<template>
  <div class="billing">
    <h1>Billing</h1>
    <p class="intro">Choose a plan. Checkout is handled securely by Stripe.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="plans">
      <div v-for="p in plans" :key="p.key" class="plan">
        <h2>{{ p.name }}</h2>
        <div class="price">{{ p.price }}</div>
        <div class="emails">{{ p.emails }}</div>
        <button :disabled="loading === p.key" @click="subscribe(p.priceId, p.key)">
          {{ loading === p.key ? 'Redirecting…' : 'Subscribe' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.intro { color: #777; }
.error { color: #c0392b; }
.plans { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-top: 1rem; }
.plan { border: 1px solid #eee; border-radius: 10px; padding: 1.25rem; text-align: center; }
.price { font-size: 1.6rem; font-weight: 700; margin: 0.5rem 0; }
.emails { color: #777; margin-bottom: 1rem; }
button { padding: 0.5rem 1rem; }
</style>
