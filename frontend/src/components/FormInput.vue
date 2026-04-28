<script setup>
defineProps({
  label: String,
  modelValue: [String, Number],
  type: { type: String, default: 'text' },
  required: { type: Boolean, default: false },
  placeholder: String
})

defineEmits(['update:modelValue'])
</script>

<template>
  <div>
    <label class="block text-sm font-medium text-gray-700 mb-1.5">{{ label }}</label>
    <input
      :type="type"
      :value="modelValue"
      :required="required"
      :placeholder="placeholder"
      @input="$emit('update:modelValue', $event.target.value)"
      class="form-input w-full px-3.5 py-2.5 text-sm border border-gray-200 rounded-xl bg-white
             focus:outline-none focus:ring-2 focus:ring-indigo-500/30 focus:border-indigo-400
             hover:border-gray-300
             transition-all duration-150
             placeholder:text-gray-400"
    />
  </div>
</template>
