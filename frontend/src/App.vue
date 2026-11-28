<script setup lang="ts">
import AppLayout from './layouts/AppLayout.vue'
</script>

<template>
  <AppLayout>
    <RouterView v-slot="{ Component, route }">
      <component :is="Component" :key="route.name === 'booking' ? route.path : String(route.name)" />
    </RouterView>
  </AppLayout>
</template>
