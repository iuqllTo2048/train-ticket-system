<script setup lang="ts">
import { Ticket, Armchair } from 'lucide-vue-next'
import { money, orderLabel, timeLabel } from '../../format'
import type { Order } from '../../types/api'

defineProps<{ order: Order; link?: boolean }>()
</script>

<template>
  <article class="order-card surface">
    <header class="order-card-head">
      <span class="square-icon"><Ticket :size="22" /></span>
      <div><h2>{{ order.train_id }} 车次</h2><p>订单号 <span class="mono">{{ order.order_no }}</span></p></div>
      <span class="status-pill" :class="order.status === 'SUCCESS' ? 'status-success' : 'status-neutral'">{{ orderLabel(order.status) }}</span>
    </header>
    <dl class="order-details">
      <div><dt>用户 ID</dt><dd>{{ order.user_id }}</dd></div>
      <div><dt>购票数量</dt><dd>{{ order.quantity }} 张</dd></div>
      <div><dt>单价</dt><dd>{{ money(order.unit_price_cents) }}</dd></div>
      <div><dt>总金额</dt><dd class="order-total">{{ money(order.total_amount_cents) }}</dd></div>
      <div><dt>创建时间</dt><dd>{{ timeLabel(order.created_at) }}</dd></div>
    </dl>
    <div class="order-seats">
      <Armchair :size="18" /><strong>座位编号</strong>
      <template v-if="order.seat_numbers?.length"><span v-for="seat in order.seat_numbers" :key="seat" class="seat-number">{{ seat }}</span></template>
      <span v-else class="muted">{{ order.status === 'CANCELLED' ? '座位已释放' : '暂无座位编号' }}</span>
    </div>
    <footer v-if="link" class="order-card-foot"><RouterLink class="button secondary small" :to="{ name: 'order', params: { orderNo: order.order_no } }">查看详情</RouterLink></footer>
  </article>
</template>
