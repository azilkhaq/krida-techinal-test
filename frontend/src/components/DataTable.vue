<script setup>
import Pagination from './Pagination.vue'

defineProps({
  columns: Array,
  data: Array,
  loading: Boolean,
  page: Number,
  total: Number,
  limit: { type: Number, default: 10 }
})

defineEmits(['edit', 'delete', 'page-change'])
</script>

<template>
  <div>
    <div class="overflow-x-auto bg-white rounded-2xl border border-gray-100 shadow-sm">
      <table class="min-w-full">
        <thead>
          <tr class="border-b border-gray-100 bg-gray-50/60">
            <th
              v-for="col in columns"
              :key="col.key"
              class="px-6 py-3.5 text-left text-xs font-semibold uppercase tracking-wider text-gray-400"
            >
              {{ col.label }}
            </th>
            <th class="px-6 py-3.5 text-right text-xs font-semibold uppercase tracking-wider text-gray-400">Actions</th>
          </tr>
        </thead>
        <tbody>
          <!-- Loading -->
          <tr v-if="loading">
            <td :colspan="columns.length + 1" class="px-6 py-12 text-center">
              <div class="inline-flex items-center gap-2 text-sm text-gray-400">
                <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                </svg>
                Loading data...
              </div>
            </td>
          </tr>

          <!-- Empty -->
          <tr v-else-if="!data || data.length === 0">
            <td :colspan="columns.length + 1" class="px-6 py-12 text-center">
              <div class="flex flex-col items-center text-gray-400">
                <svg class="h-10 w-10 mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
                </svg>
                <p class="text-sm">No data</p>
              </div>
            </td>
          </tr>

          <!-- Rows -->
          <tr
            v-else
            v-for="row in data"
            :key="row.id"
            class="border-b border-gray-50 hover:bg-indigo-50/30 transition-colors duration-150"
          >
            <td v-for="col in columns" :key="col.key" class="px-6 py-3.5 text-sm text-gray-700">
              <slot :name="col.key" :row="row">{{ row[col.key] }}</slot>
            </td>
            <td class="px-6 py-3.5 text-right">
              <div class="flex items-center justify-end gap-1.5">
                <button
                  @click="$emit('edit', row)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-indigo-600 hover:bg-indigo-50 transition-colors duration-150"
                >
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" /></svg>
                  Edit
                </button>
                <button
                  @click="$emit('delete', row)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg text-red-500 hover:bg-red-50 transition-colors duration-150"
                >
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                  Delete
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pagination v-if="page && total" :page="page" :total="total" :limit="limit" @change="$emit('page-change', $event)" />
  </div>
</template>
