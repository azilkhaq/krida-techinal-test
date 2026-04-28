<script setup>
import { ref, onMounted } from 'vue'
import api from '../composables/axios'
import Modal from '../components/Modal.vue'
import FormInput from '../components/FormInput.vue'
import StatusBadge from '../components/StatusBadge.vue'
import Pagination from '../components/Pagination.vue'

const items = ref([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const showModal = ref(false)
const showReturn = ref(false)
const returnId = ref(null)

const form = ref({ asset_id: '', borrower: '', borrow_date: '', notes: '' })
const returnForm = ref({ return_date: '', notes: '' })
const assets = ref([])

async function fetchData() {
  loading.value = true
  try {
    const { data } = await api.get('/loans', { params: { page: page.value, limit: 10 } })
    items.value = data.data
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function fetchAssets() {
  const { data } = await api.get('/assets', { params: { limit: 100, status: 'available' } })
  assets.value = data.data
}

function openCreate() {
  form.value = { asset_id: '', borrower: '', borrow_date: '', notes: '' }
  showModal.value = true
  fetchAssets()
}

async function save() {
  await api.post('/loans', { ...form.value, asset_id: Number(form.value.asset_id) })
  showModal.value = false
  fetchData()
}

function openReturn(row) {
  returnId.value = row.id
  returnForm.value = { return_date: '', notes: '' }
  showReturn.value = true
}

async function submitReturn() {
  await api.put(`/loans/${returnId.value}/return`, returnForm.value)
  showReturn.value = false
  fetchData()
}

onMounted(fetchData)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-gray-900">Loans</h1>
      <button @click="openCreate" class="inline-flex items-center gap-2 bg-indigo-600 text-white px-4 py-2.5 rounded-xl text-sm font-medium hover:bg-indigo-700 transition-colors duration-150 shadow-sm">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" /></svg>
        Borrow Asset
      </button>
    </div>

    <!-- Table -->
    <div class="overflow-x-auto bg-white rounded-2xl border border-gray-100 shadow-sm">
      <table class="min-w-full">
        <thead>
          <tr class="border-b border-gray-100 bg-gray-50/60">
            <th class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Asset</th>
            <th class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Borrower</th>
            <th class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Borrow Date</th>
            <th class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Return Date</th>
            <th class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">Status</th>
            <th class="px-6 py-3.5 text-right text-xs font-semibold uppercase tracking-wider text-gray-400">Actions</th>
          </tr>
        </thead>
        <tbody>
          <!-- Loading -->
          <tr v-if="loading">
            <td colspan="6" class="px-6 py-12 text-center">
              <div class="inline-flex items-center gap-2 text-sm text-gray-400">
                <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" /></svg>
                Loading data...
              </div>
            </td>
          </tr>

          <!-- Empty -->
          <tr v-else-if="!items.length">
            <td colspan="6" class="px-6 py-12 text-center">
              <div class="flex flex-col items-center text-gray-400">
                <svg class="h-10 w-10 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4" /></svg>
                <p class="text-sm">No loans yet</p>
              </div>
            </td>
          </tr>

          <!-- Rows -->
          <tr v-else v-for="row in items" :key="row.id" class="border-b border-gray-50 hover:bg-indigo-50/30 transition-colors duration-150">
            <td class="px-6 py-3.5">
              <div>
                <p class="text-sm font-medium text-gray-900">{{ row.asset?.name }}</p>
                <p class="text-xs text-gray-400 font-mono">{{ row.asset?.code }}</p>
              </div>
            </td>
            <td class="px-6 py-3.5 text-sm text-gray-700">{{ row.borrower }}</td>
            <td class="px-6 py-3.5 text-sm text-gray-600">{{ row.borrow_date?.split('T')[0] }}</td>
            <td class="px-6 py-3.5 text-sm text-gray-600">{{ row.return_date?.split('T')[0] || '-' }}</td>
            <td class="px-6 py-3.5"><StatusBadge :status="row.status" /></td>
            <td class="px-6 py-3.5 text-right">
              <button
                v-if="row.status === 'borrowed'"
                @click="openReturn(row)"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-emerald-600 hover:bg-emerald-50 transition-colors duration-150"
              >
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
                Return
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :total="total" :limit="10" @change="p => { page = p; fetchData() }" />

    <!-- Borrow Modal -->
    <Modal :show="showModal" title="Borrow Asset" @close="showModal = false">
      <form @submit.prevent="save" class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5">Asset</label>
          <select v-model="form.asset_id" required class="w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150">
            <option value="">Select asset</option>
            <option v-for="a in assets" :key="a.id" :value="a.id">{{ a.name }} ({{ a.code }})</option>
          </select>
        </div>
        <FormInput label="Borrower" v-model="form.borrower" required />
        <FormInput label="Borrow Date" v-model="form.borrow_date" type="date" required />
        <FormInput label="Notes" v-model="form.notes" />
        <div class="flex justify-end gap-3 pt-3 border-t border-gray-100">
          <button type="button" @click="showModal = false" class="px-4 py-2.5 text-sm font-medium text-gray-700 bg-white border border-gray-200 rounded-xl hover:bg-gray-50 transition-colors duration-150">
            Cancel
          </button>
          <button type="submit" class="px-5 py-2.5 text-sm font-medium bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 shadow-sm transition-colors duration-150">
            Save
          </button>
        </div>
      </form>
    </Modal>

    <!-- Return Modal -->
    <Modal :show="showReturn" title="Return Asset" @close="showReturn = false">
      <form @submit.prevent="submitReturn" class="space-y-4">
        <FormInput label="Return Date" v-model="returnForm.return_date" type="date" required />
        <FormInput label="Notes" v-model="returnForm.notes" />
        <div class="flex justify-end gap-3 pt-3 border-t border-gray-100">
          <button type="button" @click="showReturn = false" class="px-4 py-2.5 text-sm font-medium text-gray-700 bg-white border border-gray-200 rounded-xl hover:bg-gray-50 transition-colors duration-150">
            Cancel
          </button>
          <button type="submit" class="px-5 py-2.5 text-sm font-medium bg-emerald-600 text-white rounded-xl hover:bg-emerald-700 shadow-sm transition-colors duration-150">
            Return
          </button>
        </div>
      </form>
    </Modal>
  </div>
</template>
