<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { sandboxApi, type SandboxMessage } from '../../api/sandbox'

const messages = ref<SandboxMessage[]>([])
const selected = ref<SandboxMessage | null>(null)
const loading = ref(true)
const tab = ref<'preview' | 'html' | 'raw'>('preview')

async function load() {
  loading.value = true
  try {
    const res = await sandboxApi.list(0, 50)
    messages.value = res.data.data
  } finally {
    loading.value = false
  }
}

async function open(id: number) {
  const res = await sandboxApi.get(id)
  selected.value = res.data.data
  tab.value = 'preview'
}

async function remove(id: number) {
  await sandboxApi.delete(id)
  if (selected.value?.id === id) selected.value = null
  await load()
}

async function clearAll() {
  await sandboxApi.clear()
  selected.value = null
  await load()
}

onMounted(load)
</script>

<template>
  <div class="testing-inbox">
    <div class="header">
      <h1>Testing Inbox</h1>
      <button v-if="messages.length" @click="clearAll">Clear all</button>
    </div>

    <p v-if="loading">Loading…</p>
    <p v-else-if="!messages.length" class="empty">
      No captured messages yet. Point a sandbox-type server at this workspace to capture test emails without sending them.
    </p>

    <div v-else class="layout">
      <ul class="list">
        <li
          v-for="m in messages"
          :key="m.id"
          :class="{ active: selected?.id === m.id }"
          @click="open(m.id)"
        >
          <strong>{{ m.subject || '(no subject)' }}</strong>
          <span>{{ m.to.join(', ') }}</span>
          <small>{{ new Date(m.created_at).toLocaleString() }}</small>
        </li>
      </ul>

      <div v-if="selected" class="detail">
        <div class="detail-head">
          <div>
            <div><b>From:</b> {{ selected.from }}</div>
            <div><b>To:</b> {{ selected.to.join(', ') }}</div>
            <div><b>Subject:</b> {{ selected.subject }}</div>
            <div v-if="selected.spam_score >= 0"><b>Spam score:</b> {{ selected.spam_score }}</div>
          </div>
          <button @click="remove(selected.id)">Delete</button>
        </div>

        <div class="tabs">
          <button :class="{ on: tab === 'preview' }" @click="tab = 'preview'">Preview</button>
          <button :class="{ on: tab === 'html' }" @click="tab = 'html'">HTML</button>
          <button :class="{ on: tab === 'raw' }" @click="tab = 'raw'">Raw</button>
        </div>

        <iframe v-if="tab === 'preview'" :srcdoc="selected.html_body" class="preview" />
        <pre v-else-if="tab === 'html'">{{ selected.html_body }}</pre>
        <pre v-else>{{ selected.raw }}</pre>
      </div>
    </div>
  </div>
</template>

<style scoped>
.header { display: flex; justify-content: space-between; align-items: center; }
.layout { display: grid; grid-template-columns: 320px 1fr; gap: 1rem; }
.list { list-style: none; padding: 0; margin: 0; border-right: 1px solid #eee; }
.list li { display: flex; flex-direction: column; padding: 0.6rem; cursor: pointer; border-bottom: 1px solid #f0f0f0; }
.list li.active { background: #f5f7ff; }
.detail-head { display: flex; justify-content: space-between; gap: 1rem; }
.tabs { margin: 0.75rem 0; display: flex; gap: 0.5rem; }
.tabs .on { font-weight: 700; }
.preview { width: 100%; height: 480px; border: 1px solid #eee; }
pre { white-space: pre-wrap; word-break: break-word; background: #fafafa; padding: 0.75rem; max-height: 480px; overflow: auto; }
.empty { color: #777; }
</style>
