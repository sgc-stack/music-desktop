<script setup lang="ts">
import Layout from '@/layout/index.vue'

import { onMounted } from 'vue'
import { useConfigStore } from '@/stores/config'
import Toast from '@/components/Toast.vue'
const configStore = useConfigStore()
onMounted(async () => {
  await configStore.loadDownLocation()
})
</script>

<template>
  <router-view />
  <Toast />
</template>
