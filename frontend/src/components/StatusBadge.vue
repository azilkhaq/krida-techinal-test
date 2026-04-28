<script setup>
defineProps({
  status: String
})

const config = {
  available:   { bg: 'bg-emerald-50',  text: 'text-emerald-700', dot: 'bg-emerald-500', label: 'Available' },
  in_use:      { bg: 'bg-blue-50',     text: 'text-blue-700',    dot: 'bg-blue-500',    label: 'In Use' },
  maintenance: { bg: 'bg-amber-50',    text: 'text-amber-700',   dot: 'bg-amber-500',   label: 'Maintenance' },
  disposed:    { bg: 'bg-red-50',      text: 'text-red-700',     dot: 'bg-red-500',     label: 'Disposed' },
  borrowed:    { bg: 'bg-blue-50',     text: 'text-blue-700',    dot: 'bg-blue-500',    label: 'Borrowed' },
  returned:    { bg: 'bg-emerald-50',  text: 'text-emerald-700', dot: 'bg-emerald-500', label: 'Returned' },
  good:        { bg: 'bg-emerald-50',  text: 'text-emerald-700', dot: 'bg-emerald-500', label: 'Good' },
  fair:        { bg: 'bg-amber-50',    text: 'text-amber-700',   dot: 'bg-amber-500',   label: 'Fair' },
  poor:        { bg: 'bg-red-50',      text: 'text-red-700',     dot: 'bg-red-500',     label: 'Poor' }
}

const fallback = { bg: 'bg-gray-50', text: 'text-gray-700', dot: 'bg-gray-400', label: '' }
</script>

<template>
  <span
    class="inline-flex items-center gap-1.5 px-2.5 py-1 text-xs font-medium rounded-lg"
    :class="[(config[status] || fallback).bg, (config[status] || fallback).text]"
  >
    <span class="h-1.5 w-1.5 rounded-full" :class="(config[status] || fallback).dot"></span>
    {{ (config[status] || fallback).label || status }}
  </span>
</template>
