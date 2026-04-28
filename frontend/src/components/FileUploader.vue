<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  accept: { type: String, default: 'image/*' },
  maxSize: { type: Number, default: 10 },
  label: { type: String, default: 'Upload File' }
})

const emit = defineEmits(['select'])

const file = ref(null)
const preview = ref(null)
const dragging = ref(false)
const error = ref('')

const isImage = computed(() => {
  if (!file.value) return false
  return file.value.type.startsWith('image/')
})

const fileInfo = computed(() => {
  if (!file.value) return null
  const sizeMB = (file.value.size / (1024 * 1024)).toFixed(2)
  return { name: file.value.name, size: `${sizeMB} MB`, type: file.value.type }
})

function handleDrop(e) {
  dragging.value = false
  const dropped = e.dataTransfer.files[0]
  if (dropped) processFile(dropped)
}

function handleInput(e) {
  const selected = e.target.files[0]
  if (selected) processFile(selected)
}

function processFile(f) {
  error.value = ''

  if (f.size > props.maxSize * 1024 * 1024) {
    error.value = `File too large. Maximum ${props.maxSize}MB`
    return
  }

  file.value = f

  if (f.type.startsWith('image/')) {
    const reader = new FileReader()
    reader.onload = (e) => { preview.value = e.target.result }
    reader.readAsDataURL(f)
  } else {
    preview.value = null
  }

  emit('select', f)
}

function removeFile() {
  file.value = null
  preview.value = null
  error.value = ''
  emit('select', null)
}

function clear() {
  removeFile()
}

defineExpose({ clear })
</script>

<template>
  <div>
    <label class="block text-sm font-medium text-gray-700 mb-1.5">{{ label }}</label>

    <div
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="handleDrop"
      :class="[
        'relative border-2 border-dashed rounded-xl transition-all duration-200 cursor-pointer',
        dragging
          ? 'border-indigo-400 bg-indigo-50/50'
          : file
            ? 'border-gray-200 bg-gray-50/50'
            : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50/50'
      ]"
      @click="!file && $refs.input.click()"
    >
      <input ref="input" type="file" :accept="accept" @change="handleInput" class="hidden" />

      <!-- Empty state -->
      <div v-if="!file" class="flex flex-col items-center py-6 px-4">
        <div class="h-10 w-10 rounded-xl bg-gray-100 flex items-center justify-center mb-3">
          <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
          </svg>
        </div>
        <p class="text-sm text-gray-600">
          <span class="font-medium text-indigo-600">Click to select</span> or drag & drop
        </p>
        <p class="mt-1 text-xs text-gray-400">Max. {{ maxSize }}MB</p>
      </div>

      <!-- File selected -->
      <div v-else class="p-4">
        <div v-if="isImage && preview" class="flex items-center gap-4">
          <img :src="preview" class="h-16 w-16 rounded-xl object-cover border border-gray-200" />
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">{{ fileInfo.name }}</p>
            <p class="text-xs text-gray-400 mt-0.5">{{ fileInfo.size }}</p>
          </div>
          <button
            type="button"
            @click.stop="removeFile"
            class="h-8 w-8 rounded-lg flex items-center justify-center text-gray-400 hover:text-red-500 hover:bg-red-50 transition-colors duration-150 shrink-0"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
          </button>
        </div>
        <div v-else class="flex items-center gap-4">
          <div class="h-12 w-12 rounded-xl bg-indigo-50 flex items-center justify-center shrink-0">
            <svg class="h-5 w-5 text-indigo-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m2.25 0H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
            </svg>
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">{{ fileInfo.name }}</p>
            <p class="text-xs text-gray-400 mt-0.5">{{ fileInfo.size }}</p>
          </div>
          <button
            type="button"
            @click.stop="removeFile"
            class="h-8 w-8 rounded-lg flex items-center justify-center text-gray-400 hover:text-red-500 hover:bg-red-50 transition-colors duration-150 shrink-0"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
          </button>
        </div>
      </div>
    </div>

    <p v-if="error" class="mt-2 text-sm text-red-500 flex items-center gap-1">
      <svg class="w-3.5 h-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
      {{ error }}
    </p>
  </div>
</template>
