<script setup>
import { ref, onMounted } from 'vue'
import api from '../composables/axios'
import DataTable from '../components/DataTable.vue'
import Modal from '../components/Modal.vue'
import FormInput from '../components/FormInput.vue'

const items = ref([])
const total = ref(0)
const page = ref(1)
const search = ref('')
const loading = ref(false)
const showModal = ref(false)
const editing = ref(null)
const form = ref({ name: '', description: '' })

const columns = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: 'Name' },
  { key: 'description', label: 'Description' }
]

async function fetchData() {
  loading.value = true
  try {
    const { data } = await api.get('/categories', { params: { page: page.value, limit: 10, search: search.value } })
    items.value = data.data
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.value = { name: '', description: '' }
  showModal.value = true
}

function openEdit(row) {
  editing.value = row.id
  form.value = { name: row.name, description: row.description }
  showModal.value = true
}

async function save() {
  if (editing.value) {
    await api.put(`/categories/${editing.value}`, form.value)
  } else {
    await api.post('/categories', form.value)
  }
  showModal.value = false
  fetchData()
}

async function remove(row) {
  if (!confirm(`Delete category "${row.name}"?`)) return
  await api.delete(`/categories/${row.id}`)
  fetchData()
}

onMounted(fetchData)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-gray-900">Categories</h1>
      <button @click="openCreate" class="inline-flex items-center gap-2 bg-indigo-600 text-white px-4 py-2.5 rounded-xl text-sm font-medium hover:bg-indigo-700 transition-colors duration-150 shadow-sm">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" /></svg>
        Add Category
      </button>
    </div>

    <div class="mb-5">
      <div class="relative">
        <svg class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" /></svg>
        <input v-model="search" @input="fetchData" placeholder="Search categories..."
          class="pl-10 pr-4 py-2.5 text-sm border border-gray-200 rounded-xl w-72 focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400 hover:border-gray-300 transition-all duration-150" />
      </div>
    </div>

    <DataTable :columns="columns" :data="items" :loading="loading" :page="page" :total="total" :limit="10" @edit="openEdit" @delete="remove" @page-change="p => { page = p; fetchData() }" />

    <Modal :show="showModal" :title="editing ? 'Edit Category' : 'Add Category'" @close="showModal = false">
      <form @submit.prevent="save" class="space-y-4">
        <FormInput label="Name" v-model="form.name" required />
        <FormInput label="Description" v-model="form.description" />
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
  </div>
</template>
