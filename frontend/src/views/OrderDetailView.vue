<script setup lang="ts">
import { watch } from 'vue'
import { useRoute } from 'vue-router'
import { getOrder } from '../api/order'
import { useRequest } from '../composables/useRequest'
import StatusPanel from '../components/common/StatusPanel.vue'
import OrderCard from '../components/booking/OrderCard.vue'

const route = useRoute()
const { data, loading, error, load } = useRequest(signal => getOrder(String(route.params.orderNo), signal))
watch(() => route.params.orderNo, () => void load(true), { immediate: true })
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/orders">我的订单</RouterLink><span aria-hidden="true">/</span><span>订单详情</span></div>
    <h1>订单详情</h1>
  </div></div>
  <div class="container page-body narrow">
    <StatusPanel :loading="loading" :error="error" @retry="load()"><OrderCard v-if="data" :order="data" /></StatusPanel>
  </div>
</template>
