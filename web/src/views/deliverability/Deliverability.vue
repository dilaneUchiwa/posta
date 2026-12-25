<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  deliverabilityApi,
  type Reputation,
  type DMARCReport,
} from '../../api/deliverability'

const reputation = ref<Reputation | null>(null)
const reports = ref<DMARCReport[]>([])
const loading = ref(true)

function pct(v: number) {
  return (v * 100).toFixed(2) + '%'
}

async function load() {
  loading.value = true
  try {
    const [rep, dmarc] = await Promise.all([
      deliverabilityApi.reputation(),
      deliverabilityApi.listDMARC(0, 50),
    ])
    reputation.value = rep.data.data
    reports.value = dmarc.data.data
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="deliverability">
    <h1>Deliverability</h1>
    <p v-if="loading">Loading…</p>

    <section v-else-if="reputation" class="reputation" :class="reputation.status">
      <h2>Reputation (this month)</h2>
      <div class="metrics">
        <div><span>Sent</span><b>{{ reputation.sent }}</b></div>
        <div><span>Bounce rate</span><b>{{ pct(reputation.bounce_rate) }}</b></div>
        <div><span>Complaint rate</span><b>{{ pct(reputation.complaint_rate) }}</b></div>
        <div><span>Status</span><b class="status-badge">{{ reputation.status }}</b></div>
      </div>
      <p v-if="reputation.status === 'critical'" class="alert">
        Critical: bounce/complaint rates are near AWS SES limits. Sending may be paused — clean your lists.
      </p>
      <p v-else-if="reputation.status === 'warning'" class="warn">
        Warning: rates are elevated. Review recent campaigns and suppressions.
      </p>
    </section>

    <section class="dmarc">
      <h2>DMARC reports</h2>
      <p v-if="!reports.length" class="empty">No DMARC reports ingested yet.</p>
      <table v-else>
        <thead>
          <tr><th>Domain</th><th>Reporter</th><th>Period</th><th>Total</th><th>Pass</th><th>Fail</th></tr>
        </thead>
        <tbody>
          <tr v-for="r in reports" :key="r.id">
            <td>{{ r.domain }}</td>
            <td>{{ r.org_name }}</td>
            <td>{{ new Date(r.range_begin).toLocaleDateString() }}–{{ new Date(r.range_end).toLocaleDateString() }}</td>
            <td>{{ r.total_count }}</td>
            <td>{{ r.pass_count }}</td>
            <td>{{ r.fail_count }}</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<style scoped>
.metrics { display: grid; grid-template-columns: repeat(4, 1fr); gap: 1rem; margin: 1rem 0; }
.metrics div { display: flex; flex-direction: column; padding: 1rem; border: 1px solid #eee; border-radius: 8px; }
.metrics span { color: #777; font-size: 0.85rem; }
.metrics b { font-size: 1.4rem; }
.status-badge { text-transform: capitalize; }
.reputation.warning .status-badge { color: #b8860b; }
.reputation.critical .status-badge { color: #c0392b; }
.alert { color: #c0392b; }
.warn { color: #b8860b; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 0.5rem; border-bottom: 1px solid #f0f0f0; }
.empty { color: #777; }
</style>
