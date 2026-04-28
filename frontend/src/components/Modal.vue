<script setup>
import { watch, ref, nextTick } from 'vue'

const props = defineProps({
  show: Boolean,
  title: String,
  size: { type: String, default: 'md' }
})

defineEmits(['close'])

const visible = ref(false)
const animate = ref(false)

watch(() => props.show, async (val) => {
  if (val) {
    visible.value = true
    await nextTick()
    requestAnimationFrame(() => { animate.value = true })
  } else {
    animate.value = false
    setTimeout(() => { visible.value = false }, 200)
  }
}, { immediate: true })

const sizeClass = {
  sm: 'max-w-sm',
  md: 'max-w-lg',
  lg: 'max-w-2xl',
  xl: 'max-w-4xl'
}
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="fixed inset-0 z-50 flex items-center justify-center p-4">
      <!-- Backdrop -->
      <div
        class="fixed inset-0 bg-black/40 backdrop-blur-sm transition-opacity duration-200"
        :class="animate ? 'opacity-100' : 'opacity-0'"
        @click="$emit('close')"
      ></div>

      <!-- Panel -->
      <div
        class="modal-panel relative bg-white rounded-2xl shadow-2xl w-full mx-4 max-h-[90vh] flex flex-col transition-all duration-200"
        :class="[
          sizeClass[size] || sizeClass.md,
          animate ? 'opacity-100 scale-100 translate-y-0' : 'opacity-0 scale-95 translate-y-2'
        ]"
      >
        <!-- Header -->
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-100">
          <h3 class="text-lg font-semibold text-gray-900">{{ title }}</h3>
          <button
            @click="$emit('close')"
            class="h-8 w-8 rounded-lg flex items-center justify-center text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-all duration-150"
          >
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <!-- Body -->
        <div class="px-6 py-5 overflow-y-auto">
          <slot />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-panel {
  box-shadow:
    0 25px 50px -12px rgba(0, 0, 0, 0.15),
    0 0 0 1px rgba(0, 0, 0, 0.03);
}
</style>
