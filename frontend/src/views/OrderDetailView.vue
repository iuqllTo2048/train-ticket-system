<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { cancelOrder, getOrder } from '../api/order'
import { errorMessage } from '../api/client'
import { useRequest } from '../composables/useRequest'
import { useDemoUser } from '../stores/demoUser'
import StatusPanel from '../components/common/StatusPanel.vue'
import OrderCard from '../components/booking/OrderCard.vue'

const route = useRoute()
const user = useDemoUser()
const orderNo = computed(() => String(route.params.orderNo))
const { data, loading, error, load } = useRequest(signal => getOrder(orderNo.value, signal))
const dialog = ref<HTMLDialogElement>()
const confirmation = ref(false)
const submitting = ref(false)
const cancelError = ref('')
const cancelled = ref(false)
const activeOrder = computed(() => data.value?.status === 'SUCCESS' && data.value.user_id === user.userId)
const canCancel = computed(() => !!activeOrder.value && !!data.value && data.value.seat_numbers?.length === data.value.quantity)

watch(orderNo, () => {
  dialog.value?.close()
  cancelError.value = ''
  cancelled.value = false
  void load(true)
}, { immediate: true })

function openDialog() {
  if (!canCancel.value || submitting.value) return
  cancelError.value = ''
  dialog.value?.showModal()
  confirmation.value = true
}

function closeDialog() {
  if (!submitting.value) dialog.value?.close()
}

async function confirmCancel() {
  if (!canCancel.value || submitting.value || !data.value) return
  const detailPath = orderNo.value
  const order = data.value
  submitting.value = true
  cancelError.value = ''
  try {
    const result = await cancelOrder(order.order_no, order.user_id)
    if (detailPath !== orderNo.value) return
    data.value = result
    cancelled.value = true
    dialog.value?.close()
  } catch (cause) {
    if (detailPath === orderNo.value) cancelError.value = errorMessage(cause)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/orders">我的订单</RouterLink><span aria-hidden="true">/</span><span>订单详情</span></div>
    <h1>订单详情</h1>
  </div></div>
  <div class="container page-body narrow">
    <StatusPanel :loading="loading" :error="error" @retry="load()">
      <OrderCard v-if="data" :order="data" />
      <p v-if="cancelled" class="notice notice-success" role="status">退票成功，座位已释放，可重新预订。</p>
      <div v-if="activeOrder" class="order-actions">
        <button v-if="canCancel" type="button" class="button danger-outline" :disabled="submitting" @click="openDialog">申请退票</button>
        <p v-else class="muted">这笔订单缺少完整的座位分配记录，暂无法退票。</p>
      </div>
    </StatusPanel>
  </div>
  <dialog ref="dialog" class="dialog" aria-labelledby="cancel-order-title" @cancel.prevent="closeDialog" @close="confirmation = false">
    <form @submit.prevent="confirmCancel">
      <h2 id="cancel-order-title">确认退票</h2>
      <p v-if="confirmation">订单 <span class="mono">{{ data?.order_no }}</span> 中的 {{ data?.quantity }} 张票将全部退回，座位将重新开放预订。</p>
      <p v-if="cancelError" class="text-error" role="alert">{{ cancelError }}</p>
      <div class="dialog-actions">
        <button type="button" class="button secondary" autofocus :disabled="submitting" @click="closeDialog">保留车票</button>
        <button type="submit" class="button danger" :disabled="submitting">{{ submitting ? '正在退票…' : '确认退票' }}</button>
      </div>
    </form>
  </dialog>
</template>

<style scoped>
.order-actions { display: flex; justify-content: flex-end; margin-top: .8rem; }
</style>
