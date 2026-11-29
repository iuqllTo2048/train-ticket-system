<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { RefreshCw, Ticket } from 'lucide-vue-next'
import { listOrders } from '../api/order'
import { useDemoUser } from '../stores/demoUser'
import { useRequest } from '../composables/useRequest'
import StatusPanel from '../components/common/StatusPanel.vue'
import OrderCard from '../components/booking/OrderCard.vue'

const user = useDemoUser()
const router = useRouter()
const orderNo = ref('')
const { data, loading, error, load } = useRequest(signal => listOrders(user.userId, signal))
watch(() => user.userId, () => void load(true), { immediate: true })

function findOrder() {
  if (orderNo.value.trim()) void router.push({ name: 'order', params: { orderNo: orderNo.value.trim() } })
}
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/">车票预订</RouterLink><span aria-hidden="true">/</span><span>我的订单</span></div>
    <h1><Ticket :size="30" />我的订单</h1><p>当前演示用户 <strong>{{ user.userId }}</strong></p>
  </div></div>
  <div class="container page-body">
    <form class="surface order-lookup" @submit.prevent="findOrder">
      <label class="field">订单编号<input v-model="orderNo" maxlength="64" required placeholder="输入购票订单编号" /></label>
      <button type="submit" class="button primary">查找订单</button>
    </form>
    <div class="section-heading"><h2>订单记录</h2><button type="button" class="button secondary small" :disabled="loading" @click="load()"><RefreshCw :size="16" />刷新</button></div>
    <StatusPanel :loading="loading" :error="error" :empty="!data?.length ? '当前用户暂无订单。' : undefined" @retry="load()">
      <div class="order-list"><OrderCard v-for="order in data" :key="order.order_no" :order="order" link /></div>
    </StatusPanel>
  </div>
</template>

<style scoped>
.order-lookup { display: flex; align-items: end; flex-wrap: wrap; gap: .65rem; padding: .85rem; margin-bottom: 1.15rem; }
.order-lookup .field { flex: 1 1 12rem; min-width: 0; }
.order-lookup .button { min-height: 39px; }
</style>
