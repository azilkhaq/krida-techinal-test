<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../composables/axios'
import Modal from '../components/Modal.vue'
import FormInput from '../components/FormInput.vue'
import StatusBadge from '../components/StatusBadge.vue'
import Pagination from '../components/Pagination.vue'
import FileUploader from '../components/FileUploader.vue'

const router = useRouter()
const items = ref([])
const total = ref(0)
const page = ref(1)
const search = ref('')
const loading = ref(false)
const showModal = ref(false)
const editing = ref(null)
const saving = ref(false)
const categories = ref([])
const locations = ref([])
const imageUploaderRef = ref(null)
const docUploaderRef = ref(null)
const imageFile = ref(null)
const docFile = ref(null)

const form = ref({
  name: '', code: '', category_id: '', location_id: '',
  status: 'available', condition: 'good',
  purchase_date: '', purchase_cost: 0, description: ''
})

const columns = [
  { key: 'code', label: 'Code' },
  { key: 'name', label: 'Name' },
  { key: 'category', label: 'Category' },
  { key: 'location', label: 'Location' },
  { key: 'status', label: 'Status' },
  { key: 'condition', label: 'Condition' }
]

async function fetchData() {
  loading.value = true
  try {
    const { data } = await api.get('/assets', { params: { page: page.value, limit: 10, search: search.value } })
    items.value = data.data
    total.value = data.total

  } finally {
    loading.value = false
  }
}

async function fetchOptions() {
  const [catRes, locRes] = await Promise.all([
    api.get('/categories', { params: { limit: 100 } }),
    api.get('/locations', { params: { limit: 100 } })
  ])
  categories.value = catRes.data.data
  locations.value = locRes.data.data
}

function openCreate() {
  editing.value = null
  form.value = { name: '', code: '', category_id: '', location_id: '', status: 'available', condition: 'good', purchase_date: '', purchase_cost: 0, description: '' }
  imageFile.value = null
  docFile.value = null
  showModal.value = true
}

function openEdit(row) {
  editing.value = row.id
  form.value = {
    name: row.name, code: row.code,
    category_id: row.category_id, location_id: row.location_id,
    status: row.status, condition: row.condition,
    purchase_date: row.purchase_date, purchase_cost: row.purchase_cost,
    description: row.description
  }
  imageFile.value = null
  docFile.value = null
  showModal.value = true
}

async function uploadFile(assetId, file, type) {
  const fd = new FormData()
  fd.append('file', file)
  fd.append('type', type)
  await api.post(`/assets/${assetId}/upload`, fd, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

async function save() {
  saving.value = true
  try {
    const payload = { ...form.value, category_id: Number(form.value.category_id), location_id: Number(form.value.location_id), purchase_cost: Number(form.value.purchase_cost) }
    let assetId = editing.value

    if (editing.value) {
      await api.put(`/assets/${editing.value}`, payload)
    } else {
      const { data } = await api.post('/assets', payload)
      assetId = data.id
    }

    const uploads = []
    if (imageFile.value) uploads.push(uploadFile(assetId, imageFile.value, 'image'))
    if (docFile.value) uploads.push(uploadFile(assetId, docFile.value, 'document'))
    if (uploads.length) await Promise.all(uploads)

    showModal.value = false
    imageFile.value = null
    docFile.value = null
    fetchData()
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to save')
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  if (!confirm(`Delete asset "${row.name}"?`)) return
  await api.delete(`/assets/${row.id}`)
  fetchData()
}

function goDetail(row) {
  router.push(`/asset/${row.id}`)
}

onMounted(() => {
  fetchData()
  fetchOptions()
})
</script>

<template>
  <div>
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-gray-900">Assets</h1>
      <button @click="openCreate" class="inline-flex items-center gap-2 bg-indigo-600 text-white px-4 py-2.5 rounded-xl text-sm font-medium hover:bg-indigo-700 transition-colors duration-150 shadow-sm">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" /></svg>
        Add Asset
      </button>
    </div>

    <!-- Search -->
    <div class="mb-5">
      <div class="relative">
        <svg class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" /></svg>
        <input v-model="search" @input="fetchData" placeholder="Search assets..."
          class="pl-10 pr-4 py-2.5 text-sm border border-gray-200 rounded-xl w-72 focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150" />
      </div>
    </div>

    <!-- Table -->
    <div class="overflow-x-auto bg-white rounded-2xl border border-gray-100 shadow-sm">
      <table class="min-w-full">
        <thead>
          <tr class="border-b border-gray-100 bg-gray-50/60">
            <th v-for="col in columns" :key="col.key" class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400">{{ col.label }}</th>
            <th class="px-6 py-3.5 text-right text-xs font-semibold uppercase tracking-wider text-gray-400">Actions</th>
          </tr>
        </thead>
        <tbody>
          <!-- Loading -->
          <tr v-if="loading">
            <td :colspan="columns.length + 1" class="px-6 py-12 text-center">
              <div class="inline-flex items-center gap-2 text-sm text-gray-400">
                <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" /></svg>
                Loading data...
              </div>
            </td>
          </tr>

          <!-- Empty -->
          <tr v-else-if="!items.length">
            <td :colspan="columns.length + 1" class="px-6 py-12 text-center">
              <div class="flex flex-col items-center text-gray-400">
                <svg class="h-10 w-10 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" /></svg>
                <p class="text-sm">No data</p>
              </div>
            </td>
          </tr>

          <!-- Rows -->
          <tr v-else v-for="row in items" :key="row.id" class="border-b border-gray-50 hover:bg-indigo-50/30 cursor-pointer transition-colors duration-150" @click="goDetail(row)">
            <td class="px-6 py-3.5 text-sm font-mono text-gray-600">{{ row.code }}</td>
            <td class="px-6 py-3.5 text-sm font-medium text-gray-900">{{ row.name }}</td>
            <td class="px-6 py-3.5 text-sm text-gray-600">{{ row.category?.name }}</td>
            <td class="px-6 py-3.5 text-sm text-gray-600">{{ row.location?.name }}</td>
            <td class="px-6 py-3.5"><StatusBadge :status="row.status" /></td>
            <td class="px-6 py-3.5"><StatusBadge :status="row.condition" /></td>
            <td class="px-6 py-3.5 text-right" @click.stop>
              <div class="flex items-center justify-end gap-1">
                <button @click="goDetail(row)" class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-gray-600 hover:bg-gray-100 transition-colors duration-150" title="Detail">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /><path stroke-linecap="round" stroke-linejoin="round" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" /></svg>
                  Detail
                </button>
                <button @click="openEdit(row)" class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-indigo-600 hover:bg-indigo-50 transition-colors duration-150" title="Edit">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" /></svg>
                  Edit
                </button>
                <button @click="remove(row)" class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-red-500 hover:bg-red-50 transition-colors duration-150" title="Delete">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                  Delete
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <Pagination :page="page" :total="total" :limit="10" @change="p => { page = p; fetchData() }" />

    <!-- Form Modal -->
    <Modal :show="showModal" :title="editing ? 'Edit Asset' : 'Add Asset'" @close="showModal = false">
      <form @submit.prevent="save" class="space-y-4">
        <FormInput label="Name" v-model="form.name" required />
        <FormInput label="Code" v-model="form.code" required />

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5">Category</label>
          <select v-model="form.category_id" required class="w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150">
            <option value="">Select category</option>
            <option v-for="cat in categories" :key="cat.id" :value="cat.id">{{ cat.name }}</option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5">Location</label>
          <select v-model="form.location_id" required class="w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150">
            <option value="">Select location</option>
            <option v-for="loc in locations" :key="loc.id" :value="loc.id">{{ loc.name }}</option>
          </select>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">Status</label>
            <select v-model="form.status" class="w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150">
              <option value="available">Available</option>
              <option value="in_use">In Use</option>
              <option value="maintenance">Maintenance</option>
              <option value="disposed">Disposed</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">Condition</label>
            <select v-model="form.condition" class="w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150">
              <option value="good">Good</option>
              <option value="fair">Fair</option>
              <option value="poor">Poor</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <FormInput label="Purchase Date" v-model="form.purchase_date" type="date" />
          <FormInput label="Purchase Cost" v-model="form.purchase_cost" type="number" />
        </div>

        <FormInput label="Description" v-model="form.description" />

        <!-- Upload Section -->
        <div class="border-t border-gray-100 pt-5 space-y-4">
          <FileUploader
            ref="imageUploaderRef"
            accept="image/jpeg,image/png,image/gif,image/webp"
            label="Asset Photo (optional)"
            :max-size="10"
            @select="f => imageFile = f"
          />
          <FileUploader
            ref="docUploaderRef"
            accept=".pdf,.doc,.docx,.xls,.xlsx"
            label="Asset Document (optional)"
            :max-size="10"
            @select="f => docFile = f"
          />
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3 pt-3 border-t border-gray-100">
          <button type="button" @click="showModal = false" class="px-4 py-2.5 text-sm font-medium text-gray-700 bg-white border border-gray-200 rounded-xl hover:bg-gray-50 transition-colors duration-150">
            Cancel
          </button>
          <button
            type="submit"
            :disabled="saving"
            :class="[
              'px-5 py-2.5 text-sm font-medium rounded-xl text-white transition-all duration-150',
              saving ? 'bg-gray-300 cursor-not-allowed' : 'bg-indigo-600 hover:bg-indigo-700 shadow-sm'
            ]"
          >
            <span v-if="saving" class="inline-flex items-center gap-2">
              <svg class="animate-spin h-3.5 w-3.5" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" /></svg>
              Saving...
            </span>
            <span v-else>Save</span>
          </button>
        </div>
      </form>
    </Modal>
  </div>
</template>
