<script setup>
import { computed } from 'vue'

const props = defineProps({
  page: Number,
  total: Number,
  limit: Number
})

const emit = defineEmits(['change'])

const totalPages = computed(() => Math.ceil(props.total / props.limit))

const pages = computed(() => {
  const tp = totalPages.value
  const current = props.page
  if (tp <= 7) return Array.from({ length: tp }, (_, i) => i + 1)

  const items = []
  items.push(1)

  if (current > 3) items.push('...')

  const start = Math.max(2, current - 1)
  const end = Math.min(tp - 1, current + 1)
  for (let i = start; i <= end; i++) items.push(i)

  if (current < tp - 2) items.push('...')

  items.push(tp)
  return items
})
</script>

<template>
  <div v-if="totalPages > 1" class="flex items-center justify-between mt-5">
    <p class="text-sm text-gray-500">
      <span class="font-medium text-gray-700">{{ (page - 1) * limit + 1 }}-{{ Math.min(page * limit, total) }}</span>
      of {{ total }}
    </p>
    <div class="flex items-center gap-1">
      <!-- Prev -->
      <button
        @click="emit('change', page - 1)"
        :disabled="page <= 1"
        class="h-8 w-8 rounded-lg flex items-center justify-center text-gray-500 hover:bg-gray-100 disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-150"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" /></svg>
      </button>

      <!-- Pages -->
      <template v-for="(p, i) in pages" :key="i">
        <span v-if="p === '...'" class="h-8 w-8 flex items-center justify-center text-xs text-gray-400">...</span>
        <button
          v-else
          @click="emit('change', p)"
          class="h-8 w-8 rounded-lg text-sm font-medium transition-all duration-150"
          :class="p === page
            ? 'bg-indigo-600 text-white shadow-sm'
            : 'text-gray-600 hover:bg-gray-100'"
        >
          {{ p }}
        </button>
      </template>

      <!-- Next -->
      <button
        @click="emit('change', page + 1)"
        :disabled="page >= totalPages"
        class="h-8 w-8 rounded-lg flex items-center justify-center text-gray-500 hover:bg-gray-100 disabled:opacity-30 disabled:cursor-not-allowed transition-colors duration-150"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" /></svg>
      </button>
    </div>
  </div>
</template>
