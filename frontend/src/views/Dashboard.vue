<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Bar, Doughnut } from 'vue-chartjs'
import { Chart as ChartJS, CategoryScale, LinearScale, BarElement, ArcElement, Title, Tooltip, Legend } from 'chart.js'
import api from '../composables/axios'
import StatusBadge from '../components/StatusBadge.vue'
import Pagination from '../components/Pagination.vue'
import { useAuthStore } from '../stores/auth'

ChartJS.register(CategoryScale, LinearScale, BarElement, ArcElement, Title, Tooltip, Legend)

const router = useRouter()
const auth = useAuthStore()
const stats = ref(null)
const loading = ref(true)
const assets = ref([])
const assetsTotal = ref(0)
const assetsPage = ref(1)
const assetsSearch = ref('')
const assetsLoading = ref(false)

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return 'Good Morning'
  if (h < 17) return 'Good Afternoon'
  return 'Good Evening'
})

const todayDate = computed(() => {
  return new Date().toLocaleDateString('en-US', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })
})

const userName = computed(() => auth.user?.name || 'User')

const statCards = computed(() => {
  if (!stats.value) return []
  return [
    {
      label: 'Total Assets',
      value: stats.value.total_assets,
      icon: 'cube',
      gradient: 'from-blue-500 to-indigo-600',
      lightBg: 'bg-blue-50',
      lightText: 'text-blue-600'
    },
    {
      label: 'Total Value',
      value: `$${(stats.value.total_value || 0).toLocaleString('en-US')}`,
      icon: 'currency',
      gradient: 'from-emerald-500 to-teal-600',
      lightBg: 'bg-emerald-50',
      lightText: 'text-emerald-600'
    },
    {
      label: 'Categories',
      value: stats.value.by_category?.length || 0,
      icon: 'tag',
      gradient: 'from-violet-500 to-purple-600',
      lightBg: 'bg-violet-50',
      lightText: 'text-violet-600'
    },
    {
      label: 'Available',
      value: stats.value.by_status?.available || 0,
      icon: 'check',
      gradient: 'from-amber-500 to-orange-500',
      lightBg: 'bg-amber-50',
      lightText: 'text-amber-600'
    }
  ]
})

const conditionCards = computed(() => {
  if (!stats.value?.by_condition) return []
  const map = {
    good: { label: 'Good', color: 'emerald', icon: 'check-circle' },
    fair: { label: 'Fair', color: 'amber', icon: 'exclamation' },
    poor: { label: 'Poor', color: 'red', icon: 'x-circle' }
  }
  return Object.entries(stats.value.by_condition).map(([key, val]) => ({
    key,
    count: val,
    ...(map[key] || { label: key, color: 'gray', icon: 'check-circle' })
  }))
})

const totalCondition = computed(() => {
  if (!stats.value?.by_condition) return 1
  return Object.values(stats.value.by_condition).reduce((a, b) => a + b, 0) || 1
})

function statusChartData() {
  if (!stats.value?.by_status) return null
  const labelMap = { available: 'Available', in_use: 'In Use', maintenance: 'Maintenance', disposed: 'Disposed' }
  const colorMap = { available: '#10b981', in_use: '#3b82f6', maintenance: '#f59e0b', disposed: '#ef4444' }
  const entries = Object.entries(stats.value.by_status)
  return {
    labels: entries.map(([k]) => labelMap[k] || k),
    datasets: [{
      data: entries.map(([, v]) => v),
      backgroundColor: entries.map(([k]) => colorMap[k] || '#9ca3af'),
      borderWidth: 0,
      hoverOffset: 6
    }]
  }
}

const doughnutOptions = {
  responsive: true,
  maintainAspectRatio: false,
  cutout: '72%',
  plugins: {
    legend: { position: 'bottom', labels: { padding: 16, usePointStyle: true, pointStyle: 'circle', font: { size: 12, family: 'Inter, system-ui, sans-serif' } } },
    tooltip: {
      backgroundColor: '#1e293b',
      titleFont: { family: 'Inter, system-ui, sans-serif' },
      bodyFont: { family: 'Inter, system-ui, sans-serif' },
      padding: 12,
      cornerRadius: 8,
      displayColors: true,
      boxPadding: 4
    }
  }
}

function categoryChartData() {
  if (!stats.value?.by_category) return null
  return {
    labels: stats.value.by_category.map(c => c.category_name),
    datasets: [{
      label: 'Asset Count',
      data: stats.value.by_category.map(c => c.count),
      backgroundColor: 'rgba(99, 102, 241, 0.8)',
      hoverBackgroundColor: 'rgba(99, 102, 241, 1)',
      borderRadius: 8,
      borderSkipped: false,
      barThickness: 32
    }]
  }
}

const barOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: { display: false },
    tooltip: {
      backgroundColor: '#1e293b',
      titleFont: { family: 'Inter, system-ui, sans-serif' },
      bodyFont: { family: 'Inter, system-ui, sans-serif' },
      padding: 12,
      cornerRadius: 8,
      displayColors: false
    }
  },
  scales: {
    x: { grid: { display: false }, ticks: { font: { size: 11, family: 'Inter, system-ui, sans-serif' }, color: '#94a3b8' }, border: { display: false } },
    y: { grid: { color: '#f1f5f9', drawBorder: false }, ticks: { font: { size: 11, family: 'Inter, system-ui, sans-serif' }, color: '#94a3b8', stepSize: 1 }, border: { display: false } }
  }
}

async function fetchAssets() {
  assetsLoading.value = true
  try {
    const { data } = await api.get('/assets', {
      params: { page: assetsPage.value, limit: 5, search: assetsSearch.value }
    })
    assets.value = (data.data || []).map(a => ({
      ...a,
      category_name: a.category?.name || '-'
    }))
    assetsTotal.value = data.total
  } finally {
    assetsLoading.value = false
  }
}

function onSearchAssets() {
  assetsPage.value = 1
  fetchAssets()
}

onMounted(async () => {
  try {
    const { data } = await api.get('/assets/stats')
    stats.value = data
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
  fetchAssets()
})
</script>

<template>
  <div class="dashboard-root">
    <!-- Greeting -->
    <div class="fade-in mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ greeting }}, {{ userName }}</h1>
      <p class="text-sm text-gray-500 mt-1">{{ todayDate }}</p>
    </div>

    <!-- Loading skeleton -->
    <div v-if="loading" class="space-y-6">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <div v-for="i in 4" :key="i" class="h-28 rounded-2xl bg-gray-100 animate-pulse"></div>
      </div>
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div class="h-80 rounded-2xl bg-gray-100 animate-pulse"></div>
        <div class="h-80 rounded-2xl bg-gray-100 animate-pulse"></div>
      </div>
    </div>

    <div v-else-if="stats" class="space-y-6">
      <!-- Stat Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <div
          v-for="(card, i) in statCards"
          :key="card.label"
          class="stat-card group relative overflow-hidden rounded-2xl bg-white border border-gray-100 p-5 cursor-default select-none"
          :style="{ animationDelay: `${i * 80}ms` }"
        >
          <!-- Gradient accent bar -->
          <div class="absolute top-0 left-0 right-0 h-1 bg-gradient-to-r" :class="card.gradient"></div>

          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs font-semibold uppercase tracking-wider text-gray-400">{{ card.label }}</p>
              <p class="text-2xl font-bold text-gray-900 mt-2">{{ card.value }}</p>
            </div>
            <div class="h-10 w-10 rounded-xl flex items-center justify-center transition-transform duration-300 group-hover:scale-110" :class="card.lightBg">
              <!-- cube -->
              <svg v-if="card.icon === 'cube'" class="w-5 h-5" :class="card.lightText" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" /></svg>
              <!-- currency -->
              <svg v-else-if="card.icon === 'currency'" class="w-5 h-5" :class="card.lightText" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
              <!-- tag -->
              <svg v-else-if="card.icon === 'tag'" class="w-5 h-5" :class="card.lightText" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A2 2 0 013 12V7a4 4 0 014-4z" /></svg>
              <!-- check -->
              <svg v-else-if="card.icon === 'check'" class="w-5 h-5" :class="card.lightText" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
            </div>
          </div>
        </div>
      </div>

      <!-- Condition Progress Bars -->
      <div class="slide-up bg-white rounded-2xl border border-gray-100 p-6" style="animation-delay: 350ms">
        <h3 class="text-sm font-semibold uppercase tracking-wider text-gray-400 mb-4">Asset Condition</h3>
        <div class="space-y-4">
          <div v-for="cond in conditionCards" :key="cond.key" class="flex items-center gap-4">
            <div class="w-20 text-sm font-medium text-gray-700">{{ cond.label }}</div>
            <div class="flex-1 h-3 bg-gray-100 rounded-full overflow-hidden">
              <div
                class="h-full rounded-full transition-all duration-700 ease-out"
                :class="{
                  'bg-emerald-500': cond.color === 'emerald',
                  'bg-amber-500': cond.color === 'amber',
                  'bg-red-500': cond.color === 'red',
                  'bg-gray-500': cond.color === 'gray'
                }"
                :style="{ width: `${(cond.count / totalCondition) * 100}%` }"
              ></div>
            </div>
            <div class="w-10 text-right text-sm font-semibold text-gray-700">{{ cond.count }}</div>
          </div>
        </div>
      </div>

      <!-- Charts -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div class="slide-up bg-white rounded-2xl border border-gray-100 p-6" style="animation-delay: 450ms">
          <h3 class="text-sm font-semibold uppercase tracking-wider text-gray-400 mb-5">Asset Status</h3>
          <div class="h-64">
            <Doughnut v-if="statusChartData()" :data="statusChartData()" :options="doughnutOptions" />
            <div v-else class="flex items-center justify-center h-full text-gray-400 text-sm">No data</div>
          </div>
        </div>
        <div class="slide-up bg-white rounded-2xl border border-gray-100 p-6" style="animation-delay: 550ms">
          <h3 class="text-sm font-semibold uppercase tracking-wider text-gray-400 mb-5">Assets by Category</h3>
          <div class="h-64">
            <Bar v-if="categoryChartData()" :data="categoryChartData()" :options="barOptions" />
            <div v-else class="flex items-center justify-center h-full text-gray-400 text-sm">No data</div>
          </div>
        </div>
      </div>

      <!-- Recent Assets -->
      <div class="slide-up bg-white rounded-2xl border border-gray-100 overflow-hidden" style="animation-delay: 650ms">
        <div class="p-6 pb-4">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-sm font-semibold uppercase tracking-wider text-gray-400">Recent Assets</h3>
            </div>
            <div class="relative">
              <svg class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" /></svg>
              <input
                v-model="assetsSearch"
                @input="onSearchAssets"
                placeholder="Search..."
                class="pl-9 pr-3 py-2 text-sm border border-gray-200 rounded-xl w-56 focus:outline-none focus:ring-2 focus:ring-indigo-500/40 focus:border-indigo-400 transition-all"
              />
            </div>
          </div>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full">
            <thead>
              <tr class="border-y border-gray-100 bg-gray-50/50">
                <th class="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Code</th>
                <th class="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Name</th>
                <th class="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Category</th>
                <th class="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Status</th>
                <th class="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Condition</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="assetsLoading">
                <td colspan="5" class="px-6 py-10 text-center">
                  <div class="inline-flex items-center gap-2 text-sm text-gray-400">
                    <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" /></svg>
                    Loading data...
                  </div>
                </td>
              </tr>
              <tr v-else-if="!assets.length">
                <td colspan="5" class="px-6 py-10 text-center text-sm text-gray-400">No data found</td>
              </tr>
              <tr
                v-else
                v-for="row in assets"
                :key="row.id"
                @click="router.push(`/asset/${row.id}`)"
                class="border-b border-gray-50 hover:bg-indigo-50/40 cursor-pointer transition-colors duration-150"
              >
                <td class="px-6 py-3.5 text-sm font-mono text-gray-600">{{ row.code }}</td>
                <td class="px-6 py-3.5 text-sm font-medium text-gray-900">{{ row.name }}</td>
                <td class="px-6 py-3.5 text-sm text-gray-600">{{ row.category_name }}</td>
                <td class="px-6 py-3.5"><StatusBadge :status="row.status" /></td>
                <td class="px-6 py-3.5"><StatusBadge :status="row.condition" /></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="px-6 py-4 border-t border-gray-100">
          <Pagination :page="assetsPage" :total="assetsTotal" :limit="5" @change="p => { assetsPage = p; fetchAssets() }" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dashboard-root {
  font-family: Inter, system-ui, -apple-system, sans-serif;
}

.fade-in {
  animation: fadeIn 0.5s ease-out both;
}

.stat-card {
  animation: slideUp 0.5s ease-out both;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
  transition: box-shadow 0.25s ease, transform 0.25s ease;
}
.stat-card:hover {
  box-shadow: 0 8px 25px -5px rgba(0, 0, 0, 0.08), 0 4px 10px -6px rgba(0, 0, 0, 0.04);
  transform: translateY(-2px);
}

.slide-up {
  animation: slideUp 0.5s ease-out both;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(-8px); }
  to { opacity: 1; transform: translateY(0); }
}

@keyframes slideUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
