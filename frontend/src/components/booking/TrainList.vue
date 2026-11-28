<script setup lang="ts">
import { ArrowRight, Armchair, TrainFront } from 'lucide-vue-next'
import type { Train } from '../../types/api'
import { money } from '../../format'

defineProps<{ trains: Train[] }>()
</script>

<template>
  <div class="train-list">
    <article v-for="train in trains" :key="train.id" class="train-card surface">
      <div class="train-code"><span class="square-icon"><TrainFront :size="21" /></span><strong>{{ train.id }}</strong></div>
      <div class="train-route">
        <span><small>出发站</small><strong>{{ train.from_station }}</strong></span>
        <ArrowRight :size="22" aria-hidden="true" />
        <span><small>到达站</small><strong>{{ train.to_station }}</strong></span>
      </div>
      <div class="train-inventory"><Armchair :size="17" /><span><strong :class="{ 'text-error': train.available_seats === 0 }">{{ train.available_seats }} 张余票</strong><small>总座位 {{ train.total_seats }}</small></span></div>
      <div class="train-price"><strong>{{ money(train.price_cents) }}</strong><small>每张</small></div>
      <RouterLink v-if="train.available_seats > 0" class="button primary" :to="{ name: 'booking', params: { trainId: train.id } }">预订<span class="sr-only"> {{ train.id }}</span></RouterLink>
      <span v-else class="status-pill status-neutral">已售罄</span>
    </article>
  </div>
</template>
