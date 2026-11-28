<script setup lang="ts">
import { watch } from 'vue'
import { RefreshCw, Ticket } from 'lucide-vue-next'
import { listOrders } from '../api/order'
import { useDemoUser } from '../stores/demoUser'
import { useRequest } from '../composables/useRequest'
import StatusPanel from '../components/common/StatusPanel.vue'
import OrderCard from '../components/booking/OrderCard.vue'

const user = useDemoUser()
const { data, loading, error, load } = useRequest(signal => listOrders(user.userId, signal))
watch(() => user.userId, () => void load(true), { immediate: true })
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/">车票预订</RouterLink><span aria-hidden="true">/</span><span>我的订单</span></div>
    <h1><Ticket :size="30" />我的订单</h1><p>当前演示用户 <strong>{{ user.userId }}</strong></p>
  </div></div>
  <div class="container page-body">
    <div class="section-heading"><h2>订单记录</h2><button type="button" class="button secondary small" :disabled="loading" @click="load()"><RefreshCw :size="16" />刷新</button></div>
    <StatusPanel :loading="loading" :error="error" :empty="!data?.length ? '当前用户暂无订单。' : undefined" @retry="load()">
      <div class="order-list"><OrderCard v-for="order in data" :key="order.order_no" :order="order" link /></div>
    </StatusPanel>
  </div>
</template>
