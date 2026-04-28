<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '../composables/axios'
import StatusBadge from '../components/StatusBadge.vue'

const route = useRoute()
const router = useRouter()
const asset = ref(null)
const loading = ref(true)
const imageUrl = ref(null)
const docUrl = ref(null)

async function fetchAsset() {
  loading.value = true
  try {
    const { data } = await api.get(`/assets/${route.params.id}`)
    asset.value = data

    const fileRequests = []
    if (data.image_url) {
      fileRequests.push(
        api.get(`/assets/${data.id}/file`, { params: { type: 'image' } })
          .then(res => { imageUrl.value = res.data.url })
          .catch(() => { imageUrl.value = null })
      )
    }
    if (data.document_url) {
      fileRequests.push(
        api.get(`/assets/${data.id}/file`, { params: { type: 'document' } })
          .then(res => { docUrl.value = res.data.url })
          .catch(() => { docUrl.value = null })
      )
    }
    await Promise.all(fileRequests)
  } catch {
    alert('Failed to load asset data')
    router.push('/asset')
  } finally {
    loading.value = false
  }
}

function formatCurrency(val) {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', minimumFractionDigits: 0 }).format(val || 0)
}

function formatDate(val) {
  if (!val) return '-'
  const d = new Date(val)
  return d.toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' })
}

function getDocIcon(url) {
  if (!url) return 'file'
  const ext = url.split('.').pop().toLowerCase()
  if (ext === 'pdf') return 'pdf'
  if (['doc', 'docx'].includes(ext)) return 'word'
  if (['xls', 'xlsx'].includes(ext)) return 'excel'
  return 'file'
}

onMounted(fetchAsset)
</script>

<template>
  <div>
    <!-- Header -->
    <div class="flex items-center gap-3 mb-6">
      <button @click="router.push('/asset')" class="inline-flex items-center gap-1 text-gray-600 hover:text-gray-900 transition-colors">
        <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" /></svg>
        Back
      </button>
      <h1 class="text-2xl font-bold">Asset Detail</h1>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="flex items-center justify-center py-20">
      <div class="text-gray-500">Loading...</div>
    </div>

    <!-- Content -->
    <div v-else-if="asset" class="space-y-6">
      <!-- Top: Image + Info -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Foto -->
        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-sm font-medium text-gray-500 uppercase mb-3">Asset Photo</h2>
          <div v-if="imageUrl" class="flex items-center justify-center">
            <img :src="imageUrl" :alt="asset.name" class="max-h-72 rounded-lg object-contain w-full" />
          </div>
          <div v-else class="flex flex-col items-center justify-center py-12 text-gray-400">
            <svg class="h-16 w-16 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
            <p class="text-sm">No photo yet</p>
          </div>
        </div>

        <!-- Info -->
        <div class="lg:col-span-2 bg-white rounded-lg shadow p-6">
          <div class="flex items-start justify-between mb-4">
            <div>
              <h2 class="text-xl font-bold text-gray-900">{{ asset.name }}</h2>
              <p class="text-sm text-gray-500 mt-0.5">{{ asset.code }}</p>
            </div>
            <div class="flex gap-2">
              <StatusBadge :status="asset.status" />
              <StatusBadge :status="asset.condition" />
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-6">
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Category</p>
              <p class="text-sm text-gray-900 mt-1">{{ asset.category?.name || '-' }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Location</p>
              <p class="text-sm text-gray-900 mt-1">{{ asset.location?.name || '-' }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Purchase Date</p>
              <p class="text-sm text-gray-900 mt-1">{{ formatDate(asset.purchase_date) }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Purchase Cost</p>
              <p class="text-sm text-gray-900 mt-1">{{ formatCurrency(asset.purchase_cost) }}</p>
            </div>
            <div class="sm:col-span-2" v-if="asset.description">
              <p class="text-xs font-medium text-gray-500 uppercase">Description</p>
              <p class="text-sm text-gray-900 mt-1">{{ asset.description }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Created</p>
              <p class="text-sm text-gray-900 mt-1">{{ formatDate(asset.created_at) }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase">Updated</p>
              <p class="text-sm text-gray-900 mt-1">{{ formatDate(asset.updated_at) }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Dokumen -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-sm font-medium text-gray-500 uppercase mb-3">Asset Document</h2>
        <div v-if="docUrl">
          <!-- PDF Preview -->
          <div v-if="asset.document_url && asset.document_url.toLowerCase().endsWith('.pdf')" class="space-y-3">
            <iframe :src="docUrl" class="w-full h-[500px] rounded-lg border border-gray-200"></iframe>
            <div class="flex justify-end">
              <a :href="docUrl" target="_blank" class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-blue-700 bg-blue-50 rounded-md hover:bg-blue-100 transition-colors">
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" /></svg>
                Open in New Tab
              </a>
            </div>
          </div>

          <!-- Non-PDF Document -->
          <div v-else class="flex items-center justify-between p-4 bg-gray-50 rounded-lg border border-gray-200">
            <div class="flex items-center gap-3">
              <!-- Word icon -->
              <div v-if="getDocIcon(asset.document_url) === 'word'" class="h-10 w-10 rounded-lg bg-blue-100 flex items-center justify-center">
                <svg class="h-5 w-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
              </div>
              <!-- Excel icon -->
              <div v-else-if="getDocIcon(asset.document_url) === 'excel'" class="h-10 w-10 rounded-lg bg-green-100 flex items-center justify-center">
                <svg class="h-5 w-5 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M3 14h18m-9-4v8m-7 0h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" /></svg>
              </div>
              <!-- Generic file icon -->
              <div v-else class="h-10 w-10 rounded-lg bg-gray-100 flex items-center justify-center">
                <svg class="h-5 w-5 text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
              </div>
              <div>
                <p class="text-sm font-medium text-gray-900">Document available</p>
                <p class="text-xs text-gray-500">Click to download</p>
              </div>
            </div>
            <a :href="docUrl" target="_blank" class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-blue-700 bg-blue-50 rounded-md hover:bg-blue-100 transition-colors">
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" /></svg>
              Download
            </a>
          </div>
        </div>
        <div v-else class="flex flex-col items-center justify-center py-8 text-gray-400">
          <svg class="h-12 w-12 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          <p class="text-sm">No document yet</p>
        </div>
      </div>
    </div>
  </div>
</template>
